---
phase: 7
name: observability
status: todo
depends_on: [6]
---

# Fase 7 — Observabilidad

## Objetivo

Hacer observable todo el flujo: logs JSON con correlación, métricas de negocio con EMF, X-Ray en Lambdas y Step Functions, alarmas accionables a SNS email, dashboard y access logs de la API.

## Referencias

- `docs/spec/requirements.md` (FR-8)
- `docs/spec/nfr.md` (sección 4)
- `docs/spec/iam-matrix.md` (X-Ray, SNS topic policy)
- `docs/plan/costs-and-risks.md` (límites de free tier y cardinalidad)

## Tareas atómicas

- [ ] Spec-first: confirmar nombres exactos de métricas de API Gateway HTTP API, EMF y permisos X-Ray con documentación vigente antes de codificar; actualizar `nfr.md` si cambian.
- [ ] Estandarizar logging en `services/internal/logging`: JSON con `timestamp`, `level`, `message`, `service`, `environment`, `requestId`, `traceId`, `orderId`, `eventType`, `outcome`, `durationMs`, `error`; middleware/helper por Lambda; nunca tokens/PII.
- [ ] Agregar métricas EMF en `orders-api`, `notifier` y `saga-order-finalizer` (y/o donde ocurra el evento): `OrdersCreated`, `OrdersConfirmed`, `OrdersCancelled`, `PaymentFailures`, `NotificationsSent`, `NotificationsFailed`; dimensiones solo `Environment`, `EventType`, `Outcome`.
- [ ] Activar X-Ray en Lambdas (`tracing_config` Active) + permisos X-Ray en roles; activar tracing en Step Functions + permisos en su rol; instrumentar llamadas AWS clave en Go (evaluar SDK X-Ray vs ADOT/OTel y documentar decisión). Nota: HTTP API no soporta X-Ray activo de API Gateway; documéntalo.
- [ ] Crear módulo `observability`: SNS topic `orders-alerts-<env>` + suscripción email (por variable) + topic policy para CloudWatch; 5 alarmas:
  1. API Gateway 5xx >= 1 en 5 min.
  2. Lambda `orders-api` Errors >= 1.
  3. Lambda `notifier` Errors >= 1.
  4. SQS DLQ `ApproximateNumberOfMessagesVisible` >= 1.
  5. Step Functions `ExecutionsFailed` >= 1.
- [ ] Crear 1 dashboard CloudWatch con widgets de API, Lambdas, SQS/DLQ, Step Functions y métricas de negocio.
- [ ] Configurar access logs de HTTP API en log group con retención 7 días (sin tokens; verificar formato de variables de HTTP API).
- [ ] Confirmar suscripción email SNS; probar al menos una alarma (ej. forzar error/fallo) y verificar notificación.
- [ ] Verificar logs, métricas EMF, trazas X-Ray y dashboard; actualizar evidencia, `STATE.md`, `nfr.md`, `runbooks/troubleshooting.md`, tag `phase-07`.

## Archivos esperados (+ / ~)

```text
+ infra/terraform/modules/observability/{main,variables,outputs,versions}.tf
~ infra/terraform/environments/dev/main.tf
~ infra/terraform/modules/http-api/*.tf (access logs)
~ services/internal/logging/*.go
~ services/cmd/*/main.go (instrumentación)
~ infra/terraform/modules/lambda-function/*.tf (tracing_config)
~ infra/terraform/modules/lambda-role/*.tf o políticas de roles (X-Ray)
~ infra/terraform/modules/step-functions/*.tf (tracing)
~ docs/STATE.md
~ docs/spec/nfr.md
~ docs/spec/iam-matrix.md
~ docs/runbooks/troubleshooting.md
~ docs/tasks/phase-07-observability.md
```

## Verificación (bash)

```bash
./scripts/build-lambdas.sh
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan
```

```bash
# Tras crear un pedido con token:
aws logs tail /aws/lambda/orders-api-dev --since 5m --format short
aws logs tail /aws/lambda/notifier-dev --since 5m --format short
aws cloudwatch list-metrics --namespace "OrdersApp/dev"
aws cloudwatch describe-alarms --alarm-name-prefix "orders-dev" --output table

# Forzar alarma de DLQ enviando mensaje inválido (si aplica) o invocar Lambda fallida de prueba
aws sqs send-message --queue-url "<queue-url>" --message-body '{"invalid":true}'
```

Resultado esperado: logs JSON correlacionados por `orderId`/`requestId`; métricas `OrdersCreated`/`OrdersConfirmed`/`OrdersCancelled` visibles; trazas X-Ray de invocaciones Lambda; alarma en estado `ALARM` y email recibido; dashboard muestra actividad; access logs con status/routeKey.

## Definition of Done

- [ ] Todos los log groups tienen retención 7 días (verificar consola/CLI).
- [ ] <= 6 métricas custom, 5 alarmas, 1 dashboard (dentro de límites gratuitos).
- [ ] Sin tokens/PII en logs; sin IDs únicos como dimensiones.
- [ ] Suscripción SNS confirmada y al menos una alarma probada.
- [ ] `STATE.md`, `nfr.md`, `iam-matrix.md` actualizados y tag `phase-07`.

## Resultado y evidencia

- Fecha:
- Métricas/alarmas/dashboards:
- Prueba de alarma y notificación:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
