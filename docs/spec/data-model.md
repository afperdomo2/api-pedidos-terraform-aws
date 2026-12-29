# Modelo de datos — DynamoDB single-table

## 1. Configuración de la tabla

- Nombre: `orders-<env>` (dev: `orders-dev`).
- Modo de capacidad: `PAY_PER_REQUEST` (on-demand).
- Claves: `PK` (partition key, string) y `SK` (sort key, string).
- Cifrado: clave administrada por AWS (SSE AWS-owned) por defecto; KMS propio opcional en F10.
- PITR: deshabilitado en `dev` (costo extra); `deletion_protection = false` en `dev`.
- Streams: deshabilitado en F1–F2; en F3 se habilita con vista `NEW_AND_OLD_IMAGES`.
- TTL: atributo `expiresAt` (epoch seconds), habilitado en F2.
- GSIs iniciales: ninguno. Listar pedidos por cliente queda fuera de alcance (se podría agregar un GSI1 `CUSTOMER#<customerId>` / `ORDER#<createdAt>` en una extensión futura).

## 2. Layout de items

| Entidad | PK | SK | Atributos principales |
|---|---|---|---|
| Order | `ORDER#<orderId>` | `META` | `entityType=Order`, `orderId`, `customerId`, `status` (`PENDING`/`CONFIRMED`/`CANCELLED`), `totalCents`, `currency`, `paymentMethod`, `cancellationReason?`, `createdAt`, `updatedAt` |
| OrderItem | `ORDER#<orderId>` | `ITEM#<sku>` | `entityType=OrderItem`, `sku`, `quantity`, `unitPriceCents`, `lineTotalCents` |
| Reservation | `ORDER#<orderId>` | `RESERVATION#<sku>` | `entityType=Reservation`, `orderId`, `sku`, `quantity`, `status` (`RESERVED`/`RELEASED`), `createdAt`, `updatedAt` |
| Payment | `ORDER#<orderId>` | `PAYMENT` | `entityType=Payment`, `orderId`, `amountCents`, `method`, `status` (`CAPTURED`/`DECLINED`/`REFUNDED`), `createdAt`, `updatedAt` |
| Inventory | `INVENTORY#<sku>` | `META` | `entityType=Inventory`, `sku`, `available`, `updatedAt` |
| Idempotency | `IDEMPOTENCY#<customerId>#<idempotencyKey>` | `META` | `entityType=Idempotency`, `customerId`, `idempotencyKey`, `requestHash`, `responseStatus`, `responseBody`, `createdAt`, `expiresAt` |
| Outbox | `OUTBOX#<eventId>` | `META` | `entityType=OutboxEvent`, `eventId`, `eventType`, `aggregateId` (orderId), `detail` (map/JSON), `status` (`OutboxStatus`: `PENDING`/`PUBLISHED`), `createdAt`, `publishedAt?`, `expiresAt` |
| Notification dedupe | `NOTIFICATION#<orderId>#<eventType>` | `META` | `entityType=Notification`, `orderId`, `eventType`, `sentAt`, `expiresAt` |

Notas de claves:
- `idempotencyKey` permitido: `^[A-Za-z0-9_-]{8,128}$` (evita colisiones con `#` y caracteres problemáticos).
- `requestHash` es SHA-256 hexadecimal en minúsculas del body canónico definido en FR-3 de `docs/spec/requirements.md`.
- Los SKUs del pedido no pueden repetirse dentro del mismo pedido (validación en la API); por eso `ITEM#<sku>` es único.
- Todos los timestamps se guardan como string ISO-8601 UTC; `expiresAt` como número epoch seconds.
- `Order.status` y `Outbox.detail.status` describen el estado del pedido (`OrderStatus`); `Outbox.status` describe el estado de publicación (`OutboxStatus`). DynamoDB guarda ambos como strings.

## 3. Access patterns

| Operación | Acceso DynamoDB | Notas |
|---|---|---|
| Crear pedido (F1) | `TransactWriteItems`: Put Order `META`, Put cada `ITEM#<sku>` | 1 + N items (N <= 20), límite transacción 100 items / 4 MB |
| Crear pedido con idempotencia (F2) | `TransactWriteItems`: Put Order, Put items, Put Idempotency con condición `attribute_not_exists(PK) OR expiresAt < :now` | Si falla condición de idempotencia -> leer registro y decidir replay/conflicto |
| Consultar idempotencia | `GetItem` en `IDEMPOTENCY#<customerId>#<key>` / `META` | Comparar `requestHash`; si `expiresAt < now`, tratar como expirado |
| Crear pedido con outbox (F3) | `TransactWriteItems`: Put Order, Put items, Put Idempotency, Put Outbox `OUTBOX#<eventId>` | Todo o nada: no existe pedido sin evento ni evento sin pedido |
| Consultar pedido | `Query` PK=`ORDER#<orderId>` (devuelve `META`, `ITEM#...`, `PAYMENT`, `RESERVATION#...`) | Filtrar por `entityType` en la respuesta; verificar ownership en F6 (`customerId == sub`) |
| Consultar inventario | `GetItem` `INVENTORY#<sku>` / `META` | Usado por `saga-inventory` y scripts de seed |
| Reservar stock (F5) | `TransactWriteItems`: Put `RESERVATION#<sku>` (condición `attribute_not_exists(PK)`) + Update `INVENTORY#<sku>` (`available = available - :qty`, condición `available >= :qty`) | Si ya existe reserva `RESERVED`, devolver `ok=true` (idempotente); si existe `RELEASED`, tratar según regla de negocio de la fase |
| Liberar stock (F5) | `TransactWriteItems`: Update `RESERVATION#<sku>` (`RESERVED -> RELEASED`, condición `status = RESERVED`) + Update `INVENTORY#<sku>` (`available = available + :qty`) | Si la reserva ya está `RELEASED`, no-op idempotente |
| Cobrar pago (F5) | `PutItem` `PAYMENT` con condición `attribute_not_exists(PK)` | Si ya existe `CAPTURED`, `ok=true`; si `DECLINED`, `ok=false`; si `REFUNDED`, devolver `ok=false`/según fase |
| Reembolsar pago (F5) | `UpdateItem` `PAYMENT` (`CAPTURED -> REFUNDED`, condición `status = CAPTURED`) | Si ya `REFUNDED`, no-op idempotente; si `DECLINED`, no hay nada que reembolsar |
| Confirmar/cancelar pedido (F5) | `TransactWriteItems`: Update Order `META` (`status: PENDING -> target`, condición `status = PENDING`) + Put Outbox del evento final | Si la condición falla, leer Order: si ya está en el estado objetivo -> `ok=true` sin nuevo outbox; si está en el otro estado terminal -> `ok=false` con razón |
| Publicar outbox (F3) | Streams entrega registros; Update `OUTBOX#<eventId>` (`PENDING -> PUBLISHED`, condición `status = PENDING`) | Si la condición falla porque ya está `PUBLISHED`, tratar como duplicado benigno |
| Dedupe notificación (F4) | `PutItem` `NOTIFICATION#<orderId>#<eventType>` con condición `attribute_not_exists(PK)` | Si falla condición -> notificación ya enviada; borrar mensaje SQS y continuar |
| Consultar outbox/auditoría | No requiere API; logs de auditoría en CloudWatch Logs `/aws/events/orders-<env>` | El outbox se consume por Streams, no por query |

## 4. Transacciones y consistencia

- `TransactWriteItems` es atómico: si una condición falla, no se escribe nada.
- No se puede operar dos veces el mismo item dentro de una transacción (por eso las operaciones de pedido y outbox tienen claves distintas).
- Cada transacción de creación: 1 Order + N Items (<=20) + 1 Idempotency + 1 Outbox = máximo 23 items (límite 100).
- Errores esperados:
  - `TransactionCanceledException` con `CancellationReasons` que indica qué condición falló (idempotencia, inventario, estado del pedido).
  - `ConditionalCheckFailedException` en operaciones condicionales simples (reservar, cobrar, dedupe).
- Consistencia: las lecturas de pedido después de crear usan lectura eventual por defecto; en tests se puede usar `ConsistentRead = true` en `GetItem` si se requiere. `Query` sobre la misma PK tras la transacción es consistente en la práctica para el caso de uso; si se necesita estricta, usar `ConsistentRead = true`.
- TTL: DynamoDB elimina items vencidos de forma asíncrona (puede tardar horas); nunca se usa TTL como condición de negocio sin chequeo explícito de `expiresAt`.

## 5. Streams y outbox

- Vista: `NEW_AND_OLD_IMAGES` (permite ver el estado anterior y nuevo).
- El `outbox-publisher` procesa registros con `NewImage.entityType == "OutboxEvent"` y `NewImage.status == "PENDING"`.
- Para cada registro: arma el evento EventBridge desde `detail`/`eventType`, llama `events:PutEvents` y luego actualiza el item a `PUBLISHED` con condición `status = PENDING`.
- Fallos: el ESM usa `ReportBatchItemFailures`; los registros fallidos se reintentan. Si se publica y falla el update, se re-publica (at-least-once); consumidores idempotentes.
- Eventos con `publishedAt` y TTL de limpieza de 7 días en outbox; la retención de auditoría real está en CloudWatch Logs (7 días).
- Streams retiene registros 24 h; si el publisher está deshabilitado más tiempo, se pierden eventos del stream. Se mitiga con alarma de errores del ESM (F7) y despliegue ordenado.

## 6. Capacidad y costos

- On-demand evita planear WCU/RCU y es adecuado para tráfico de práctica.
- Cada pedido con saga: ~3-4 transacciones + updates de estado + eventos; sigue siendo costo de centavos a este volumen.
- Dimensiones de métricas: nunca usar `orderId`/`customerId` como dimensiones de CloudWatch.
