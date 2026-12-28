---
phase: 2
name: idempotency-validation
status: done
depends_on: [1]
---

# Fase 2 — Idempotencia y validación

## Objetivo

Hacer `Idempotency-Key` obligatorio, endurecer la validación de entrada y garantizar que reintentos no creen pedidos duplicados, con replay de la respuesta original y conflicto (409) si el payload cambia.

## Referencias

- `docs/spec/requirements.md` (FR-1, FR-3)
- `docs/spec/api/openapi.yaml` (secciones de idempotencia)
- `docs/spec/data-model.md` (Idempotency y TTL)
- `docs/spec/iam-matrix.md` (sin cambios de permisos)

## Tareas atómicas

- [x] Spec-first: confirmar en `openapi.yaml` y `requirements.md` que `Idempotency-Key` es obligatorio desde F2; actualizar notas de transición.
- [x] Validar header `Idempotency-Key` (`^[A-Za-z0-9_-]{8,128}$`), `customerId` no vacío, items 1..20, SKU único por pedido, quantity 1..100, unitPriceCents entero en rango, paymentMethod en enum, sin campos desconocidos.
- [x] Implementar hash SHA-256 del body canónico y registro de idempotencia en DynamoDB (`IDEMPOTENCY#<customerId>#<key>` / `META`) con TTL 24 h (`expiresAt`).
- [x] Transacción única: Order + Items + Idempotency con condición `attribute_not_exists(PK) OR expiresAt < :now`; manejar `TransactionCanceledException` y `ConditionalCheckFailedException`.
- [x] En replay con mismo hash: devolver status/body guardados y header `Idempotency-Replayed: true`.
- [x] En misma key con hash distinto: `409 IDEMPOTENCY_CONFLICT`.
- [x] Habilitar TTL (`expiresAt`) en la tabla Terraform.
- [x] Pruebas unitarias de validación/idempotency (pueden ampliarse en F8).
- [x] Verificar el comportamiento de idempotencia: Postman confirma crear/replay/conflicto; las pruebas unitarias cubren header faltante y body inválido; la prueba del repositorio confirma la condición transaccional de unicidad para requests concurrentes.
- [x] Actualizar evidencia, `STATE.md` y tag `phase-02`.

## Archivos esperados (+ / ~)

```text
+ services/internal/idempotency/*.go
~ services/cmd/orders-api/main.go
~ services/internal/validation/*.go
~ services/internal/repository/*.go
~ services/internal/httpapi/*.go
~ infra/terraform/modules/dynamodb/*.tf
~ infra/terraform/environments/dev/main.tf
~ docs/STATE.md
~ docs/tasks/phase-02-idempotency-validation.md
~ docs/spec/api/examples.md
```

## Verificación (bash)

```bash
./scripts/build-lambdas.sh
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan

export BASE_URL="<api-url-dev>"
export KEY="test-key-$(date +%s)"

# Primera vez -> 201, Idempotency-Replayed: false
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ${KEY}" \
  -d '{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'

# Replay -> mismo 201 y body, Idempotency-Replayed: true
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ${KEY}" \
  -d '{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'

# Conflicto -> 409 IDEMPOTENCY_CONFLICT
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ${KEY}" \
  -d '{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":2,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'

# Sin header -> 400 IDEMPOTENCY_KEY_REQUIRED
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -d '{"customerId":"dev-customer-1","items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'
```

Resultado esperado: un solo pedido creado; replay devuelve el mismo `orderId`; conflicto 409; sin header 400; `attribute_exists`/TTL configurados en la tabla.

## Definition of Done

- [x] DynamoDB crea el pedido e Idempotency en una transacción con condición atómica sobre la key; como máximo una transacción concurrente puede crear el pedido. La prueba unitaria verifica la condición.
- [x] TTL habilitado y condición de expiración explícita (`expiresAt < :now`) verificadas por configuración y pruebas unitarias.
- [x] Validaciones devuelven 400 con `ErrorResponse` consistente; cubierto por pruebas unitarias.
- [x] `STATE.md` actualizado y tag `phase-02`.

## Resultado y evidencia

- **Pruebas Go (2026-12-28):** `make test-go` pasó. Incluye validación de clave faltante/inválida, JSON malformado y múltiples valores JSON (400 con `ErrorResponse` y sin llamada al repositorio), hash canónico, expiración, condición de la transacción, replay y conflicto.
- **Build (2026-12-28):** `make build-lambdas` pasó para `linux/arm64`.
- **Postman (confirmado por el usuario):** en la carpeta de idempotencia se ejecutaron los pasos Crear, Replay y Conflicto en orden. Resultados: 201, 201 con respuesta original/replay y 409 `IDEMPOTENCY_CONFLICT`.
- **Concurrencia:** `TransactWriteItems` guarda pedido e idempotencia atómicamente y la condición `attribute_not_exists(PK) OR expiresAt < :now` evita dos creaciones para la misma key. La prueba unitaria verifica la condición; no se ejecutó una prueba de carga HTTP concurrente.
- **TTL:** la tabla tiene TTL habilitado sobre `expiresAt`; la prueba unitaria verifica el timestamp de expiración y la condición explícita de expiración. La eliminación física de items por TTL es asíncrona y no se usa como garantía de idempotencia.
- **Infraestructura al cierre:** el usuario ejecutó `make tf-dev-destroy`; la infraestructura de aplicación en `dev` queda pendiente de recreación si se requiere, usando la configuración local del backend.
- **Deuda:** ampliar pruebas E2E/concurrentes en Fase 8.
