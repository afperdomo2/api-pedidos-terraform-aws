# Costos, presupuesto y riesgos

## 1. Supuestos de costo

- Región: `us-east-2` (precios on-demand aproximados, USD, dic-2026). Verificar tarifas vigentes en AWS Pricing Calculator y Billing.
- Volumen de práctica: ~100 pedidos/mes y pruebas manuales; los costos reales serán fracciones de centavo a pocos dólares.
- Cuenta en plan **FREE** con créditos de aprendizaje: al 2026-12-17 hay ~USD 177.83 restantes y vencimiento 2027-05-27. Mientras el plan siga activo, el consumo descuenta créditos y no se cobra de bolsillo; al agotar créditos o vencer el plazo, la cuenta se cierra si no se actualiza a Paid.
- Precios de referencia usados para estimar:
  - Lambda: USD 0.20 por millón de requests + GB-segundo (arm64 más barato que x86_64). Free tier mensual: 1M requests y 400,000 GB-segundos.
  - API Gateway HTTP API: USD 1.00 por millón de requests (REST API es USD 3.50).
  - DynamoDB on-demand: ~USD 1.25 por millón de WCU y ~USD 0.25 por millón de RCU; almacenamiento ~USD 0.25/GB-mes. Streams: ~USD 0.02 por 100,000 read request units.
  - EventBridge (bus clásico): ~USD 1.00 por millón de eventos personalizados publicados.
  - SQS estándar: ~USD 0.40 por millón de requests.
  - Step Functions Standard: ~USD 0.025 por 1,000 transiciones; Free tier de 4,000 transiciones/mes.
  - CloudWatch: 5 GB logs, 10 métricas custom, 10 alarmas y 3 dashboards gratis/mes; X-Ray 100,000 trazas/mes gratis.
  - KMS: ~USD 1.00/mes por CMK + cargos por requests.
  - Route 53: ~USD 0.50/mes por hosted zone + registro de dominio (~USD 10–15/año, varía por TLD). ACM público: gratis.
  - AWS Budgets: presupuestos sin acciones gratis; los 2 primeros con acciones gratis (usaremos 1).

## 2. Costo por fase (resumen)

| Fase | Costo estimado | Notas |
|---|---|---|
| 0 | ~USD 0.00/mes | S3 state (< 1 MB, < USD 0.01) + Budgets gratis |
| 1 | ~USD 0.00/mes | Dentro de límites gratuitos; centavos si se supera |
| 2 | ~USD 0.00/mes | Sin recursos nuevos; más escrituras DynamoDB |
| 3 | ~USD 0.00/mes | Streams + EventBridge + logs de auditoría pequeños |
| 4 | ~USD 0.00/mes | SQS + DLQ + notifier |
| 5 | ~USD 0.00–0.05/mes | ~10 transiciones por pedido; 100 pedidos ~1,000 transiciones (free tier 4,000/mes) |
| 6 | ~USD 0.00/mes | Pocos usuarios de prueba en Cognito |
| 7 | ~USD 0.00–1.50/mes | Diseñado con <= 7 métricas EMF, 5 alarmas, 1 dashboard; logs con retención 7 días |
| 8 | ~USD 0.00/mes | Tráfico de prueba mínimo |
| 9 | ~USD 0.00/mes | Cambios de configuración; previene gasto futuro |
| 10* | ~USD 1.00–1.05/mes | 1 CMK + requests; opcional, consume créditos |
| 11* | ~USD 0.50/mes + dominio | Hosted zone + registro; ACM gratis; CloudFront opcional variable |

## 3. Presupuesto (Fase 0)

- Un presupuesto mensual de **USD 10** con notificaciones por email:
  - `ACTUAL` al 50% y 100%.
  - `FORECASTED` al 100%.
- Email de alertas configurado por variable (`budget_alert_email`), no hardcodeado en el repo.
- En el plan FREE los créditos cubren el consumo: el presupuesto excluye créditos y reembolsos (`include_credit = false`, `include_refund = false`) para medir consumo bruto antes de créditos y que las alertas sí puedan dispararse.
- Revisar Billing / Budgets después de cada fase; el presupuesto sirve como termómetro de uso anómalo.
- Verificar los correos de confirmación de Budgets y de SNS (F7).

## 4. Destrucción y limpieza

- Cada fase de práctica termina con `terraform destroy` del entorno `dev` (`infra/terraform/environments/dev`) cuando el usuario decida no mantener los recursos.
- `terraform destroy` del entorno `dev` **no** destruye el bucket de estado ni el presupuesto, que viven en el root module `infra/terraform/bootstrap/state`.
- El bucket de estado contiene los `.tfstate` de los entornos (ej. `dev/terraform.tfstate`); el state del bootstrap es local en `infra/terraform/bootstrap/state/terraform.tfstate` y no vive en el bucket. Para destruir `bootstrap/state` al final hay que vaciar el bucket o usar `force_destroy` de forma consciente, después de haber destruido todos los entornos.
- Mantener `deletion_protection = false` en DynamoDB y Cognito para `dev`; no habilitar PITR en `dev` (costo extra).
- Runbook: `docs/runbooks/destroy.md`.

## 5. Riesgos y errores comunes

| Categoría | Riesgo / error común | Prevención / diagnóstico |
|---|---|---|
| Terraform / estado | Estado local perdido o commiteado; bloqueo del bucket de estado | `.gitignore` para `*.tfstate*`; state local del bootstrap en `infra/terraform/bootstrap/state/terraform.tfstate` (ignorado, no se migra); entornos con backend S3 versionado y `use_lockfile = true`; nunca borrar el bucket de estado con entornos vivos |
| Terraform / destroy | `terraform destroy` falla por bucket no vacío o deletion protection | Destruir `environments/dev` antes que `bootstrap/state`; vaciar el bucket de estado o usar `force_destroy` conscientemente; `deletion_protection = false` en dev |
| Terraform / regiones | Recursos creados en región distinta a la del proyecto; bucket S3 con nombre ya existente | Región fija por variable (detectada: `us-east-2`); nombre de bucket con account ID o `bucket_prefix`; no usar providers alias en otras regiones |
| Terraform / providers | Versiones sin fijar que rompen en una actualización | `required_version` y `required_providers` con rango verificado en F0; commitear `.terraform.lock.hcl`; no inventar versiones: se fija al ejecutar `terraform init` |
| Go / Lambda | `Runtime.ExitError` o `exec format error` | Compilar `GOOS=linux GOARCH=arm64 CGO_ENABLED=0`, binario `bootstrap` en la raíz del zip, `runtime = "provided.al2023"`, `architectures = ["arm64"]`, `handler = "bootstrap"`; usar `source_code_hash` |
| Go / Lambda | Desplegar zip viejo por olvidar compilar | `make build` obligatorio antes de `plan/apply`; el script de build falla si no encuentra binarios |
| API Gateway | Request/response incorrecto (v1 vs v2); falta `aws_lambda_permission` | `payload_format_version = "2.0"`; un 500 “Internal server error” suele ser permiso faltante de API Gateway para invocar Lambda o respuesta mal formada; revisar logs de Lambda y `aws lambda get-policy` |
| API Gateway | Throttling inesperado en pruebas | Empezar con límites holgados (ej. rate 10 rps / burst 20) y ajustar en F9; revisar métricas 429 |
| DynamoDB | PK/SK mal modeladas y necesidad de `Scan` | Diseñar access patterns antes de codificar; documentar en `docs/spec/data-model.md`; no usar `Scan` en la API |
| DynamoDB | TTL no borra inmediatamente; idempotencia incorrecta | TTL es limpieza asíncrona (puede tardar horas); la condición de la transacción debe aceptar `attribute_not_exists(PK) OR expiresAt < :now`; validar hash del payload |
| DynamoDB / Streams | Habilitar Streams tarde y esperar eventos viejos; perder eventos si el consumer está caído | Streams solo entrega registros nuevos según `starting_position`; retención 24 h; desplegar primero el publisher y luego habilitar/crear tráfico; alarma de errores del ESM |
| EventBridge | Eventos que no matchean reglas; targets sin permiso fallan silenciosamente | Revisar `source` y `detail-type` exactos; Lambda -> `aws_lambda_permission` con `source_arn` de la regla; SQS -> queue policy con `events.amazonaws.com` y `aws:SourceArn`; Step Functions -> `role_arn` con `states:StartExecution`; DLQ de target o alarmas |
| EventBridge / SQS | Entrega at-least-once y desordenada; duplicados | Consumidores idempotentes con clave `(orderId, eventType)` en DynamoDB; no asumir orden entre eventos distintos; `ReportBatchItemFailures` para reintentar solo lo fallido |
| SQS / DLQ | Duplicados por visibility timeout menor que timeout de Lambda; mensajes atascados | `visibility_timeout_seconds` >= 6x timeout de Lambda; `maxReceiveCount` bajo (3–5); probar DLQ con mensaje inválido; alarma sobre `ApproximateNumberOfMessagesVisible` de la DLQ |
| Step Functions | `Catch` no captura fallos de negocio si la Lambda devuelve `ok=false`; reintentos duplican efectos | Errores técnicos (excepción -> `Retry`/`Catch`); resultado de negocio (`ok=false` -> `Choice`); tareas idempotentes con escrituras condicionales; en ASL `Retry` se evalúa antes que `Catch` |
| Step Functions | ASL mal escrito, payload > 256 KB, costos por transiciones inesperadas | Validar definición al aplicar; input pequeño (IDs y datos necesarios); contar transiciones (cada retry suma); usar Standard para trazabilidad |
| IAM | Confundir rol con política; `AccessDenied` en el recurso equivocado | Rol = identidad + trust policy (quién lo asume) + permissions policy (qué puede hacer); revisar logs/CloudTrail; simular con `aws iam simulate-principal-policy`; no usar `*FullAccess` |
| IAM / resource policies | Faltan permisos resource-based entre servicios | API Gateway->Lambda: `aws_lambda_permission`; EventBridge->SQS: queue policy; EventBridge->CloudWatch Logs: log resource policy; EventBridge->Step Functions: rol del target |
| IAM / logs | Lambda sin permiso para escribir logs, o log group auto-creado sin retención | Terraform crea el log group con `retention_in_days = 7` y el rol tiene `logs:CreateLogStream`/`PutLogEvents` solo sobre `${log_group_arn}:*`; evitar políticas amplias |
| Cognito | Token rechazado por issuer/audience incorrectos; flujo de auth no habilitado; cliente con secret desde curl | Copiar `issuer` exacto y `audience` del app client; habilitar `ALLOW_USER_PASSWORD_AUTH` y `ALLOW_REFRESH_TOKEN_AUTH` solo para pruebas; usar el token correcto (ID/access según doc vigente del authorizer); en producción usar authorization code + PKCE |
| Seguridad | API pública en F1–F5 | Solo en `dev`, con throttling, presupuesto y recursos destruidos al terminar; no exponer datos reales; adelantar F6 si incomoda |
| Observabilidad | Dimensiones de métricas con `orderId` o `customerId` (explosión de métricas custom y costo) | Dimensiones solo de baja cardinalidad: `Environment`, `EventType`, `Outcome`; nunca IDs únicos en dimensiones EMF |
| Observabilidad | Alarmas sin notificación porque el email de SNS no está confirmado | Confirmar suscripción SNS y Budgets; probar alarma forzando error; `treat_missing_data` adecuado |
| Costos | Logs sin retención, KMS/Route 53 olvidados, NAT/WAF por accidente | Retención 7 días en todos los log groups; no crear NAT/WAF/Aurora/OpenSearch; revisar Budgets/Billing tras cada fase; destruir recursos de práctica |
| Free plan | El plan FREE termina a los 6 meses o al agotar créditos; la cuenta se cierra si no se actualiza | Créditos vencen ~2027-05-27; mantener presupuesto y revisar consumo; destruir todo antes de esa fecha si no se pasa a Paid |
| Bash / WSL | Diferencias de sintaxis con PowerShell | Scripts y ejemplos siempre bash (WSL Ubuntu); `curl` con comillas simples y `\` para multilínea; usar `jq` para parsear JSON |
