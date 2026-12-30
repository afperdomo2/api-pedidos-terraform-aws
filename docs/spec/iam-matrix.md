# Matriz IAM — mínimo privilegio por Lambda

> Regla: cada Lambda tiene su propio rol. Un rol es identidad + trust policy (quién puede asumirlo) + permissions policy (qué puede hacer sobre qué recursos). Las políticas resource-based (permisos que otros servicios tienen para invocar un recurso nuestro) se listan aparte.

## 1. Esquema mental

```text
   Lambda: orders-api ──asume──► ROL: orders-api-dev
                                  ├─ Trust policy: lambda.amazonaws.com -> sts:AssumeRole
                                  └─ Permissions policy:
                                       ├─ logs:CreateLogStream, logs:PutLogEvents
                                       │    -> arn:aws:logs:us-east-2:<acct>:log-group:/aws/lambda/orders-api-dev:*
                                       └─ dynamodb:PutItem, GetItem, Query
                                            -> arn:aws:dynamodb:us-east-2:<acct>:table/orders-dev
```

- **Trust policy:** responde “¿quién puede asumir este rol?”. Para Lambdas: `Service: lambda.amazonaws.com`, acción `sts:AssumeRole`.
- **Permissions policy:** responde “¿qué puede hacer el rol y sobre qué recursos?”. Acciones específicas + ARNs específicos; evitar `*` y políticas administradas amplias.
- Los logs se limitan al log group de la propia función (`<log_group_arn>:*`).
- No se usa `iam:PassRole` dentro de roles de ejecución de Lambda.

## 2. Roles de ejecución de Lambda

| Función | Fase | Trust | Permissions policy (acciones -> recurso) |
|---|---|---|---|
| `orders-api-dev` | F1 (amplía F2/F3/F6/F7) | `lambda.amazonaws.com` | DynamoDB `dynamodb:PutItem`, `dynamodb:GetItem`, `dynamodb:Query` -> tabla `orders-dev`; Logs `logs:CreateLogStream`, `logs:PutLogEvents` -> su log group `:*`. En F7 se agregan permisos X-Ray (`xray:PutTraceSegments`, `xray:PutTelemetryRecords`; verificar recurso en doc vigente). |
| `outbox-publisher-dev` | F3 (amplía F7) | `lambda.amazonaws.com` | DynamoDB Streams `dynamodb:DescribeStream`, `dynamodb:GetRecords`, `dynamodb:GetShardIterator`, `dynamodb:ListStreams` -> stream ARN de `orders-dev`; DynamoDB `dynamodb:UpdateItem` -> tabla `orders-dev`; EventBridge `events:PutEvents` -> bus `orders-bus-dev`; Logs `logs:CreateLogStream`, `logs:PutLogEvents` -> su log group `:*`. X-Ray en F7. |
| `notifier-dev` | F4 (amplía F7) | `lambda.amazonaws.com` | SQS `sqs:ReceiveMessage`, `sqs:DeleteMessage`, `sqs:GetQueueAttributes`, `sqs:ChangeMessageVisibility` -> cola `notifications-dev` (no a la DLQ); DynamoDB `dynamodb:PutItem` -> tabla (dedupe); Logs -> su log group. X-Ray en F7. |
| `saga-inventory-dev` | F5 (amplía F7) | `lambda.amazonaws.com` | DynamoDB `dynamodb:GetItem`, `dynamodb:PutItem`, `dynamodb:UpdateItem` -> tabla; Logs -> su log group. X-Ray en F7. |
| `saga-payment-dev` | F5 (amplía F7) | `lambda.amazonaws.com` | DynamoDB `dynamodb:GetItem`, `dynamodb:PutItem`, `dynamodb:UpdateItem` -> tabla; Logs -> su log group. X-Ray en F7. |
| `saga-order-finalizer-dev` | F5 (amplía F7) | `lambda.amazonaws.com` | DynamoDB `dynamodb:GetItem`, `dynamodb:PutItem`, `dynamodb:UpdateItem` -> tabla; Logs -> su log group. X-Ray en F7. |

Notas:
- Las transacciones `TransactWriteItems` se autorizan por las acciones de cada operación interna: `Put` -> `PutItem`, `Update` -> `UpdateItem`, `Delete` -> `DeleteItem`, `ConditionCheck` -> `ConditionCheckItem` (fuente: documentación AWS “Using IAM with DynamoDB transactions”). Las funciones anteriores no usan `ConditionCheck` separado ni `DeleteItem`; si se agregara, se añade la acción exacta.
- `dynamodb:LeadingKeys` permitiría acotar por partition key; se evaluará como endurecimiento opcional en F6/F9 si no interfiere con transacciones multi-clave.
- `lambda:InvokeFunction` no lo necesitan las Lambdas; lo necesita el rol de Step Functions para invocarlas.

## 3. Roles de servicio (no son Lambdas)

### State machine de Step Functions (`saga-orders-dev`)
- **Trust policy:** `Service: states.amazonaws.com` -> `sts:AssumeRole`.
- **Permissions policy:**
  - `lambda:InvokeFunction` -> ARNs de `saga-inventory-dev`, `saga-payment-dev`, `saga-order-finalizer-dev`.
  - F7: `xray:PutTraceSegments`, `xray:PutTelemetryRecords`, `xray:GetSamplingRules`, `xray:GetSamplingTargets` -> `*` (verificar acciones y recursos exactos en doc de Step Functions X-Ray; las acciones de X-Ray suelen requerir `*`).
  - Si en F7 se habilita logging de ejecución a CloudWatch Logs, agregar aquí las acciones de logs que exija Step Functions (verificar documentación vigente antes de implementar).

### Rol del target de EventBridge para iniciar Step Functions (`events-start-saga-dev`)
- **Trust policy:** `Service: events.amazonaws.com` -> `sts:AssumeRole`.
- **Permissions policy:** `states:StartExecution` -> ARN de la state machine `saga-orders-dev`.
- Se referencia en el target de la regla EventBridge (`role_arn`). El target de la regla pasa `$.detail` como input.

### Roles de servicio de AWS
- **API Gateway (HTTP API):** no necesita rol de ejecución para access logging de HTTP API según la documentación de logging de HTTP APIs; verificar en F7 antes de configurar (si el proveedor exige el rol de cuenta, se documentará).
- **CloudWatch Logs:** no usa rol; usa resource policy para aceptar eventos de EventBridge (ver abajo).

## 4. Políticas resource-based (quién puede llamar nuestros recursos)

| Recurso | Quién | Acción permitida | Condición / alcance | Fase |
|---|---|---|---|---|
| Lambda `orders-api-dev` | API Gateway | `lambda:InvokeFunction` | `principal = apigateway.amazonaws.com`; `POST /orders` -> `<execution_arn>/dev/POST/orders`; `GET /orders/{orderId}` -> `<execution_arn>/dev/GET/orders/*` | F1 |
| Log group `/aws/events/orders-<env>` | EventBridge (target de auditoría) | `logs:CreateLogStream`, `logs:PutLogEvents` | Principal: `events.amazonaws.com` y `delivery.logs.amazonaws.com`; resource policy adjunta al ARN exacto del log group y acciones limitadas a sus streams; condición `aws:SourceArn` = ARN de la regla `orders-audit-<env>` (dev: `orders-audit-dev`) | F3 |
| Cola SQS `notifications-dev` | EventBridge | `sqs:SendMessage` | `principal = events.amazonaws.com`; `aws:SourceArn` = ARN de la regla; `aws:SourceAccount` = cuenta | F4 |
| Topic SNS `orders-alerts-dev` | CloudWatch Alarms | `sns:Publish` | `principal = cloudwatch.amazonaws.com`; condiciones por cuenta/ARN si aplican | F7 |
| Bucket S3 de estado | Solo el rol humano/CI que ejecuta Terraform | `s3:ListBucket`, `s3:GetObject`, `s3:PutObject`, `s3:DeleteObject` (lockfile) | Política del bucket con TLS obligatorio (`aws:SecureTransport = false` -> Deny); sin acceso público | F0 |
| CMK KMS (opcional) | Servicios DynamoDB, SQS, CloudWatch Logs + administradores | Acciones KMS de cifrado/descifrado (`kms:Decrypt`, `kms:GenerateDataKey*`, `kms:Encrypt`, `kms:DescribeKey` según servicio) | Key policy explícita; verificar por servicio en F10 | F10 |

## 5. Permisos por fase (resumen incremental)

| Fase | Cambio IAM |
|---|---|
| F0 | No hay roles de Lambda; bucket de estado con bucket policy TLS-only y block public access |
| F1 | Rol `orders-api-dev`: DynamoDB `PutItem`/`GetItem`/`Query` + logs propios; `aws_lambda_permission` de API Gateway |
| F2 | Sin cambios de acciones (las condiciones usan `PutItem`/`GetItem` ya otorgados) |
| F3 | Rol `outbox-publisher-dev`: Streams + `UpdateItem` + `events:PutEvents` + logs; resource policy de log group para auditoría |
| F4 | Rol `notifier-dev`: SQS + `PutItem` dedupe + logs; ESM usa el rol para polling; queue policy para EventBridge |
| F5 | Roles `saga-inventory-dev`, `saga-payment-dev`, `saga-order-finalizer-dev`; rol de Step Functions (`lambda:InvokeFunction`); rol de EventBridge (`states:StartExecution`) |
| F6 | Sin roles nuevos; auditoría de todos los roles y políticas con `aws iam simulate-principal-policy`; ajustes si se detectan permisos sobrantes |
| F7 | Permisos X-Ray en roles de Lambda y Step Functions; rol de SNS topic policy para alarmas; access logs de API Gateway (verificar si requiere rol) |
| F8–F9 | Sin permisos nuevos; revisión final |
| F10 | Políticas KMS para DynamoDB, SQS, CloudWatch Logs y key policy de la CMK |
| F11 | ACM + Route 53 (Terraform los gestiona; no cambia roles de Lambda) |

## 6. Verificación de mínimo privilegio (F6)

Comandos bash de ejemplo (se ejecutan en F6 con los ARNs reales):

```bash
aws iam simulate-principal-policy \
  --policy-source-arn "arn:aws:iam::<account-id>:role/orders-api-dev" \
  --action-names dynamodb:PutItem logs:PutLogEvents s3:GetObject \
  --resource-arns "arn:aws:dynamodb:us-east-2:<account-id>:table/orders-dev" \
                  "arn:aws:logs:us-east-2:<account-id>:log-group:/aws/lambda/orders-api-dev:*" \
                  "arn:aws:s3:::un-bucket-no-permitido"
```

Resultado esperado: `allowed` para las acciones/recursos permitidos y `implicitDeny` para los no permitidos. Revisar también `aws lambda get-policy` para resource-based policies y `aws iam get-role-policy` para políticas inline.
