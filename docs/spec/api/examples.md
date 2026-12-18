# Ejemplos de la API (bash / curl)

> Todos los ejemplos usan sintaxis bash (WSL Ubuntu), nunca PowerShell.
> El contrato completo está en `docs/spec/api/openapi.yaml`.

## Variables de entorno de ejemplo

```bash
export AWS_REGION="us-east-2"
export BASE_URL="https://<api-id>.execute-api.${AWS_REGION}.amazonaws.com/dev"
```

## Estado final (F6+): con JWT e Idempotency-Key

```bash
export TOKEN="<jwt-id-or-access-token>"
export IDEMPOTENCY_KEY="$(uuidgen)"

curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ${IDEMPOTENCY_KEY}" \
  -d '{
    "items": [
      {"sku": "SKU-001", "quantity": 2, "unitPriceCents": 1599}
    ],
    "paymentMethod": "card_ok"
  }'
```

Respuesta esperada (`201 Created`, header `Idempotency-Replayed: false`):

```json
{
  "orderId": "2f1e8c7a-4b3d-4c2e-9f10-1a2b3c4d5e6f",
  "customerId": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "status": "PENDING",
  "items": [
    {
      "sku": "SKU-001",
      "quantity": 2,
      "unitPriceCents": 1599,
      "lineTotalCents": 3198
    }
  ],
  "totalCents": 3198,
  "currency": "USD",
  "paymentMethod": "card_ok",
  "createdAt": "2026-12-17T12:00:00Z",
  "updatedAt": "2026-12-17T12:00:00Z"
}
```

### Replay idempotente

Repetir exactamente el mismo request con el mismo `IDEMPOTENCY_KEY` y el mismo body:

```bash
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ${IDEMPOTENCY_KEY}" \
  -d '{
    "items": [
      {"sku": "SKU-001", "quantity": 2, "unitPriceCents": 1599}
    ],
    "paymentMethod": "card_ok"
  }'
```

Esperado: mismo `201` y mismo body, header `Idempotency-Replayed: true`; no se crea otro pedido.

### Conflicto de idempotencia

Misma key con otro body:

```bash
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ${IDEMPOTENCY_KEY}" \
  -d '{
    "items": [
      {"sku": "SKU-001", "quantity": 1, "unitPriceCents": 1599}
    ],
    "paymentMethod": "card_ok"
  }'
```

Esperado: `409 Conflict` con `error.code = IDEMPOTENCY_CONFLICT`.

### Consultar pedido

```bash
export ORDER_ID="<order-id>"

curl -sS -i "${BASE_URL}/orders/${ORDER_ID}" \
  -H "Authorization: Bearer ${TOKEN}"
```

Esperado: `200` con el pedido; tras la saga el estado será `CONFIRMED` o `CANCELLED`.

### Pago rechazado (compensación)

```bash
curl -sS -X POST "${BASE_URL}/orders" \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{
    "items": [
      {"sku": "SKU-001", "quantity": 1, "unitPriceCents": 1599}
    ],
    "paymentMethod": "card_declined"
  }'
```

Esperado tras la saga: pedido `CANCELLED` con `cancellationReason = PAYMENT_DECLINED`, stock liberado y evento `OrderCancelled`.

### Sin token (F6+)

```bash
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{"items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'
```

Esperado: `401` (o `403` según el rechazo del JWT authorizer) generado por API Gateway.

## Estado transitorio dev (F1–F5): sin JWT y con customerId en el body

> Solo para `dev`. En F2 ya se exige `Idempotency-Key`; en F1 no.

```bash
curl -sS -i -X POST "${BASE_URL}/orders" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{
    "customerId": "dev-customer-1",
    "items": [
      {"sku": "SKU-001", "quantity": 2, "unitPriceCents": 1599}
    ],
    "paymentMethod": "card_ok"
  }'

curl -sS -i "${BASE_URL}/orders/${ORDER_ID}"
```

En F6 se elimina `customerId` del body y ambas rutas exigen `Authorization: Bearer <token>`.

## Códigos y errores esperados

| HTTP | Cuándo | Cuerpo |
|---|---|---|
| 201 | Pedido creado o replay idempotente | `Order` |
| 400 | Validación fallida / `Idempotency-Key` faltante o inválido | `ErrorResponse` (`VALIDATION_ERROR`, `IDEMPOTENCY_KEY_REQUIRED`) |
| 401 | Token ausente/inválido (API Gateway, F6+) | `GatewayError` |
| 404 | Pedido inexistente o no perteneciente al cliente (F6+) | `ErrorResponse` (`ORDER_NOT_FOUND`) |
| 409 | Misma key con payload distinto | `ErrorResponse` (`IDEMPOTENCY_CONFLICT`) |
| 429 | Throttling de API Gateway | `GatewayError` |
| 500 | Error interno | `ErrorResponse` (`INTERNAL_ERROR`) |
