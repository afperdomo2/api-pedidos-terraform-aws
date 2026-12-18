# ADR 0005 — EventBridge Custom Event Bus clásico vs Enhanced Custom Event Bus (`eventsv2`)

- Fecha: 2026-12-17
- Estado: Aceptado

## Contexto

En 2026 EventBridge introdujo un nuevo Custom Event Bus (también referido como `eventsv2` o Enhanced) con retención integrada, ordenamiento FIFO por grupo, replay, deduplicación, subscribers en vez de rules/targets y un modelo de precios por datos transferidos. El bus clásico (rules/targets, archive opcional) sigue disponible. El objetivo del proyecto es aprender reglas, targets, DLQ y EventBridge en un proyecto de cuenta única y bajo volumen.

## Decisión

Usar **EventBridge Custom Event Bus - Classic** (`orders-bus-<env>`) con reglas y targets (CloudWatch Logs para auditoría, SQS para notificaciones, Step Functions para la saga). No se usa `eventsv2` en el núcleo del proyecto.

## Alternativas consideradas

- **Enhanced Custom Event Bus (`eventsv2`):** capacidades superiores para escala enterprise/multi-cuenta; sin embargo, el bus clásico está disponible en todas las regiones, tiene más documentación y ejemplos, el provider de Terraform clásico (`aws_cloudwatch_event_bus`, reglas, targets) es maduro y encaja con el objetivo didáctico de aprender reglas/targets/DLQ. El nuevo bus además cambia el modelo mental (subscribers, filtros, retención/orden/precio), lo que puede distraer del objetivo principal.
- **SNS + SQS directo:** más simple, pero acopla el ruteo al productor y no practica EventBridge.

## Consecuencias

- Positivas: compatible con la mayoría de tutoriales y documentación; modelado claro de reglas por consumidor; costos simples (~USD 1 por millón de eventos custom, dentro de créditos).
- Negativas: sin orden garantizado ni deduplicación nativa; si se necesita retención/replay se debe agregar archive; se documenta como alternativa futura evaluar `eventsv2` cuando el proyecto requiera orden/replay/multi-cuenta.
- Antes de una migración futura, verificar disponibilidad regional, soporte del provider Terraform y costos vigentes.
