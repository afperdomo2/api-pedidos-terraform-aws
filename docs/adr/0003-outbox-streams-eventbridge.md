# ADR 0003 — Transactional outbox con DynamoDB Streams, Lambda publisher y EventBridge

- Fecha: 2026-12-17
- Estado: Aceptado

## Contexto

Los cambios de estado del pedido deben generar eventos de dominio sin riesgo de perder eventos ni publicar eventos de transacciones que no se confirmaron. Se quiere practicar el patrón outbox, Streams y EventBridge.

## Decisión

Escribir un item `OUTBOX#<eventId>` con `status=PENDING` en la misma transacción DynamoDB que el cambio de estado. Una Lambda `outbox-publisher` consume DynamoDB Streams (`NEW_AND_OLD_IMAGES`), filtra items `OutboxEvent`/`PENDING`, publica el evento en EventBridge (`source=com.orders.service`, `detail-type=OrderCreated|OrderConfirmed|OrderCancelled`) y actualiza el item a `PUBLISHED` con condición `status=PENDING`. El ESM usa fallos parciales para reintentar solo los registros fallidos.

Bus: EventBridge Custom Event Bus - Classic (`orders-bus-<env>`) con reglas y targets (auditoría, notificaciones, saga).

## Alternativas consideradas

- **Publicar desde la Lambda de negocio después del commit:** simple, pero si falla la publicación se pierde el evento (dual write). Es exactamente lo que outbox evita.
- **Escuchar directamente los cambios de DynamoDB Streams como eventos de dominio:** acopla el contrato de eventos al formato interno de la tabla y no permite elegir qué eventos emitir con claridad; el outbox separa el contrato.
- **EventBridge Pipes Streams -> EventBridge:** menos código, pero no se practica el publicador, el marcado idempotente ni el manejo de fallos parciales; se puede evaluar como optimización futura.
- **Bus Enhanced (`eventsv2`, 2026):** ver ADR 0005.

## Consecuencias

- Positivas: consistencia entre estado y evento; entrega at-least-once; el publisher se puede reintentar sin perder eventos; fácil agregar consumidores y reglas.
- Negativas: duplicados posibles (consumidores idempotentes obligatorios); Streams retiene 24 h (si el publisher está caído más tiempo, se pierden eventos del stream; se mitiga con alarma de errores del ESM); el outbox agrega una escritura por evento.
