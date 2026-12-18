# ADR 0002 — DynamoDB single-table on-demand

- Fecha: 2026-12-17
- Estado: Aceptado

## Contexto

Se necesita persistir Orders, Items, Inventory, Reservations, Payments, Idempotency, Outbox y dedupe de notificaciones, con bajo costo y operación simple, practicando modelado NoSQL y transacciones.

## Decisión

Una sola tabla DynamoDB `orders-<env>` con PK/SK string, capacidad `PAY_PER_REQUEST`, Streams (`NEW_AND_OLD_IMAGES`) desde F3, TTL en `expiresAt` desde F2, sin GSIs inicialmente. Claves y access patterns documentados en `docs/spec/data-model.md`.

## Alternativas consideradas

- **Tablas separadas por entidad:** más intuitivas para quien viene de SQL, pero no se practica single-table y se pierde la atomicidad multi-entidad en una sola transacción (aunque DynamoDB soporta transacciones entre tablas, el modelo didáctico single-table era objetivo).
- **Capacidad provisionada:** requiere planear WCU/RCU y no aporta para tráfico de práctica.
- **GSI por cliente:** útil para listar pedidos por cliente, pero no está en el alcance inicial; se puede añadir después.

## Consecuencias

- Positivas: transacciones atómicas para pedido + items + idempotencia + outbox; un solo recurso que operar/monitorear; costo on-demand.
- Negativas: modelo menos intuitivo; límite de 100 items/4 MB por transacción (se valida máximo 20 items por pedido); TTL es limpieza asíncrona y requiere condición explícita de expiración; sin listado por cliente.
