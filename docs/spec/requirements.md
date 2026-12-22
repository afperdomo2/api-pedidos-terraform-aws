# Requisitos

Versión: 0.1 (base SDD, 2026-12-17)
Alcance: especificación del sistema objetivo final. Cada task de fase indica qué parte se implementa y qué comportamiento transitorio existe hasta que la fase correspondiente se complete.

## 1. Objetivo y actores

- **Cliente autenticado:** crea pedidos y consulta su estado.
- **API de pedidos:** valida, persiste, aplica idempotencia y publica eventos de dominio.
- **Servicios internos (Lambdas/Step Functions/SQS):** ejecutan notificaciones y la saga de pedido.
- **Operador/desarrollador:** despliega con Terraform, verifica con `curl`/AWS CLI/CloudWatch y destruye recursos.

## 2. Alcance

**Dentro:**
- `POST /orders` y `GET /orders/{orderId}`.
- DynamoDB single-table con Orders, Items, Inventory, Reservations, Payments, Idempotency, Outbox y Notification dedupe.
- Eventos `OrderCreated`, `OrderConfirmed`, `OrderCancelled` vía Streams + outbox + EventBridge.
- Notificaciones asíncronas simuladas con SQS + DLQ.
- Saga con Step Functions y compensación.
- Cognito + JWT authorizer.
- Observabilidad, pruebas y endurecimiento.
- Fases opcionales: KMS propio (F10) y dominio propio (F11).

**Fuera:**
- Catálogo de productos, frontend, gestión de usuarios, pagos reales, emails reales, multi-región/multi-cuenta, VPC/NAT, WAF, RDS/Aurora, OpenSearch, tablas globales.

## 3. Requisitos funcionales

### FR-1 Crear pedido
- `POST /orders` autenticado (a partir de F6; en F1–F5 API pública solo en `dev`).
- Body: `items` (1..20 items, cada uno con `sku`, `quantity` 1..100, `unitPriceCents` entero positivo) y `paymentMethod` (`card_ok` | `card_declined`).
- El servidor calcula `lineTotalCents = quantity * unitPriceCents` y `totalCents = sum(lineTotalCents)`; moneda fija `USD`; sin floats.
- `customerId` se obtiene del claim `sub` del JWT (F6+). Transitoriamente en F1–F5 se acepta `customerId` en el body solo para desarrollo; se elimina en F6.
- Escribe atómicamente en DynamoDB: `Order` con estado `PENDING`, sus `Item`s, registro de idempotencia (F2+) y evento `OrderCreated` en outbox (F3+).
- Respuesta `201` con el pedido creado.

### FR-2 Consultar pedido
- `GET /orders/{orderId}` autenticado (F6+); devuelve `Order` con `items`, estado, totales y timestamps.
- Si el pedido no existe o no pertenece al cliente autenticado (`customerId != sub`), responde `404`.
- Antes de F6 (dev): sin auth y sin verificación de ownership; `customerId` no se valida contra token.

### FR-3 Validación e idempotencia
- En F1 (solo dev), `Idempotency-Key` no es obligatorio. Desde F2 es obligatorio y debe cumplir `^[A-Za-z0-9_-]{8,128}$`.
- Ámbito de la clave: por cliente (`customerId`) + clave; almacenada en DynamoDB con `requestHash` (SHA-256 del body canónico), `responseStatus`, `responseBody` y `expiresAt` (TTL 24 h).
- El body canónico se obtiene después de decodificar y validar el JSON: se normaliza `customerId` quitando espacios al inicio/final; se serializan los campos en el orden `customerId`, `items`, `paymentMethod` y, dentro de cada item, `sku`, `quantity`, `unitPriceCents`, sin espacios insignificantes; se conserva el orden del array `items`. Cambiar el orden de propiedades JSON o los espacios no cambia el hash; cambiar valores o reordenar items sí.
- Primera petición: crea pedido, items y registro de idempotencia en una sola transacción condicional (`attribute_not_exists(PK) OR expiresAt < :now`).
- Replay con la misma clave vigente y el mismo hash: devuelve el mismo status y body guardados (sin crear otro pedido); header `Idempotency-Replayed: true`. La creación original devuelve `Idempotency-Replayed: false`.
- Misma clave con body distinto: `409` con código `IDEMPOTENCY_CONFLICT`.
- Clave faltante desde F2: `400 IDEMPOTENCY_KEY_REQUIRED`. Clave con formato inválido u otra validación fallida: `400 VALIDATION_ERROR` con detalle; no se crea pedido.
- TTL es limpieza asíncrona; la condición de expiración explícita en la transacción es la que garantiza semántica correcta.

### FR-4 Eventos y auditoría
- Todo cambio de estado relevante escribe un evento en outbox dentro de la misma transacción que el cambio (F3+).
- `outbox-publisher` consume DynamoDB Streams, publica en EventBridge (`source = com.orders.service`, `detail-type` = tipo de evento) y marca el item `PUBLISHED` con actualización condicional.
- Eventos de dominio: `OrderCreated` (al crear pedido), `OrderConfirmed` (saga exitosa), `OrderCancelled` (saga fallida).
- Regla de auditoría en EventBridge envía todos los eventos de dominio a CloudWatch Logs (`/aws/events/orders-<env>`, retención 7 días).
- Entrega at-least-once: duplicados posibles; consumidores idempotentes.

### FR-5 Notificaciones
- Regla EventBridge para `OrderCreated/Confirmed/Cancelled` -> cola SQS estándar con DLQ.
- Lambda `notifier` consume SQS en batch, con `ReportBatchItemFailures`; deduplica por `(orderId, eventType)` en DynamoDB antes de simular el envío.
- El envío se simula con un log JSON estructurado (sin email real).
- Mensajes fallidos tras `maxReceiveCount` (3–5) quedan en la DLQ para inspección y redrive manual.

### FR-6 Saga de pedido
- `OrderCreated` dispara una ejecución de Step Functions Standard (F5+).
- Pasos: reservar stock (por cada item) -> cobrar pago simulado -> confirmar pedido.
- Si la reserva falla (stock insuficiente o SKU inexistente): no se cobra; cancelar pedido.
- Si el cobro se declina (`paymentMethod = card_declined`): liberar stock reservado; cancelar pedido.
- Si confirmar falla técnicamente: reembolsar pago capturado, liberar stock y cancelar pedido.
- La cancelación/confirmación actualiza `Order` y escribe el evento correspondiente en outbox en una transacción condicional desde `PENDING`.
- Tareas idempotentes; cada paso puede reintentarse sin duplicar efectos.

### FR-7 Autenticación (F6)
- Cognito User Pool + App Client público (sin secret).
- HTTP API JWT authorizer configurado con issuer del user pool y audience del app client.
- Rutas `POST /orders` y `GET /orders/{orderId}` con `authorization_type = JWT`; sin token válido -> `401/403` de API Gateway.
- `customerId` se toma de `requestContext.authorizer.jwt.claims.sub`; se elimina del body de la request.

### FR-8 Observabilidad (F7)
- Logs JSON estructurados (`log/slog`) con `requestId`, `traceId` (si existe), `orderId` cuando aplique, `eventType`, `outcome`, `durationMs`; sin tokens, secretos ni PII sensible.
- Métricas de negocio vía CloudWatch Embedded Metric Format (EMF): `OrdersCreated`, `OrdersConfirmed`, `OrdersCancelled`, `PaymentFailures`, `NotificationsSent`, `NotificationsFailed` (<= 10 métricas custom).
- Alarmas (<= 5): errores 5xx de API, errores de Lambda `orders-api`, errores de Lambda `notifier`, mensajes visibles en DLQ >= 1, ejecuciones fallidas de Step Functions. Notifican a SNS topic con suscripción email.
- Dashboard con métricas de API, Lambdas, SQS/DLQ, Step Functions y negocio.
- Access logs de HTTP API en CloudWatch Logs con retención 7 días.
- X-Ray activo en Lambdas y Step Functions; en Go, instrumentar llamadas clave (SDK X-Ray o ADOT/OTel a verificar en F7). Nota: HTTP API no soporta trazado activo de API Gateway según documentación vigente; las trazas empiezan en Lambda.

### FR-9 Pruebas y endurecimiento (F8–F9)
- Tests unitarios Go con fakes para repositorio/reloj/IDs, cubriendo validación, idempotencia, outbox, notifier y tareas de saga.
- Script E2E bash contra el stack desplegado: happy path, pago rechazado con compensación, stock insuficiente, idempotencia, 401 sin token.
- Límites: `reserved_concurrent_executions` por Lambda, throttling de API Gateway, timeouts/memoria ajustados, retención de logs 7 días, presupuesto revisado.

### FR-10 Opcionales
- **FR-10a (F10):** KMS CMK con rotación para DynamoDB, SQS y CloudWatch Logs, con key policy y permisos por servicio; costo fijo aceptado explícitamente.
- **FR-10b (F11):** dominio propio con ACM regional + API Gateway custom domain + Route 53 alias; CloudFront solo si se decide con frontend y caching deshabilitado para la API.

## 4. Requisitos no funcionales (resumen)

Detalle en `docs/spec/nfr.md`.

- **Costo:** mantenerse en créditos/free tier de práctica; sin NAT/WAF/Aurora/OpenSearch/Global Tables; presupuesto desde F0.
- **Seguridad:** mínimo privilegio por Lambda, Cognito JWT, ownership en consultas, cifrado en reposo/tránsito, sin secretos en repo/estado.
- **Confiabilidad:** transacciones DynamoDB, outbox at-least-once, consumidores idempotentes, DLQ, retries/compensación en saga.
- **Observabilidad:** logs estructurados, métricas de baja cardinalidad, alarmas accionables, trazas.
- **Mantenibilidad:** módulos Terraform, documentación SDD en `docs/`, ADRs, tests, `gofmt`, `terraform fmt/validate`.
- **Región:** una sola región (`us-east-2` por defecto, parametrizable).
- **Idioma:** docs en español; código, nombres, logs y respuestas API en inglés.

## 5. Trazabilidad requisito -> fase

| Requisito | Fases |
|---|---|
| FR-1, FR-2 | F1 (base), F2 (validación/idempotencia), F6 (auth/ownership) |
| FR-3 | F2 |
| FR-4 | F3 |
| FR-5 | F4 |
| FR-6 | F5 |
| FR-7 | F6 |
| FR-8 | F7 |
| FR-9 | F8, F9 |
| FR-10 | F10, F11 (opcionales) |

## 6. Notas de transición (dev)

- **F1–F5:** API pública sin JWT, `customerId` en el body, `Idempotency-Key` no obligatorio en F1 y obligatorio desde F2. Solo para `dev`; nunca usar datos reales; destruir al terminar de practicar.
- **F6:** se activa JWT en las rutas, se toma `customerId` del token, se elimina del body y se agrega verificación de ownership en `GET /orders/{orderId}`.
- El contrato final en `docs/spec/api/openapi.yaml` refleja el estado objetivo F6+; las tasks de F1–F5 documentan las diferencias transitorias.
