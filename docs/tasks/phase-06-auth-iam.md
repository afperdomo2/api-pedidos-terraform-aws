---
phase: 6
name: cognito-auth-iam-audit
status: todo
depends_on: [5]
---

# Fase 6 — Autenticación con Cognito + auditoría IAM

## Objetivo

Proteger la API con Cognito + JWT authorizer, derivar `customerId` del claim `sub`, aplicar ownership en consultas y auditar/endurecer IAM de mínimo privilegio en todas las Lambdas.

## Referencias

- `docs/spec/requirements.md` (FR-2, FR-7; transición F6)
- `docs/spec/api/openapi.yaml` (security, customerId)
- `docs/spec/api/examples.md` (ejemplos con Bearer)
- `docs/spec/iam-matrix.md` (auditoría y simulación)

## Tareas atómicas

- [ ] Spec-first: confirmar en `openapi.yaml` que `customerId` no está en el body y las rutas usan `cognitoJwt`; actualizar `requirements.md`/`examples.md` si hace falta.
- [ ] Crear módulo `cognito`: User Pool (`orders-users-<env>`) y App Client público (`generate_secret = false`) con flujos para pruebas (`ALLOW_USER_PASSWORD_AUTH`, `ALLOW_REFRESH_TOKEN_AUTH`; documentar que producción usa authorization code + PKCE). Email como username/atributo según verificación; MFA off y deletion protection inactive en dev (costo/destroy).
- [ ] Configurar JWT authorizer en HTTP API (`jwt_configuration.issuer` = endpoint del user pool; `audience` = app client id) y `authorization_type = JWT` en `POST /orders` y `GET /orders/{orderId}`.
- [ ] Actualizar `orders-api`: obtener `customerId` de `requestContext.authorizer.jwt.claims.sub`; eliminar `customerId` del body/validación; en GET verificar ownership (`404` si no coincide); devolver `401/403` de API Gateway cuando falte token.
- [ ] Crear usuario de prueba (admin-create-user / admin-set-user-password) y obtener token con `initiate-auth` (bash); documentar comandos en examples/task.
- [ ] Auditoría IAM: revisar cada rol/política contra `iam-matrix.md`, ejecutar `aws iam simulate-principal-policy` para acciones permitidas y denegadas, y ajustar permisos sobrantes.
- [ ] Verificar con `curl` bash: sin token -> 401/403; con token -> 201/200; mismo pedido con otro usuario -> 404; replay idempotente con JWT; ownership.
- [ ] Actualizar evidencia, `STATE.md`, `iam-matrix.md` y tag `phase-06`.

## Archivos esperados (+ / ~)

```text
+ infra/terraform/modules/cognito/{main,variables,outputs,versions}.tf
~ infra/terraform/modules/http-api/*.tf (authorizer y rutas)
~ infra/terraform/environments/dev/main.tf
~ services/cmd/orders-api/main.go
~ services/internal/httpapi/*.go
~ services/internal/validation/*.go
~ docs/STATE.md
~ docs/spec/iam-matrix.md
~ docs/spec/api/examples.md
~ docs/tasks/phase-06-cognito-auth.md
```

## Verificación (bash)

```bash
./scripts/build-lambdas.sh
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan

# Obtener token (ejemplo; ajustar IDs reales de user pool y app client)
export USER_POOL_ID="<pool-id>"
export CLIENT_ID="<client-id>"
export USERNAME="<test-email>"
export PASSWORD="<test-password>"

export TOKEN="$(aws cognito-idp initiate-auth \
  --auth-flow USER_PASSWORD_AUTH \
  --client-id "${CLIENT_ID}" \
  --auth-parameters USERNAME="${USERNAME}",PASSWORD="${PASSWORD}" \
  --query 'AuthenticationResult.IdToken' --output text)"

# Sin token -> 401/403
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{"items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'

# Con token -> 201
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{"items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'

# Simulación IAM (ejemplo)
aws iam simulate-principal-policy \
  --policy-source-arn "arn:aws:iam::<account-id>:role/orders-api-dev" \
  --action-names dynamodb:PutItem dynamodb:Query s3:GetObject \
  --resource-arns "arn:aws:dynamodb:us-east-2:<account-id>:table/orders-dev" \
                  "arn:aws:s3:::bucket-no-permitido"
```

Resultado esperado: sin token `401`/`403`; con token `201` y `customerId` igual al `sub`; GET de pedido de otro usuario `404`; simulación `allowed` para lo permitido e `implicitDeny` para `s3:GetObject`.

## Definition of Done

- [ ] No se acepta `customerId` desde el body.
- [ ] Ambas rutas protegidas con JWT authorizer; token inválido/expirado rechazado.
- [ ] Ownership en GET probado con dos usuarios.
- [ ] Matriz IAM revisada y simulación documentada; sin permisos sobrantes.
- [ ] `STATE.md`, `iam-matrix.md` actualizados y tag `phase-06`.

## Resultado y evidencia

- Fecha:
- Pruebas auth/ownership:
- Resultado simulación IAM:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
