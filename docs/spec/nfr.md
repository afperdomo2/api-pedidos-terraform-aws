# Requisitos no funcionales (NFR)

## 1. Costo

- Mantenerse dentro de créditos del plan FREE / free tier de práctica.
- Prohibido en el núcleo: NAT Gateway, WAF, Aurora/RDS, OpenSearch, DynamoDB Global Tables, KMS obligatorio, provisioned concurrency.
- DynamoDB on-demand.
- Todos los log groups con `retention_in_days = 7` (creados por Terraform, no auto-creados sin retención).
- Presupuesto AWS Budgets desde F0 (límite USD 10/mes; alertas 50% real, 100% real, 100% pronosticado; excluye créditos y reembolsos para medir consumo bruto antes de créditos).
- Límites de protección: throttling en API Gateway (F9; base en F1), reserved concurrency por Lambda en F9.
- Fases opcionales con costo fijo (KMS ~USD 1/CMK/mes; Route 53 ~USD 0.50/zona/mes + dominio) requieren decisión explícita.
- Costos detallados: `docs/plan/costs-and-risks.md`.

## 2. Seguridad

- Autenticación con Cognito User Pool + JWT authorizer en HTTP API (F6).
- `customerId` derivado del claim `sub`, nunca confiado desde el body en el estado final.
- Ownership: `GET /orders/{orderId}` devuelve 404 si el pedido no pertenece al cliente autenticado.
- IAM de mínimo privilegio por Lambda desde F1; sin `*FullAccess`; logs acotados al log group propio; sin `iam:PassRole` en roles de ejecución.
- Políticas resource-based acotadas (`source_arn`, `aws:SourceArn`, `aws:SourceAccount`).
- Cifrado en reposo: SSE-S3 en estado, cifrado por defecto AWS en DynamoDB/SQS/Logs; KMS CMK opcional F10.
- TLS en tránsito; negar requests no TLS al bucket de estado (`aws:SecureTransport = false`).
- Sin secretos, tokens ni `terraform.tfvars` reales en Git; no loggear tokens ni PII sensible; no poner tokens/PII en el input de Step Functions.
- API pública solo en `dev` durante F1–F5 con throttling, presupuesto y destrucción al practicar.

## 3. Confiabilidad y consistencia

- Creación de pedido atómica (pedido + items + idempotencia + outbox) con `TransactWriteItems`.
- Idempotencia de API: clave + hash + TTL 24 h con condición explícita de expiración.
- Outbox transaccional + Streams + EventBridge: entrega at-least-once; publisher marca `PUBLISHED` condicionalmente.
- Consumidores idempotentes: notifier deduplica por `(orderId, eventType)`; tareas de saga idempotentes; finalizador transiciona solo desde `PENDING`.
- SQS con DLQ y `ReportBatchItemFailures`; `visibility_timeout` >= 6x timeout de Lambda.
- Saga con `Retry`/`Catch` para errores técnicos y `Choice` para fallos de negocio; compensaciones idempotentes.
- Sin multi-región; recuperación ante desastres fuera de alcance.

## 4. Observabilidad

- Logs JSON estructurados con `log/slog`: `timestamp`, `level`, `message`, `service`, `environment`, `requestId`, `traceId` (si disponible), `orderId` (cuando aplique), `eventType`, `outcome`, `durationMs`; errores con `error` y `errorType`.
- Sin PII sensible ni tokens en logs.
- Métricas de negocio con CloudWatch EMF (namespace `OrdersApp/<env>`):
  - `OrdersCreated`, `OrdersConfirmed`, `OrdersCancelled`, `PaymentFailures`, `NotificationsSent`, `NotificationsFailed` (6 métricas custom <= 10 gratis).
  - Dimensiones de baja cardinalidad: `Environment`, `EventType`, `Outcome`; nunca `orderId`/`customerId`.
- Alarmas (5 <= 10 gratis), notificando a SNS topic con suscripción email confirmada:
  1. API Gateway 5xx (suma >= 1 en 5 min) [verificar nombre exacto de métrica HTTP API en F7].
  2. Errores de Lambda `orders-api` >= 1.
  3. Errores de Lambda `notifier` >= 1.
  4. DLQ `ApproximateNumberOfMessagesVisible` >= 1.
  5. Step Functions `ExecutionsFailed` >= 1.
- Dashboard CloudWatch (1 de 3 gratis): API, Lambdas, SQS/DLQ, Step Functions y métricas de negocio.
- X-Ray activo en Lambdas y Step Functions; instrumentar llamadas AWS clave en Go (SDK X-Ray o ADOT/OTel; verificar enfoque vigente en F7). HTTP API no soporta trazado activo de API Gateway según documentación actual: las trazas empiezan en Lambda.
- Access logs de HTTP API en log group con retención 7 días (sin tokens; formato verificado en F7).
- Diagnóstico: `docs/runbooks/troubleshooting.md`.

## 5. Mantenibilidad

- Módulos Terraform reutilizables: `dynamodb`, `lambda-role`, `lambda-function`, `http-api`, `eventbridge`, `sqs`, `step-functions`, `cognito`, `observability`, `kms` (opcional), `dns` (opcional).
- Stacks con estado separado: `bootstrap/state` (state local) y `environments/dev` (state remoto S3; luego `staging`/`prod` ligeros).
- Convención de nombres `<app>-<recurso>-<env>`; `default_tags` comunes (`App`, `Environment`, `ManagedBy`, `Project`, `Phase` si aplica).
- Código Go idiomático: `gofmt`, `go vet`, `go test -race ./...`, interfaces pequeñas, inyección de reloj/IDs/cliente DynamoDB para tests.
- Terraform: `terraform fmt -check -recursive`, `terraform validate`, `terraform plan` revisado.
- Documentación SDD actualizada: spec-first, tasks con evidencia, STATE.md, ADRs.
- Diagramas ASCII; explicaciones en español; código/identificadores en inglés.

## 6. Límites y supuestos operativos

- Región única: `us-east-2` por defecto (parametrizable; confirmar en AWS Settings).
- Cuenta única, entorno `dev` inicial; `staging`/`prod` solo al final de forma ligera reutilizando módulos.
- Límites de dominio: 1..20 items por pedido, quantity 1..100, sin SKUs duplicados, moneda USD, montos en centavos.
- Límites de AWS a tener en cuenta: transacción DynamoDB <= 100 items y 4 MB; evento EventBridge <= 256 KB; mensaje SQS <= 256 KB; input/output Step Functions <= 256 KB; retención Streams 24 h; TTL eventual.
- Herramientas: bash WSL Ubuntu; sin PowerShell; `curl` bash; `jq` para parsing.
