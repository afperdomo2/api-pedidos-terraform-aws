---
phase: 4
name: notifications-sqs-dlq
status: todo
depends_on: [3]
---

# Fase 4 — Notificaciones con SQS + DLQ

## Objetivo

Entregar notificaciones asíncronas y resilientes: regla EventBridge para eventos de pedido -> cola SQS con DLQ -> Lambda notifier idempotente que simula el envío con logs.

## Referencias

- `docs/spec/requirements.md` (FR-5)
- `docs/spec/events/events.md` (regla notify)
- `docs/spec/data-model.md` (Notification dedupe)
- `docs/spec/iam-matrix.md` (notifier, queue policy)
- `docs/plan/costs-and-risks.md` (SQS/DLQ)

## Tareas atómicas

- [ ] Spec-first: confirmar formato de mensaje SQS (envelope completo de EventBridge) y regla de dedupe.
- [ ] Crear módulo `sqs` con cola estándar `notifications-<env>`, DLQ, redrive policy (`maxReceiveCount` 3–5), retención de mensajes, cifrado por defecto AWS y `visibility_timeout_seconds` >= 6x timeout de Lambda.
- [ ] Crear queue policy que permita `events.amazonaws.com` `sqs:SendMessage` con `aws:SourceArn` de la regla y `aws:SourceAccount`.
- [ ] Crear regla EventBridge `notify` para `OrderCreated`, `OrderConfirmed`, `OrderCancelled` -> target SQS.
- [ ] Crear Lambda `notifier` + rol propio + log group 7 días + ESM SQS con `ReportBatchItemFailures`.
  - Permisos: SQS (`ReceiveMessage`, `DeleteMessage`, `GetQueueAttributes`, `ChangeMessageVisibility`) solo sobre la cola; DynamoDB `PutItem` para dedupe; logs propios.
  - Lógica: parsear envelope, simular email con log estructurado, deduplicar por `NOTIFICATION#<orderId>#<eventType>` con condición `attribute_not_exists(PK)`; si ya existe, borrar y continuar.
- [ ] Probar: pedido -> mensaje SQS procesado -> log de notificación; reenvío duplicado -> no duplica notificación; mensaje inválido -> reintentos -> DLQ.
- [ ] Actualizar evidencia, `STATE.md`, `iam-matrix.md` y tag `phase-04`.

## Archivos esperados (+ / ~)

```text
+ services/cmd/notifier/main.go
+ services/internal/notifier/*.go
+ infra/terraform/modules/sqs/{main,variables,outputs,versions}.tf
~ infra/terraform/environments/dev/main.tf
~ infra/terraform/modules/eventbridge/*.tf
~ infra/terraform/modules/dynamodb/*.tf (si hace falta habilitar TTL para Notification)
~ docs/STATE.md
~ docs/spec/iam-matrix.md
~ docs/tasks/phase-04-notifications.md
```

## Verificación (bash)

```bash
./scripts/build-lambdas.sh
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan
```

```bash
# Crear pedido y esperar notificación
curl -sS -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'

aws logs tail /aws/lambda/notifier-dev --since 5m --format short

# Ver cola y DLQ
aws sqs get-queue-attributes --queue-url "<queue-url>" --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible
aws sqs get-queue-attributes --queue-url "<dlq-url>" --attribute-names ApproximateNumberOfMessages

# Probar DLQ: enviar un mensaje inválido a la cola (ver task/entrega para el JSON exacto)
aws sqs send-message --queue-url "<queue-url>" --message-body '{"invalid":true}'
```

Resultado esperado: log JSON de notificación simulada una sola vez por evento; mensaje inválido termina en DLQ tras `maxReceiveCount`; reentrega no duplica log de notificación.

## Definition of Done

- [ ] Queue policy acotada a la regla EventBridge.
- [ ] ESM con `ReportBatchItemFailures`; solo se reintenta lo fallido.
- [ ] DLQ probada y observable en consola/CLI.
- [ ] Permisos del notifier no incluyen DLQ ni acciones DynamoDB innecesarias.
- [ ] `STATE.md`, `iam-matrix.md` actualizados y tag `phase-04`.

## Resultado y evidencia

- Fecha:
- Pruebas happy path / duplicado / DLQ:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
