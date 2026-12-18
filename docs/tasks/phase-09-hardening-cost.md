---
phase: 9
name: hardening-cost
status: todo
depends_on: [8]
---

# Fase 9 — Endurecimiento y control de costos

## Objetivo

Limitar el blast radius y el gasto: concurrencia reservada por Lambda, throttling de API Gateway, timeouts/memoria ajustados, revisión de retención de logs, presupuesto y cierre de auditoría IAM.

## Referencias

- `docs/spec/requirements.md` (FR-9, NFR)
- `docs/spec/nfr.md`
- `docs/plan/costs-and-risks.md`
- `docs/spec/iam-matrix.md`

## Tareas atómicas

- [ ] Spec-first: documentar límites concretos elegidos (concurrencia, throttling, timeouts, memoria) en `nfr.md`.
- [ ] Configurar `reserved_concurrent_executions` en cada Lambda con valores pequeños y seguros (ej. orders-api 5; outbox-publisher/notifier/saga-* 2 cada una; total reservado pequeño frente al límite de cuenta). Verificar que los valores no bloqueen la operación normal.
- [ ] Ajustar throttling de API Gateway (stage/rutas): rate y burst conservadores para dev (ej. rate 5 rps / burst 10), documentando trade-off con pruebas.
- [ ] Revisar y fijar timeouts y memoria de cada Lambda (orders-api corto, notifier acorde a SQS, saga con margen para DynamoDB); no aumentar sin medición.
- [ ] Verificar que todos los log groups (incluidos access logs y auditoría) tienen retención 7 días; no hay log groups huérfanos sin retención.
- [ ] Revisar presupuesto (límite, alertas, email confirmado) y consumo actual en Billing/Budgets; ajustar si hace falta.
- [ ] Cierre de auditoría IAM: revisar `iam-matrix.md` vs políticas reales; sin permisos sobrantes; simular denegaciones clave.
- [ ] Verificar límites: probar throttling (ráfaga de requests con bucle `curl` -> 429) y que la API sigue respondiendo dentro del límite.
- [ ] Actualizar evidencia, `STATE.md`, `nfr.md`, `costs-and-risks.md` y tag `phase-09`.

## Archivos esperados (+ / ~)

```text
~ infra/terraform/modules/lambda-function/*.tf (concurrencia, timeout, memoria)
~ infra/terraform/modules/http-api/*.tf (throttling)
~ infra/terraform/environments/dev/main.tf
~ docs/STATE.md
~ docs/spec/nfr.md
~ docs/plan/costs-and-risks.md
~ docs/tasks/phase-09-hardening-cost.md
```

## Verificación (bash)

```bash
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan

# Ver configuración de concurrencia/timeout/memoria
aws lambda get-function-configuration --function-name orders-api-dev \
  --query '{Timeout:Timeout,MemorySize:MemorySize,Reserved:ReservedConcurrentExecutions}'

# Verificar throttling (ráfaga; esperar algunos 429 y luego 201)
for i in $(seq 1 30); do
  curl -sS -o /dev/null -w "%{http_code}\n" -X POST "${BASE_URL}/orders" \
    -H "Authorization: Bearer ${TOKEN}" \
    -H "Content-Type: application/json" \
    -H "Idempotency-Key: $(uuidgen)" \
    -d '{"items":[{"sku":"SKU-001","quantity":1,"unitPriceCents":1599}],"paymentMethod":"card_ok"}'
done

# Verificar retención de log groups
aws logs describe-log-groups \
  --query 'logGroups[?starts_with(logGroupName, `/aws/lambda/`) && starts_with(logGroupName, `/aws/lambda/`)].[logGroupName,retentionInDays]' \
  --output table
```

Resultado esperado: configuraciones aplicadas en todas las Lambdas; ráfaga muestra 429 y no agota créditos; todos los log groups con retención 7; presupuesto y alertas vigentes.

## Definition of Done

- [ ] Cada Lambda tiene concurrencia reservada, timeout y memoria documentados.
- [ ] Throttling probado y documentado.
- [ ] Auditoría de logs y presupuesto sin pendientes.
- [ ] IAM sin permisos sobrantes.
- [ ] `STATE.md` actualizado y tag `phase-09`.

## Resultado y evidencia

- Fecha:
- Límites configurados:
- Prueba de throttling:
- Revisión de costos/IAM:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
