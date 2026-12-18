# Saga de pedido con Step Functions

## 1. Disparador y flujo

Regla EventBridge en `orders-bus-<env>`: `source = com.orders.service`, `detail-type = OrderCreated` -> Step Functions Standard. El target pasa el detalle del evento (`$.detail`) como input de la ejecución.

```text
                    +--------------------------------------+
   OrderCreated --->| Step Functions (Standard)            |
                    |                                      |
                    |  [1] ReserveStock                    |
                    |       |                              |
                    |       +-- ok=false / error --> CancelOrder (sin compensar stock)
                    |       |                              |
                    |       v ok=true                      |
                    |  [2] ChargePayment                   |
                    |       |                              |
                    |       +-- ok=false / error --> ReleaseStock --> CancelOrder
                    |       |                              |
                    |       v ok=true                      |
                    |  [3] ConfirmOrder                    |
                    |       |                              |
                    |       +-- ok=true ----------------> SUCCEED
                    |       |                              |
                    |       +-- error / ok=false --> RefundPayment --> ReleaseStock --> CancelOrder
                    +--------------------------------------+
```

Reglas de decisión:
- Errores técnicos (excepción de Lambda, timeout, error de DynamoDB): `Retry` con backoff (ej. 2-3 intentos, intervalo 1-2 s, backoff 2.0) y luego `Catch` hacia la ruta de compensación correspondiente.
- Fallos de negocio: la Lambda NO lanza excepción; devuelve `{"ok": false, "reason": "...", ...}`. Un estado `Choice` evalúa `$.reserveResult.ok`, `$.chargeResult.ok`, etc.
- Cada task guarda su resultado con `ResultPath` (ej. `$.reserveResult`) para preservar el input original.
- Los estados de compensación también son idempotentes; si la compensación falla técnicamente, se reintenta con backoff.

## 2. Input de la ejecución

Proviene de `detail` de `OrderCreated` (ver `docs/spec/events/envelope.schema.json`):

```json
{
  "schemaVersion": 1,
  "eventId": "9d3f...",
  "orderId": "f4c2...",
  "customerId": "user-123",
  "status": "PENDING",
  "items": [
    { "sku": "SKU-001", "quantity": 2, "unitPriceCents": 1599, "lineTotalCents": 3198 }
  ],
  "totalCents": 3198,
  "currency": "USD",
  "paymentMethod": "card_ok",
  "occurredAt": "2026-12-17T12:00:00Z"
}
```

## 3. Tareas (Lambdas de dominio)

### `saga-inventory` (acciones `reserve` y `release`)
- **reserve**: para cada item, transacción: Put `ORDER#<orderId>/RESERVATION#<sku>` + Update `INVENTORY#<sku>` condicionado a `available >= qty`. Si no hay stock o el SKU no existe -> `{"ok": false, "reason": "INSUFFICIENT_STOCK", "sku": "..."}` (sin lanzar excepción). Si ya existe reserva `RESERVED` -> `{"ok": true}` (idempotente).
- **release**: para cada item reservado `RESERVED`: transacción Update reserva a `RELEASED` + Update inventario `available += qty`. Si ya está `RELEASED` -> no-op `{"ok": true}`.
- Permisos DynamoDB: `GetItem`, `PutItem`, `UpdateItem` sobre la tabla (no requiere Query si trabaja por claves).

### `saga-payment` (acciones `charge` y `refund`)
- **charge**: si `paymentMethod == card_declined`: Put `ORDER#<orderId>/PAYMENT` con `status=DECLINED` (condición `attribute_not_exists(PK)`) si no existe y devolver `{"ok": false, "reason": "PAYMENT_DECLINED"}`. Si `card_ok`: Put `PAYMENT` con `status=CAPTURED` y devolver `{"ok": true}`. Si ya existe `CAPTURED` -> `ok=true`; si ya `DECLINED` -> `ok=false`.
- **refund**: Update `PAYMENT` `CAPTURED -> REFUNDED` condicionado a `status = CAPTURED`. Si ya está `REFUNDED` -> `{"ok": true}`; si `DECLINED` o no existe -> `{"ok": true}` (no hay dinero que devolver).
- Permisos DynamoDB: `GetItem`, `PutItem`, `UpdateItem`.

### `saga-order-finalizer` (acciones `confirm` y `cancel`)
- **confirm**: `TransactWriteItems`: Update `ORDER#<orderId>/META` a `status=CONFIRMED` con condición `status = PENDING` + Put `OUTBOX#<eventId>` con evento `OrderConfirmed` (mismo patrón outbox). Si la condición falla: leer Order; si ya `CONFIRMED` -> `{"ok": true}` sin nuevo evento; si `CANCELLED` -> `{"ok": false, "reason": "ORDER_ALREADY_CANCELLED"}`.
- **cancel**: `TransactWriteItems`: Update `ORDER` a `status=CANCELLED`, `cancellationReason` (input `$.reason` o default `SAGA_FAILED`), condición `status = PENDING` + Put `OUTBOX#<eventId>` con evento `OrderCancelled`. Si ya `CANCELLED` -> `{"ok": true}` sin nuevo evento; si ya `CONFIRMED` -> `{"ok": false, "reason": "ORDER_ALREADY_CONFIRMED"}`. Si el pedido no existe -> `{"ok": false, "reason": "ORDER_NOT_FOUND"}`.
- Permisos DynamoDB: `GetItem`, `PutItem`, `UpdateItem`.

## 4. Matriz de fallos y compensaciones

| Punto de fallo | Causa | Compensación | Estado final | Evento |
|---|---|---|---|---|
| ReserveStock | Sin stock / SKU inexistente (`ok=false`) | Ninguna (no se descontó stock) | `CANCELLED` (`INSUFFICIENT_STOCK`) | `OrderCancelled` |
| ReserveStock | Error técnico tras retries | Ninguna (si la transacción es atómica no hubo reserva parcial; si alcanzó a reservar, `ReleaseStock` es no-op si no hay reserva) -> CancelOrder | `CANCELLED` | `OrderCancelled` |
| ChargePayment | Pago rechazado (`ok=false`) | `ReleaseStock` -> `CancelOrder` | `CANCELLED` (`PAYMENT_DECLINED`) | `OrderCancelled` |
| ChargePayment | Error técnico tras retries | `ReleaseStock` -> `CancelOrder` (si el cobro alcanzó a registrarse `CAPTURED`, el finalizador no reembolsa automáticamente en esta ruta; se recomienda refund idempotente antes de release si el estado es incierto; ver implementación F5) | `CANCELLED` | `OrderCancelled` |
| ConfirmOrder | Error técnico o condición inesperada | `RefundPayment` -> `ReleaseStock` -> `CancelOrder` | `CANCELLED` | `OrderCancelled` |
| Notificación | Falla el notifier | Reintentos SQS y DLQ; no afecta estado del pedido | Estado del pedido sin cambios | — |

Nota de diseño para F5: en la ruta de fallo técnico de `ChargePayment`, hacer `RefundPayment` idempotente (no-op si no hay pago `CAPTURED`) antes de `ReleaseStock` simplifica la compensación y evita dejar un cobro capturado si el error ocurrió después de registrar el pago. Se decidirá en la implementación de F5 y se reflejará en la definición ASL y en este documento.

## 5. Idempotencia y duplicados

- EventBridge y SQS son at-least-once; un `OrderCreated` duplicado puede iniciar una segunda ejecución de la saga.
- Las tareas idempotentes evitan efectos dobles:
  - Reserva existente `RESERVED` -> `ok=true` sin descontar de nuevo.
  - Pago existente `CAPTURED` -> `ok=true` sin cobrar de nuevo.
  - Confirmación/cancelación condicional desde `PENDING`; si ya está en el estado objetivo -> éxito sin nuevo evento outbox.
- El nombre de ejecución por defecto de Step Functions es único por ejecución; no se usa el orderId como nombre para no chocar con reintentos de EventBridge. La idempotencia real vive en las tareas y el finalizador.
- No pasar tokens ni PII sensible en el input; el historial de Step Functions guarda input/output.

## 6. Rol de Step Functions y permisos

- Trust policy: `states.amazonaws.com` -> `sts:AssumeRole`.
- Permissions policy: `lambda:InvokeFunction` sobre las 3 Lambdas de saga; permisos X-Ray en F7 (`xray:PutTraceSegments`, `xray:PutTelemetryRecords`, `xray:GetSamplingRules`, `xray:GetSamplingTargets`; verificar acciones exactas en documentación vigente).
- Rol del target de EventBridge (trust `events.amazonaws.com`): `states:StartExecution` sobre el ARN de la state machine.

## 7. Escenarios de prueba

1. Happy path: pedido con `paymentMethod=card_ok` y stock suficiente -> `CONFIRMED`, evento `OrderConfirmed`, notificación enviada.
2. Pago rechazado: `paymentMethod=card_declined` -> stock reservado y luego liberado, `CANCELLED`, evento `OrderCancelled`.
3. Stock insuficiente: cantidad mayor al inventario -> `CANCELLED` sin cobro.
4. SKU inexistente -> `CANCELLED` sin cobro.
5. Reentrega de `OrderCreated` (mismo evento) -> sin doble reserva, sin doble cobro, sin doble transición.
6. Error técnico simulado en `ConfirmOrder` (si se agrega toggle de pruebas) -> compensación completa.
