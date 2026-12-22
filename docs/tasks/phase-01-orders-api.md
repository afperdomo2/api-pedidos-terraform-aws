---
phase: 1
name: orders-api
status: done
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

- [x] Spec-first: ajustar `openapi.yaml`/notas de transición si hace falta; dejar claro el contrato F1 vs objetivo F6.
- [x] Crear `services/go.mod` y estructura `services/cmd/orders-api`, `services/internal/{config,domain,validation,repository,logging,httpapi}` con SDK de AWS v2 (`aws-lambda-go`, `dynamodb`).
- [x] Implementar validación, cálculo de totales en centavos, IDs UUID, timestamps UTC y `TransactWriteItems` (Order META + ITEM#sku).
- [x] Implementar `GET /orders/{id}` con `Query` por PK y respuesta 404 `ORDER_NOT_FOUND` si no existe.
- [x] Logs JSON con `log/slog` (estructura básica; se amplía en F7), sin PII sensible.
- [x] Crear `scripts/build-lambdas.sh`: compilar `GOOS=linux GOARCH=arm64 CGO_ENABLED=0` con `-tags lambda.norpc`, binario `bootstrap` en raíz del zip en `build/`.
- [x] Crear módulos Terraform `dynamodb`, `lambda` (incluye rol IAM y log group), `http-api` reutilizables (con variables y outputs).
- [x] Tabla `orders-dev`: on-demand, PK/SK, SSE AWS-owned, `deletion_protection = false`; Streams y TTL deshabilitados hasta F2/F3.
- [x] Lambda `orders-api-dev`: runtime `provided.al2023`, `architectures = ["arm64"]`, handler `bootstrap`, log group propio retención 7 días; rol IAM propio con DynamoDB `PutItem`/`GetItem`/`Query` sobre la tabla y logs solo a su log group.
- [x] Declarar HTTP API con integración `AWS_PROXY` payload 2.0, rutas públicas `POST /orders` y `GET /orders/{orderId}`, stage `dev` con `auto_deploy`, throttling rate 10 rps / burst 20 y `aws_lambda_permission` acotado.
- [x] `terraform fmt/validate/plan/apply` (con confirmación); construir antes de plan.
- [x] Verificar flujo con `curl` bash y documentar evidencia; actualizar `STATE.md` y tag `phase-01`.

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
+ infra/terraform/modules/lambda/{main,iam,logs,variables,outputs,versions}.tf
+ infra/terraform/modules/lambda/README.md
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

export BASE_URL="$(terraform -chdir=infra/terraform/environments/dev output -raw orders_http_api_stage_invoke_url)"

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

- [x] Pedido e items se escriben atómicamente; no existen pedidos sin items.
- [x] Rol IAM acotado a tabla y log group propio; sin políticas `*FullAccess`.
- [x] Log group con retención 7 días creado por Terraform.
- [x] `curl` de creación y consulta documentados en evidencia.
- [x] Diagrama IAM de la Lambda dibujado y explicado en la entrega de la fase.
- [x] `STATE.md` actualizado y tag `phase-01`.

## Resultado y evidencia

- **Punto 1 (spec-first, 2026-12-19):** `docs/spec/api/openapi.yaml` ahora declara explícitamente que es el contrato objetivo F6+ y agrega `x-dev-transition` con el contrato efectivo F1 (dev: sin JWT, `customerId` requerido en body, `Idempotency-Key` no exigido, GET sin ownership), F2–F5 (`Idempotency-Key` obligatorio) y F6+ (JWT + ownership). Se actualizaron descripciones de `POST /orders`, `GET /orders/{orderId}`, parámetro `Idempotency-Key`, `CreateOrderRequest` y `cognitoJwt`. `docs/spec/api/examples.md` agrega tabla de contrato por fase y sección **Contrato efectivo F1** con `curl` bash (POST sin auth/key con `customerId`, GET sin auth); F2–F5 queda separado. Pendiente continuar desde el punto 2 (estructura Go).

- **Punto 2 (estructura Go, 2026-12-19):** creado `services/go.mod` (módulo `orders-api`, Go `1.27.3`), `go.sum`, `services/cmd/orders-api/main.go` (placeholder `lambda.Start`) y paquetes vacíos en `services/internal/{config,domain,validation,repository,logging,httpapi}`. Dependencias directas: `github.com/aws/aws-lambda-go v1.55.1` y `github.com/aws/aws-sdk-go-v2/service/dynamodb v1.76.2`. Verificado con `gofmt`, `go mod tidy`, `go build ./...`, `go vet ./...` y `go test ./...` (todos OK; sin tests todavía). Pendiente continuar desde el punto 3 (validación/totales/TransactWriteItems).

- **Punto 3 (lógica de creación, 2026-12-19):** implementado `POST /orders` (F1 dev: `customerId` en body, sin JWT ni idempotencia) con: `validation.ValidateCreateOrder` (customerId, items 1..20, SKU pattern/duplicados, quantity 1..100, unitPriceCents, paymentMethod), `domain.NewOrder` (UUID v4 con `crypto/rand`, timestamps UTC truncados a segundo, `lineTotalCents`/`totalCents` en int64, estado `PENDING`, moneda `USD`), `repository.Repository.CreateOrder` (`TransactWriteItems` con `Order` `ORDER#<id>/META` + cada `ITEM#<sku>` vía `attributevalue.MarshalMap`), `config.Load` (`TABLE_NAME`), handler HTTP API v2 (`httpapi.Handler`, cabecera `Content-Type: application/json`, errores `VALIDATION_ERROR`/`ROUTE_NOT_FOUND`/`INTERNAL_ERROR`) y wiring en `cmd/orders-api/main.go`. Tests unitarios agregados para domain, validation, repository y httpapi. Verificado con `gofmt`, `go mod tidy`, `go build ./...`, `go vet ./...`, `go test ./...` y `go test -race ./...` (todos OK). Pendiente continuar desde el punto 4 (`GET /orders/{id}`).

- **Punto 4 (GET /orders/{id}, 2026-12-19):** implementado `repository.GetOrder` con `Query` por `PK = :pk` (`ORDER#<orderId>`, `ConsistentRead=true`), reconstrucción de `Order` + items a partir de `entityType` (`Order`/`OrderItem`), parseo de timestamps UTC y `domain.ErrOrderNotFound` si no existe `META`. Handler `httpapi`: ruta `GET /orders/{orderId}` (lee `PathParameters["orderId"]` o `RawPath`), responde `200` con el pedido o `404 ORDER_NOT_FOUND`; errores de DynamoDB → `500 INTERNAL_ERROR`. Tests agregados en repository/httpapi. Verificado con `gofmt`, `go mod tidy`, `go build ./...`, `go vet ./...`, `go test ./...` y `go test -race ./...` (OK). Pendiente continuar desde el punto 5 (logs JSON con `log/slog`).

- **Punto 5 (logs JSON, 2026-12-19):** implementado `internal/logging` con `slog.NewJSONHandler` hacia stdout: claves `timestamp` (RFC3339 UTC), `level`, `message`, `service`, `environment`; `config.Load` lee `TABLE_NAME` y `ENVIRONMENT` (default `dev`); `cmd/orders-api` crea logger `service=orders-api`; `httpapi.Handler` emite un log `request completed` por request con `route`, `method`, `statusCode`, `outcome`, `durationMs`, `requestId`, `orderId` (cuando aplica) y `error` si es interno. Nunca se loguean body, headers, tokens ni `customerId`. Niveles: INFO éxito, WARN 4xx, ERROR 5xx. Tests: `logging_test.go`, `config_test.go` y test del handler que verifica JSON y ausencia de PII. Verificado con `gofmt`, `go mod tidy`, `go build ./...`, `go vet ./...`, `go test ./...` y `go test -race ./...` (OK). Pendiente continuar desde el punto 6 (script de build de Lambdas).

- **Punto 6 (build de Lambdas, 2026-12-21):** creado `scripts/build-lambdas.sh` (bash, `set -euo pipefail`) que descubre las Lambdas en `services/cmd/*` (o compila solo las indicadas como argumento) y por cada una: compila con `CGO_ENABLED=0 GOOS=linux GOARCH=arm64`, `-trimpath`, `-tags lambda.norpc` y `-ldflags='-s -w -buildid='` a `build/<lambda>/bootstrap`; empaqueta con `zip -X -9` dejando `bootstrap` en la raíz de `build/<lambda>.zip`; verifica el contenido del zip con `unzip -Z1` y avisa si `file` no reporta ARM aarch64; imprime tamaño y `sha256` de cada zip. Variables opcionales `BUILD_DIR`, `LAMBDA_GOOS`, `LAMBDA_GOARCH`. Agregados targets `make build-lambdas` y `make clean-build`. Verificado: `./scripts/build-lambdas.sh` genera `build/orders-api.zip` (1 archivo `bootstrap`, ELF 64-bit ARM aarch64 estático y stripped), funciona invocado desde otro directorio y falla con exit 1 si la Lambda no existe. `build/` y `*.zip` ya están en `.gitignore`. Continuado desde el punto 7 (módulos Terraform).

- **Punto 7 (módulos Terraform, 2026-12-21; ajustado):** creados los módulos reutilizables `dynamodb`, `lambda` y `http-api`. El módulo `lambda` agrupa función, rol IAM, trust policy, permissions policy y log group en un solo límite, organizando recursos en `main.tf`, `iam.tf` y `logs.tf`. El HTTP API crea integración AWS_PROXY payload 2.0, rutas parametrizadas, stage con auto deploy, throttling y permisos de invocación por ruta. Punto 7 completado; continuar desde el punto 8 (tabla `orders-dev`).

- **Punto 8 (tabla DynamoDB, 2026-12-21):** instanciado `modules/dynamodb` en `infra/terraform/environments/dev/main.tf` para crear `orders-dev` con capacidad on-demand, claves string `PK`/`SK`, cifrado en reposo con clave administrada por AWS, protección contra borrado desactivada y Streams, TTL y PITR deshabilitados. Se agregaron outputs `orders_table_name` y `orders_table_arn` y se actualizó el README de `dev`. Pendiente ejecutar Terraform; la tabla está declarada pero todavía no aplicada en AWS. Continuar desde el punto 9 (Lambda, rol IAM y log group).

- **Punto 9 (Lambda y rol IAM, 2026-12-21; módulo consolidado):** instanciado `modules/lambda` en `environments/dev`. Se declara `orders-api-dev` (`provided.al2023`, ARM64, `bootstrap`) con `TABLE_NAME=orders-dev`, `ENVIRONMENT=dev` y log group con retención de 7 días. El módulo crea un rol propio, con trust policy para `lambda.amazonaws.com` y permisos DynamoDB `GetItem`/`PutItem`/`Query` solo sobre `orders-dev`, además de permisos de logs solo sobre su log group. El ARN del log group se referencia directamente dentro del módulo, eliminando el cálculo en `locals.tf` y el enlace entre dos módulos. Outputs y README de `dev` actualizados. La infraestructura sigue declarada pero no aplicada; continuar desde el punto 10 (HTTP API).

- **Punto 10 (HTTP API, 2026-12-21):** instanciado `modules/http-api` en `environments/dev`. Se declara un HTTP API con integración `AWS_PROXY`/payload `2.0`, rutas públicas `POST /orders` y `GET /orders/{orderId}`, stage `dev` con auto deploy y throttling de 10 rps / burst 20. `aws_lambda_permission` restringe la invocación a cada método/ruta del API; el parámetro `{orderId}` se transforma en wildcard en el `source_arn`. Se exponen el ID, endpoint base, stage y URL de invocación en los outputs de `dev`.

- **Punto 11 (validación y despliegue, 2026-12-21):** `make build-lambdas`, `make tf-fmt-check`, `make tf-validate`, `make tf-dev-init`, `make tf-dev-plan` y `make tf-dev-apply` completados. Los tres roots (`bootstrap/state`, `dev`, `prod`) validaron correctamente. El plan propuso 7 recursos nuevos y 1 actualización in-place de la Lambda, sin destrucciones; el apply terminó con `7 added, 1 changed, 0 destroyed`. Se creó el HTTP API `orders-api-dev` (ID `<API_ID>`), integración `<INTEGRATION_ID>`, rutas `POST /orders` y `GET /orders/{orderId}`, stage `dev` y sus dos permisos de invocación. URL del stage: `<API_BASE_URL>`. La Lambda se actualizó con el ZIP compilado.

- **Punto 12 (verificación HTTP, 2026-12-21):** la primera llamada `POST /orders` respondió `404 ROUTE_NOT_FOUND`; el log confirmó que API Gateway invocaba la Lambda, pero el handler comparaba `RawPath` literalmente con `/orders`. Se actualizó el despacho para priorizar `RouteKey` y conservar la ruta fallback; se agregó una regresión para `RawPath=/dev/orders`. `go test ./...` pasó. La Lambda se recompiló y se actualizó con un plan de solo `1 change` (0 add, 0 destroy). Verificación final contra `<API_BASE_URL>`: POST devuelve `201`, `PENDING`, `totalCents=3198`, `orderId=<TEST_ORDER_ID>`; GET de ese ID devuelve `200` con el mismo pedido; GET del ID `00000000-0000-4000-8000-000000000000` devuelve `404 ORDER_NOT_FOUND`. Logs JSON revisados en `/aws/lambda/orders-api-dev`; contienen ruta, método, estado y orderId, sin body ni customerId. El pedido ficticio de prueba permanece en `orders-dev`. La Fase 1 quedó cerrada y etiquetada como `phase-01`.

- Fecha: 2026-12-21.
- Recursos creados / ARNs: tabla `orders-dev`; Lambda `orders-api-dev`; HTTP API `orders-api-dev`, ID `<API_ID>`, stage `dev`, URL `<API_BASE_URL>`.
- Salida resumida de verificación: build ARM64, `fmt-check`, validación Terraform y `go test ./...` correctos; POST `201`, GET `200`, GET inexistente `404 ORDER_NOT_FOUND`; apply final sin destrucciones.
- Incidencias / ajustes: corregido el despacho HTTP para usar `RouteKey` de API Gateway v2 en lugar de depender de una coincidencia literal de `RawPath`.
- Aprendizajes clave: `RouteKey` identifica la ruta seleccionada por HTTP API y evita acoplar el handler a la forma del path crudo o al stage.
- Pendientes / deuda: access logs de API Gateway se agregan en F7; API pública solo en `dev` hasta protegerla con Cognito en F6.
