# Eventos de dominio

## 1. Bus y convenciones

- **Bus:** EventBridge Custom Event Bus - Classic, nombre `orders-bus-<env>` (dev: `orders-bus-dev`).
- **Fuente (`source`):** `com.orders.service`.
- **Tipos (`detail-type`):**
  - `OrderCreated`
  - `OrderConfirmed`
  - `OrderCancelled`
- **Versión del esquema de detalle:** `schemaVersion: 1` (entero).
- **Envelope y detalle:** `docs/spec/events/envelope.schema.json` (JSON Schema 2020-12).
- **Envelope EventBridge:** incluye `version`, `id`, `detail-type`, `source`, `account`, `time`, `region`, `resources` y `detail`.
- **Consistencia del detalle:** `OrderCreated` lleva `status=PENDING`; `OrderConfirmed`, `status=CONFIRMED`; `OrderCancelled`, `status=CANCELLED` y un `reason` válido.
- **Productor:** únicamente `outbox-publisher`, leyendo items `OutboxEvent` desde DynamoDB Streams. Ninguna Lambda publica directo a EventBridge.
- **Entrega:** at-least-once, sin orden garantizado entre eventos distintos. Los consumidores deben ser idempotentes.

## 2. Outbox y publicación

1. La transacción de negocio (crear pedido, confirmar, cancelar) escribe el `OutboxEvent` con `status = PENDING`.
2. DynamoDB Streams entrega el registro al `outbox-publisher`.
3. El publisher arma el evento EventBridge con:
   - `source = com.orders.service`
   - `detail-type = OutboxEvent.eventType`
   - `detail = OutboxEvent.detail` (incluye `schemaVersion`, `eventId`, `orderId`, etc.)
4. Llama `events:PutEvents` en `orders-bus-<env>`.
5. Actualiza el outbox a `status = PUBLISHED` con condición `status = PENDING` y `publishedAt`.
6. Si falla el paso 5 después de publicar, el stream reintenta y se republica el evento (duplicado benigno para consumidores idempotentes).

## 3. Reglas y targets por fase

| Fase | Regla | Patrón | Target |
|---|---|---|---|
| F3 | `orders-audit-<env>` (dev: `orders-audit-dev`) | `source = com.orders.service` (todos los tipos) | CloudWatch Logs `/aws/events/orders-<env>` (retención 7 días) |
| F4 | `notify` | `source = com.orders.service` y `detail-type` en `[OrderCreated, OrderConfirmed, OrderCancelled]` | Cola SQS `notifications-<env>` (con DLQ) |
| F5 | `saga` | `source = com.orders.service` y `detail-type = OrderCreated` | Step Functions `saga-orders-<env>` (input = `$.detail`) |

Notas:
- La regla de auditoría se nombra `orders-audit-<env>` por la convención `<app>-<recurso>-<env>` y existe desde F3 para verificar eventos sin consumidores; F4 y F5 agregan reglas independientes sobre el mismo bus.
- Los patrones de EventBridge se comparan con `source` y `detail-type` exactos; cualquier cambio de nombre debe reflejarse en las reglas y en este documento.

## 4. Cuándo se emite cada evento

| Evento | Emisor | Transacción que lo origina | `detail.status` | Campos adicionales |
|---|---|---|---|---|
| `OrderCreated` | `orders-api` | Crear pedido (Order + items + idempotencia + outbox) | `PENDING` | — |
| `OrderConfirmed` | `saga-order-finalizer` | Confirmar pedido (`PENDING -> CONFIRMED` + outbox) | `CONFIRMED` | — |
| `OrderCancelled` | `saga-order-finalizer` | Cancelar pedido (`PENDING -> CANCELLED` + outbox) | `CANCELLED` | `reason` (ej. `INSUFFICIENT_STOCK`, `PAYMENT_DECLINED`, `CONFIRM_FAILED`) |

## 5. Ejemplos

### OrderCreated

```json
{
  "version": "0",
  "id": "evt-bridge-1",
  "detail-type": "OrderCreated",
  "source": "com.orders.service",
  "account": "<AWS_ACCOUNT_ID>",
  "time": "2026-12-17T12:00:00Z",
  "region": "us-east-2",
  "resources": [],
  "detail": {
    "schemaVersion": 1,
    "eventId": "00000000-0000-4000-8000-abcdefabcdee",
    "orderId": "2f1e8c7a-4b3d-4c2e-9f10-1a2b3c4d5e6f",
    "customerId": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "status": "PENDING",
    "items": [
      {
        "sku": "SKU-001",
        "quantity": 2,
        "unitPriceCents": 1599,
        "lineTotalCents": 3198
      }
    ],
    "totalCents": 3198,
    "currency": "USD",
    "paymentMethod": "card_ok",
    "occurredAt": "2026-12-17T12:00:00Z"
  }
}
```

### OrderCancelled

```json
{
  "version": "0",
  "id": "evt-bridge-3",
  "detail-type": "OrderCancelled",
  "source": "com.orders.service",
  "account": "<AWS_ACCOUNT_ID>",
  "time": "2026-12-17T12:00:05Z",
  "region": "us-east-2",
  "resources": [],
  "detail": {
    "schemaVersion": 1,
    "eventId": "00000000-0000-4000-8000-abcdefabcdef",
    "orderId": "2f1e8c7a-4b3d-4c2e-9f10-1a2b3c4d5e6f",
    "customerId": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "status": "CANCELLED",
    "items": [
      {
        "sku": "SKU-001",
        "quantity": 2,
        "unitPriceCents": 1599,
        "lineTotalCents": 3198
      }
    ],
    "totalCents": 3198,
    "currency": "USD",
    "paymentMethod": "card_declined",
    "reason": "PAYMENT_DECLINED",
    "occurredAt": "2026-12-17T12:00:05Z"
  }
}
```

### OrderConfirmed

```json
{
  "version": "0",
  "id": "evt-bridge-2",
  "detail-type": "OrderConfirmed",
  "source": "com.orders.service",
  "account": "<AWS_ACCOUNT_ID>",
  "time": "2026-12-17T12:00:04Z",
  "region": "us-east-2",
  "resources": [],
  "detail": {
    "schemaVersion": 1,
    "eventId": "00000000-0000-4000-8000-abcdefabcdf0",
    "orderId": "2f1e8c7a-4b3d-4c2e-9f10-1a2b3c4d5e6f",
    "customerId": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "status": "CONFIRMED",
    "items": [
      {
        "sku": "SKU-001",
        "quantity": 2,
        "unitPriceCents": 1599,
        "lineTotalCents": 3198
      }
    ],
    "totalCents": 3198,
    "currency": "USD",
    "paymentMethod": "card_ok",
    "occurredAt": "2026-12-17T12:00:04Z"
  }
}
```

## 6. Evolución del contrato

- Cambios compatibles (agregar campos opcionales) mantienen `schemaVersion = 1` y se documentan aquí; el JSON Schema se actualiza en el mismo cambio.
- Cambios incompatibles (renombrar/eliminar campos, cambiar semántica) suben `schemaVersion` y requieren actualizar productores, consumidores, reglas y pruebas E2E.
- Las pruebas de contrato de F8 validan eventos/estructuras contra el JSON Schema.
