---
phase: 3
name: events-outbox-eventbridge
status: in_progress
depends_on: [2]
---

# Fase 3 — Eventos: Streams + outbox + EventBridge

## Objetivo

Publicar `OrderCreated` mediante el patrón transactional outbox: escribir el evento en la misma transacción del pedido, consumir DynamoDB Streams con una Lambda publicadora y enviarlo a un bus EventBridge con regla de auditoría a CloudWatch Logs.

## Referencias

- `docs/spec/requirements.md` (FR-4)
- `docs/spec/data-model.md` (Outbox, Streams)
- `docs/spec/events/events.md`, `docs/spec/events/envelope.schema.json`
- `docs/spec/iam-matrix.md` (outbox-publisher, resource policy de logs)
- `docs/plan/architecture.md` (ADR 0003, 0005)

## Tareas atómicas

- [x] Spec-first: validar/ajustar `events.md` y `envelope.schema.json` con el evento real; agregar ejemplos si cambian.
- [x] Extender la transacción de `orders-api` para incluir `OUTBOX#<eventId>` con `OrderCreated` (`PENDING`) usando `detail` conforme al JSON Schema.
- [x] Habilitar Streams en la tabla (`NEW_AND_OLD_IMAGES`); crear log group de auditoría `/aws/events/orders-<env>` con retención 7 días y la resource policy para EventBridge (verificar forma exacta en docs AWS).
- [x] Crear módulo `eventbridge` (bus `orders-bus-<env>`, reglas y targets).
- [x] Crear Lambda `outbox-publisher` + rol propio:
  - ESM de Streams con `starting_position` definido y `ReportBatchItemFailures` si aplica.
  - Filtrar `OutboxEvent`/`PENDING`, publicar con `events:PutEvents`, actualizar outbox a `PUBLISHED` condicionalmente, devolver `batchItemFailures`.
  - Permisos: Streams (`DescribeStream`, `GetRecords`, `GetShardIterator`, `ListStreams`), `UpdateItem` tabla, `events:PutEvents` bus, logs propios.
- [x] Regla `audit`: `source = com.orders.service` (todos los tipos) -> CloudWatch Logs `/aws/events/orders-<env>`.
- [ ] Probar: crear pedido, confirmar aparece `OUTBOX` `PUBLISHED` en DynamoDB, evento en log group de auditoría; simular fallo del publisher y verificar reintento/duplicado benigno.
- [ ] Actualizar evidencia, `STATE.md`, `iam-matrix.md` y tag `phase-03`.

## Archivos esperados (+ / ~)

```text
+ services/cmd/outbox-publisher/main.go
+ services/internal/outbox/*.go
+ services/internal/events/*.go
+ infra/terraform/modules/eventbridge/{main,variables,outputs,versions}.tf
~ services/cmd/orders-api/main.go
~ services/internal/repository/*.go
~ infra/terraform/modules/dynamodb/{main,outputs}.tf (stream)
+ infra/terraform/environments/dev/audit-logs.tf
~ infra/terraform/environments/dev/{main,outputs}.tf
~ docs/STATE.md
~ docs/spec/iam-matrix.md
~ docs/tasks/phase-03-events-outbox-eventbridge.md
```

## Verificación (bash)

```bash
./scripts/build-lambdas.sh
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan
```

```bash
# Crear pedido con idempotencia (dev)
curl -sS -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'

# Ver item outbox
aws dynamodb query \
  --table-name orders-dev \
  --key-condition-expression "PK = :pk" \
  --expression-attribute-values '{":pk":{"S":"OUTBOX#<event-id>"}}'

# Ver eventos de auditoría
aws logs tail /aws/events/orders-dev --since 5m --format short
```

Resultado esperado: item outbox `status=PUBLISHED`; log de auditoría con `detail-type=OrderCreated`, `source=com.orders.service`, `schemaVersion=1`; sin errores en logs del publisher.

## Definition of Done

- [ ] No se puede crear un pedido sin su evento outbox (misma transacción).
- [ ] Publisher idempotente: reentrega no duplica efectos (condición `PENDING -> PUBLISHED`).
- [ ] Regla de auditoría funcionando con retención 7 días y resource policy acotada.
- [ ] Diagrama IAM del publisher y de las resource policies explicado.
- [ ] `STATE.md`, `iam-matrix.md` actualizados y tag `phase-03`.

## Resultado y evidencia

- **Spec-first (2026-12-28):** `events.md` y el JSON Schema describen el envelope completo de EventBridge y exigen consistencia entre `detail-type`, `detail.status` y `reason`; se agregó el ejemplo `OrderConfirmed`. Los tres ejemplos pasan validación JSON Schema 2020-12 y se rechazan combinaciones inválidas de tipo/estado/motivo.
- **Outbox (2026-12-28):** `orders-api` agrega el registro `OUTBOX#<eventId>` y el detalle `OrderCreated` a la misma transacción de pedido, items e idempotencia. `OUTBOX.status` usa `OutboxStatus` (`PENDING`/`PUBLISHED`); `detail.status` conserva `OrderStatus`. Las pruebas verifican claves, estados, detalle, timestamp y expiración de 7 días.
- **Streams y auditoría (2026-12-28):** `orders-dev` queda configurada con Streams `NEW_AND_OLD_IMAGES`; el módulo expone el ARN del stream. Terraform define `/aws/events/orders-dev` con retención de 7 días y una resource policy adjunta únicamente a ese log group, con los principals y acciones de escritura documentados por AWS. La condición `aws:SourceArn` se agregó al crear la regla de auditoría (ver más abajo).
- **EventBridge:** el módulo reutilizable crea el bus clásico `orders-bus-<env>` y ofrece entradas para definir reglas por patrón y sus targets. El root `dev` declara el bus sin reglas ni targets; la regla de auditoría se agrega en el punto 6, sin adelantarse a esa tarea. Se exponen el nombre y ARN del bus.
- **Lógica `outbox-publisher` (2026-12-29):** Lambda en `services/cmd/outbox-publisher/main.go` con el consumidor en `services/internal/outbox/publisher/` y el builder de entrada en `services/internal/events/eventbridge.go`. Filtra `OutboxEvent`/`PENDING`, publica con `events:PutEvents` verificando errores y `FailedEntryCount`, actualiza el outbox con condición `status = PENDING` a `PUBLISHED` + `publishedAt` (trata `ConditionalCheckFailedException` como duplicado benigno) y devuelve `batchItemFailures`. La configuración se dividió por Lambda en `services/internal/config/{env,orders_api,outbox_publisher}.go` y los `main` crean los clientes AWS explícitamente. Tests unitarios con fakes; `gofmt`, `go test ./...`, `go vet ./...` y `make build-lambdas` OK. Logs sin `detail` ni `customerId`.
- **IAM y ESM de `outbox-publisher` (2026-12-29):** el módulo `lambda` acepta ARNs opcionales de DynamoDB Stream y event bus; `environments/dev/main.tf` declara `module "outbox_publisher"` con `dynamodb:UpdateItem` sobre la tabla, acciones de Streams sobre el stream ARN, `events:PutEvents` sobre el bus ARN y logs propios, con variables `ENVIRONMENT`, `TABLE_NAME` y `EVENT_BUS_NAME` y log group `/aws/lambda/outbox-publisher-dev` (7 días). El ESM `aws_lambda_event_source_mapping.outbox_publisher` usa `starting_position = "TRIM_HORIZON"` y `function_response_types = ["ReportBatchItemFailures"]`. Sin `filter_criteria`: el filtrado se hace en el código. Se agregaron outputs de la función, rol y log group.
- **Regla de auditoría (2026-12-29):** `module.orders_eventbridge` declara la regla `orders-audit-dev` con patrón `{"source":["com.orders.service"]}` y target `audit-logs` al log group `/aws/events/orders-dev` (sin `role_arn` ni `input`; la entrega se autoriza por resource policy). La resource policy agrega la condición `aws:SourceArn` con el ARN de la regla en los statements `CreateLogStream` y `PutLogEvents`. `events.md` e `iam-matrix.md` actualizados. Validación y `apply` pendientes por el usuario.
- **Verificación local:** `make test-go` y `make build-lambdas` pasaron. No se ejecutó Terraform ni se desplegaron recursos.
- **Validación Terraform:** los puntos 3–4 fueron validados por el usuario (paso 0); falta revalidar `fmt`, `validate` y `plan` con los cambios de `outbox-publisher` y la regla de auditoría en `infra/terraform/environments/dev`. No se ejecutó ningún comando Terraform por el agente.
- Eventos observados:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
