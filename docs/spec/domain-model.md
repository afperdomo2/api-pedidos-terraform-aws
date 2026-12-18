# Modelo de dominio

## 1. Entidades

### Order
| Campo | Tipo | Notas |
|---|---|---|
| orderId | UUID string | Generado por la API |
| customerId | string | `sub` del JWT en F6+; en dev F1–F5 viene del body |
| status | enum | `PENDING`, `CONFIRMED`, `CANCELLED` |
| items | OrderItem[] | Al menos 1, máximo 20 |
| totalCents | int64 | Suma de `lineTotalCents`; moneda en centavos |
| currency | string | `USD` |
| paymentMethod | enum | `card_ok` o `card_declined` (pasarela simulada) |
| cancellationReason | string? | Presente si `CANCELLED` (ej. `INSUFFICIENT_STOCK`, `PAYMENT_DECLINED`, `CONFIRM_FAILED`) |
| createdAt | timestamp UTC | ISO-8601 |
| updatedAt | timestamp UTC | ISO-8601 |

### OrderItem
| Campo | Tipo | Invariante |
|---|---|---|
| sku | string | No vacío, formato `SKU-[A-Z0-9-]+` (ej. `SKU-001`) |
| quantity | int | 1..100 |
| unitPriceCents | int64 | >= 1 y <= 100,000,000 (USD 1,000,000.00) |
| lineTotalCents | int64 | `quantity * unitPriceCents` |

### Inventory
| Campo | Tipo | Invariante |
|---|---|---|
| sku | string | Clave de inventario |
| available | int64 | >= 0; se decrementa al reservar y se incrementa al liberar |
| updatedAt | timestamp | UTC |

### Reservation (por pedido y SKU)
| Campo | Tipo | Invariante |
|---|---|---|
| orderId | string | Pedido asociado |
| sku | string | SKU reservado |
| quantity | int | La del pedido |
| status | enum | `RESERVED` -> `RELEASED` |
| createdAt / updatedAt | timestamp | UTC |

### Payment (por pedido)
| Campo | Tipo | Invariante |
|---|---|---|
| orderId | string | Pedido asociado |
| amountCents | int64 | Igual a `totalCents` del pedido |
| method | string | Copia del `paymentMethod` |
| status | enum | `CAPTURED`, `DECLINED`, `REFUNDED` |
| createdAt / updatedAt | timestamp | UTC |

La pasarela simulada:
- Si `paymentMethod == card_declined`: registra `DECLINED` y devuelve `ok=false` con razón `PAYMENT_DECLINED`.
- Si `paymentMethod == card_ok`: registra `CAPTURED` y devuelve `ok=true`.
- Reembolso: `CAPTURED -> REFUNDED`; si ya está `REFUNDED`, es idempotente (`ok=true`).

### OutboxEvent
| Campo | Tipo | Invariante |
|---|---|---|
| eventId | UUID/string | Único |
| eventType | enum | `OrderCreated`, `OrderConfirmed`, `OrderCancelled` |
| payload/detail | object | Cumple `docs/spec/events/envelope.schema.json` |
| status | enum | `PENDING` -> `PUBLISHED` |
| createdAt / publishedAt | timestamp | UTC |
| expiresAt | epoch seconds | TTL de limpieza (7 días) |

### IdempotencyRecord
| Campo | Tipo | Invariante |
|---|---|---|
| customerId | string | Ámbito de la clave |
| idempotencyKey | string | Header `Idempotency-Key` |
| requestHash | string | SHA-256 hex del body canónico |
| responseStatus | int | 201 |
| responseBody | string/JSON | Respuesta original serializada |
| expiresAt | epoch seconds | TTL 24 h |

### NotificationRecord (dedupe)
| Campo | Tipo | Invariante |
|---|---|---|
| orderId | string | Pedido |
| eventType | string | Tipo de evento notificado |
| sentAt | timestamp | UTC |
| expiresAt | epoch seconds | TTL de limpieza (30 días) |

## 2. Estados e invariantes

```text
Order:
  PENDING --(saga OK)--> CONFIRMED
  PENDING --(saga falla / compensacion)--> CANCELLED
  CONFIRMED y CANCELLED son terminales (no hay transiciones inversas)

Reservation:
  RESERVED --(compensacion)--> RELEASED

Payment:
  CAPTURED --(compensacion)--> REFUNDED
  DECLINED es terminal
```

Invariantes:
- Una orden siempre tiene 1..20 items; `totalCents == sum(quantity * unitPriceCents)`.
- Dinero siempre en centavos enteros (`int64`); nunca floats.
- `Inventory.available` nunca es negativo: la reserva usa condición `available >= :qty`.
- Un pedido solo puede pasar de `PENDING` a `CONFIRMED` o `CANCELLED` una vez; la actualización es condicional.
- Cada evento de dominio se escribe en outbox en la misma transacción que el cambio de estado.
- La misma `Idempotency-Key` + mismo `customerId` + mismo body no crea dos pedidos; mismo key con distinto body es conflicto.
- Las notificaciones no se duplican por `(orderId, eventType)`.

## 3. Identificadores y fechas

- `orderId` y `eventId`: UUID v4 generados por la aplicación (Go `crypto/rand` o librería estándar; sin dependencias innecesarias).
- Timestamps en UTC ISO-8601 (`RFC3339`), generados con reloj inyectable para tests.
- `expiresAt` en epoch seconds para TTL de DynamoDB.

## 4. Eventos de dominio derivados del estado

| Evento | Cuándo | `status` en detalle | Emisor |
|---|---|---|---|
| `OrderCreated` | Transacción de creación de pedido | `PENDING` | `orders-api` (outbox) |
| `OrderConfirmed` | Saga exitosa, transición `PENDING -> CONFIRMED` | `CONFIRMED` | `saga-order-finalizer` (outbox) |
| `OrderCancelled` | Saga fallida/compensada, transición `PENDING -> CANCELLED` | `CANCELLED` + `reason` | `saga-order-finalizer` (outbox) |
