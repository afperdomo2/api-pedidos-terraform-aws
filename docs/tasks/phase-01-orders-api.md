---
phase: 1
name: orders-api
status: todo
depends_on: [0]
---

# Fase 1 — API mínima de pedidos

## Objetivo

Crear la tabla DynamoDB single-table, la Lambda `orders-api` en Go y el HTTP API con `POST /orders` y `GET /orders/{id}`, con logs de 7 días, rol IAM propio y throttling base.

## Referencias

- `docs/spec/requirements.md` (FR-1, FR-2; notas de transición dev)
- `docs/spec/api/openapi.yaml`, `docs/spec/api/examples.md`
- `docs/spec/data-model.md`
- `docs/spec/iam-matrix.md`
- `docs/spec/domain-model.md`

## Nota de transición dev

En esta fase la API es pública y `customerId` viene en el body (solo `dev`). `Idempotency-Key` aún no es obligatorio (entra en F2); JWT y ownership entran en F6. Documentar esta diferencia en `examples.md`/task.

## Tareas atómicas

- [ ] Spec-first: ajustar `openapi.yaml`/notas de transición si hace falta; dejar claro el contrato F1 vs objetivo F6.
- [ ] Crear `services/go.mod` y estructura `services/cmd/orders-api`, `services/internal/{config,domain,validation,repository,logging,httpapi}` con SDK de AWS v2 (`aws-lambda-go`, `dynamodb`).
- [ ] Implementar validación, cálculo de totales en centavos, IDs UUID, timestamps UTC y `TransactWriteItems` (Order META + ITEM#sku).
- [ ] Implementar `GET /orders/{id}` con `Query` por PK y respuesta 404 `ORDER_NOT_FOUND` si no existe.
- [ ] Logs JSON con `log/slog` (estructura básica; se amplía en F7), sin PII sensible.
- [ ] Crear `scripts/build-lambdas.sh`: compilar `GOOS=linux GOARCH=arm64 CGO_ENABLED=0` con `-tags lambda.norpc`, binario `bootstrap` en raíz del zip en `build/`.
- [ ] Crear módulos Terraform `dynamodb`, `lambda-role`, `lambda-function`, `http-api` reutilizables (con variables y outputs).
- [ ] Tabla `orders-dev`: on-demand, PK/SK, SSE AWS-owned, `deletion_protection = false`; Streams y TTL deshabilitados hasta F2/F3.
- [ ] Lambda `orders-api-dev`: runtime `provided.al2023`, `architectures = ["arm64"]`, handler `bootstrap`, log group propio retención 7 días; rol IAM propio con DynamoDB `PutItem`/`GetItem`/`Query` sobre la tabla y logs solo a su log group.
- [ ] HTTP API con integración `AWS_PROXY` payload 2.0, rutas `POST /orders` y `GET /orders/{id}`, stage `dev` con `auto_deploy` y throttling base (ej. rate 10 rps / burst 20); `aws_lambda_permission` acotado.
- [ ] `terraform fmt/validate/plan/apply` (con confirmación); construir antes de plan.
- [ ] Verificar flujo con `curl` bash y documentar evidencia; actualizar `STATE.md` y tag `phase-01`.

## Archivos esperados (+ / ~)

```text
+ services/go.mod
+ services/go.sum
+ services/cmd/orders-api/main.go
+ services/internal/config/config.go
+ services/internal/domain/*.go
+ services/internal/validation/*.go
+ services/internal/repository/*.go
+ services/internal/logging/*.go
+ services/internal/httpapi/*.go
+ scripts/build-lambdas.sh
+ infra/terraform/modules/dynamodb/{main,variables,outputs,versions}.tf
+ infra/terraform/modules/lambda-role/{main,variables,outputs,versions}.tf
+ infra/terraform/modules/lambda-function/{main,variables,outputs,versions}.tf
+ infra/terraform/modules/http-api/{main,variables,outputs,versions}.tf
+ infra/terraform/environments/dev/main.tf (y ajustes en versions/providers/locals/outputs)
~ docs/STATE.md
~ docs/tasks/phase-01-orders-api.md
~ docs/spec/api/examples.md (si se agregan ejemplos dev)
```

## Verificación (bash)

```bash
./scripts/build-lambdas.sh
terraform -chdir=infra/terraform/environments/dev fmt -check -recursive
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan

export BASE_URL="<api-url-dev>"

# Crear pedido (dev: customerId en body)
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -d '{
    "customerId": "dev-customer-1",
    "items": [{"sku": "SKU-001", "quantity": 2, "unitPriceCents": 1599}],
    "paymentMethod": "card_ok"
  }'

# Consultar pedido
curl -sS -i "${BASE_URL}/orders/<order-id>"
```

Resultado esperado: `201` con `status=PENDING`, `totalCents=3198`, timestamps; `GET` devuelve el mismo pedido; logs JSON visibles en CloudWatch Logs; un id inexistente devuelve `404`.

## Definition of Done

- [ ] Pedido e items se escriben atómicamente; no existen pedidos sin items.
- [ ] Rol IAM acotado a tabla y log group propio; sin políticas `*FullAccess`.
- [ ] Log group con retención 7 días creado por Terraform.
- [ ] `curl` de creación y consulta documentados en evidencia.
- [ ] Diagrama IAM de la Lambda dibujado y explicado en la entrega de la fase.
- [ ] `STATE.md` actualizado y tag `phase-01`.

## Resultado y evidencia

- Fecha:
- Recursos creados / ARNs:
- Salida resumida de verificación:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
