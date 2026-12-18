---
phase: 5
name: saga-step-functions
status: todo
depends_on: [4]
---

# Fase 5 — Saga con Step Functions

## Objetivo

Orquestar el pedido con Step Functions Standard: reservar stock, cobrar con pasarela simulada y confirmar; si algo falla, compensar (liberar stock, reembolsar) y cancelar, emitiendo `OrderConfirmed` u `OrderCancelled` por outbox.

## Referencias

- `docs/spec/requirements.md` (FR-6)
- `docs/spec/saga.md` (flujo, tareas, matriz de fallos, idempotencia)
- `docs/spec/data-model.md` (reservas, pagos, finalizador)
- `docs/spec/events/events.md` (regla saga)
- `docs/spec/iam-matrix.md` (roles de saga y de Step Functions)
- `docs/spec/domain-model.md`

## Tareas atómicas

- [ ] Spec-first: cerrar decisión de compensación en fallo técnico de `ChargePayment` (recomendado: `RefundPayment` idempotente antes de `ReleaseStock`) y actualizar `saga.md`.
- [ ] Crear `services/internal/saga`, `services/internal/payment` y los 3 commands: `saga-inventory`, `saga-payment`, `saga-order-finalizer`.
  - `saga-inventory`: acciones `reserve`/`release` con transacciones condicionales e idempotencia.
  - `saga-payment`: acciones `charge`/`refund`; `card_declined` -> `DECLINED` + `ok=false`; `card_ok` -> `CAPTURED`; refund idempotente.
  - `saga-order-finalizer`: acciones `confirm`/`cancel`; transición condicional `PENDING -> terminal` + outbox `OrderConfirmed`/`OrderCancelled` en la misma transacción.
- [ ] Crear módulo `step-functions` con state machine Standard, definición ASL (Task/Choice/Retry/Catch/ResultPath), log group 7 días y rol:
  - Rol state machine: trust `states.amazonaws.com`; `lambda:InvokeFunction` sobre las 3 Lambdas de saga.
  - Rol target EventBridge: trust `events.amazonaws.com`; `states:StartExecution` sobre la state machine.
- [ ] Regla EventBridge `saga`: `OrderCreated` -> Step Functions, input `$.detail`.
- [ ] Crear 3 Lambdas con roles IAM propios (DynamoDB `GetItem`/`PutItem`/`UpdateItem` sobre tabla; logs propios) y log groups 7 días.
- [ ] Crear `scripts/seed-inventory.sh` (AWS CLI, idempotente) para cargar stock inicial de SKUs de prueba (ej. `SKU-001`, `SKU-002`).
- [ ] Verificar escenarios: happy path -> `CONFIRMED` + `OrderConfirmed` + notificación; `card_declined` -> `CANCELLED` (`PAYMENT_DECLINED`) + stock liberado + `OrderCancelled`; stock insuficiente -> `CANCELLED` sin cobro; SKU inexistente; reentrega/duplicado.
- [ ] Actualizar evidencia, `STATE.md`, `iam-matrix.md`, `saga.md` y tag `phase-05`.

## Archivos esperados (+ / ~)

```text
+ services/cmd/saga-inventory/main.go
+ services/cmd/saga-payment/main.go
+ services/cmd/saga-order-finalizer/main.go
+ services/internal/saga/*.go
+ services/internal/payment/*.go
+ services/internal/repository/*.go (ampliaciones)
+ infra/terraform/modules/step-functions/{main,variables,outputs,versions}.tf
+ infra/terraform/modules/step-functions/definition.asl.json (o inline verificado)
+ scripts/seed-inventory.sh
~ infra/terraform/environments/dev/main.tf
~ docs/STATE.md
~ docs/spec/iam-matrix.md
~ docs/spec/saga.md
~ docs/tasks/phase-05-saga.md
```

## Verificación (bash)

```bash
./scripts/build-lambdas.sh
./scripts/seed-inventory.sh
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan
```

```bash
export BASE_URL="<api-url-dev>"
export PAYMENT="card_ok"   # o card_declined

ORDER_ID="$(curl -sS -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d "{\"customerId\":\"dev-customer-1\",\"items\":[{\"sku\":\"SKU-001\",\"quantity\":1,\"unitPriceCents\":1599}],\"paymentMethod\":\"${PAYMENT}\"}" \
  | jq -r '.orderId')"

# Polling hasta estado terminal
for i in $(seq 1 30); do
  STATUS="$(curl -sS "${BASE_URL}/orders/${ORDER_ID}" | jq -r '.status')"
  echo "${STATUS}"
  [ "${STATUS}" != "PENDING" ] && break
  sleep 2
done
```

Resultado esperado: `CONFIRMED` con stock decrementado y notificación `OrderConfirmed`; con `card_declined` -> `CANCELLED`, stock restaurado, notificación `OrderCancelled`; log group de la state machine/Step Functions muestra ejecución exitosa o compensada.

## Definition of Done

- [ ] Saga feliz y al menos 2 rutas de fallo verificadas con evidencia.
- [ ] Tareas idempotentes ante reintentos/duplicados.
- [ ] Roles IAM acotados (state machine solo invoca las 3 Lambdas; target solo inicia la state machine).
- [ ] Input de Step Functions sin secretos/PII innecesaria.
- [ ] `STATE.md`, `iam-matrix.md`, `saga.md` actualizados y tag `phase-05`.

## Resultado y evidencia

- Fecha:
- Escenarios ejecutados y resultados:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
