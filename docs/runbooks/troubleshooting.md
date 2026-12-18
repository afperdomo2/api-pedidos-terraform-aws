# Runbook — Troubleshooting

Guía rápida de diagnóstico para el proyecto. Se amplía a medida que avanzan las fases.

> Estado actual: sin infraestructura desplegada; este runbook se usa desde Fase 1.

## 1. Diagnóstico por síntoma

| Síntoma | Dónde mirar primero | Causas típicas | Cómo diagnosticar |
|---|---|---|---|
| `500 Internal server error` en HTTP API | Logs de Lambda `orders-api-dev`; `aws lambda get-policy` | Falta `aws_lambda_permission` de API Gateway; respuesta no es JSON válido; handler panic | `aws logs tail /aws/lambda/orders-api-dev --since 5m --format short`; revisar policy de Lambda |
| `401`/`403` con token válido (F6) | JWT authorizer, `issuer`, `audience`, expiración | Token expirado; issuer o audience incorrectos; usar ID token vs access token incorrecto; flujo de auth no habilitado | Decodificar token (sin exponerlo en logs) y comparar claims `iss`/`aud`/`client_id`; revisar doc del JWT authorizer de HTTP API |
| `400 VALIDATION_ERROR` | Logs de `orders-api`; body enviado | Campos faltantes, SKU duplicado, cantidad fuera de rango, `Idempotency-Key` inválido | Revisar `error.details` en la respuesta; comparar con OpenAPI/validación Go |
| `409 IDEMPOTENCY_CONFLICT` | Registro de idempotencia | Misma key con body distinto | Es comportamiento esperado; usar nueva key o mismo body |
| `403`/`AccessDenied` en DynamoDB/EventBridge/SQS | Rol de ejecución de la Lambda, política inline, ARN | Acción faltante; recurso con ARN incorrecto (tabla/stream/bus/cola); región equivocada | Revisar CloudWatch Logs de Lambda; `aws iam simulate-principal-policy` (F6); comparar ARN real vs política |
| Evento no llega a EventBridge | Outbox en DynamoDB, Streams, logs del publisher | Outbox no `PENDING`; ESM deshabilitado; error de `PutEvents` (permiso/bus); evento no matchea regla | Consultar item `OUTBOX#...`; `aws logs tail /aws/lambda/outbox-publisher-dev`; métricas de Streams/ESM; revisar patrón de regla (`source`, `detail-type`) |
| Evento no llega a SQS | Queue policy, regla EventBridge, logs/metrics del bus | Falta permiso `sqs:SendMessage` a `events.amazonaws.com`; `aws:SourceArn` incorrecto; regla deshabilitada | `aws sqs get-queue-attributes`; revisar policy de cola; métricas de la regla/EventBridge |
| Mensajes en DLQ | Logs del `notifier`, mensaje en DLQ | Mensaje inválido/veneno; error de dedupe DynamoDB; timeout de Lambda menor que procesamiento | Leer mensaje de DLQ (`aws sqs receive-message`), revisar logs del notifier por `requestId`/messageId |
| Saga no avanza / queda `PENDING` | Step Functions execution history; logs de Lambdas de saga; regla `saga` | Target sin rol `states:StartExecution`; Lambda de saga con permisos faltantes; `Choice` con ruta incorrecta; condición de negocio fallida sin compensación | `aws stepfunctions list-executions --state-machine-arn "<arn>"`; `aws stepfunctions get-execution-history`; revisar `ok=false`/`reason` en output |
| Pedido `CANCELLED` inesperado | Step Functions history; `cancellationReason`; logs de `saga-*` | Stock insuficiente; `card_declined`; error técnico; SKU inexistente | Revisar detalle del pedido y logs de la saga; seed de inventario (`seed-inventory.sh`) |
| Notificación duplicada | DynamoDB dedupe; logs notifier | Reentrega SQS/EventBridge; fallo después de log y antes de borrar mensaje | Buscar `NOTIFICATION#...`; confirmar condición `attribute_not_exists`; es aceptable at-least-once con dedupe, revisar condición |
| Alarma no notifica | Suscripción SNS, topic policy, estado de alarma | Email sin confirmar; falta permiso `sns:Publish` a CloudWatch; `treat_missing_data` | Revisar suscripción SNS; `aws cloudwatch describe-alarms`; probar con `set-alarm-state` en dev |
| Costos más altos de lo esperado | Budgets/Billing, métricas custom, logs sin retención | Dimensiones de alta cardinalidad (orderId/customerId); log groups sin retención; recursos olvidados | Revisar `list-metrics` y log groups; validar etiquetas; seguir sección de costos del runbook destroy |
| `terraform destroy` falla | Ver `docs/runbooks/destroy.md` | Bucket no vacío; deletion protection; dependencias | Seguir orden de destrucción y errores comunes documentados |

## 2. Comandos bash útiles

```bash
# Logs de una Lambda (requiere aws cli v2)
aws logs tail /aws/lambda/orders-api-dev --since 15m --format short

# Invocar una Lambda manualmente para aislar problemas
aws lambda invoke \
  --function-name outbox-publisher-dev \
  --payload '{"Records":[]}' \
  --cli-binary-format raw-in-base64-out \
  /tmp/outbox-response.json && cat /tmp/outbox-response.json

# Consultar un pedido directamente en DynamoDB (PK del pedido)
aws dynamodb query \
  --table-name orders-dev \
  --key-condition-expression "PK = :pk" \
  --expression-attribute-values '{":pk":{"S":"ORDER#<order-id>"}}'

# Estado de la state machine y ultimas ejecuciones
aws stepfunctions list-executions \
  --state-machine-arn "arn:aws:states:us-east-2:<account-id>:stateMachine:saga-orders-dev" \
  --max-results 5

# Colas y DLQ
aws sqs list-queues --queue-name-prefix orders
aws sqs get-queue-attributes \
  --queue-url "<queue-url>" \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible

# Alarmas
aws cloudwatch describe-alarms --alarm-name-prefix orders-dev --output table

# Estado del plan/créditos Free Tier
aws freetier get-account-plan-state
```

## 3. Regla de diagnóstico

1. Identificar el componente exacto donde se rompió el flujo (API -> DynamoDB -> Streams -> publisher -> EventBridge -> SQS/Step Functions -> Lambda).
2. Buscar el `orderId` o `requestId` en los logs estructurados; no imprimir tokens ni PII.
3. Verificar permisos IAM y resource policies antes de cambiar código.
4. Corregir la causa raíz, volver a ejecutar la verificación de la task y registrar la evidencia.
