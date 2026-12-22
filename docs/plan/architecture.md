# Arquitectura

> Vista operativa, flujos complejos, entornos `dev`/`prod` y diagrama de recursos Terraform ↔ AWS: [`../ARCHITECTURE.md`](../ARCHITECTURE.md).

## 1. Propósito y alcance

API de pedidos/e-commerce orientada a eventos, serverless, desplegada con Terraform y Lambdas en Go.

**Dentro del alcance:**
- HTTP API con autenticación JWT (Cognito).
- Persistencia en DynamoDB single-table con idempotencia, outbox y Streams.
- Eventos de dominio en EventBridge.
- Notificaciones asíncronas con SQS + DLQ.
- Saga de pedido con Step Functions (reserva de stock, pago simulado, compensación).
- Observabilidad (logs estructurados, métricas, alarmas, X-Ray, dashboard).
- Módulos Terraform reutilizables, entornos por stack/estado, costos controlados.

**Fuera del alcance inicial:**
- Multi-región, multi-cuenta, VPC/NAT, WAF, RDS/Aurora, OpenSearch, DynamoDB Global Tables.
- Pasarela de pago real y envío de emails real (pagos y notificaciones simulados).
- Frontend, catálogo de productos y gestión de usuarios avanzada.
- CI/CD nuevo (el usuario ya domina CI/CD; los scripts de build/pruebas quedan listos para conectarlo).

## 2. Diagrama de arquitectura final (ASCII)

```text
+----------------------+          +---------------------------------------------+
|  Cliente (curl/app)  |--HTTPS-->| API Gateway HTTP API  (stage dev)           |
|  Bearer JWT [F6]     |          |  [F6] JWT authorizer <--- Cognito User Pool|
+----------------------+          |  [F9] throttling rate/burst                 |
                                  +----------------------+----------------------+
                                                         | AWS_PROXY (payload 2.0)
                                                         v
                                  +---------------------------------------------+
                                  | Lambda: orders-api (Go, provided.al2023)    |
                                  |  POST /orders | GET /orders/{id}            |
                                  |  [F2] Idempotency-Key + TTL                 |
                                  |  Rol IAM propio desde F1                    |
                                  +----------------------+----------------------+
                                                         | TransactWriteItems
                                                         v
+-----------------------------------------------------------------------------------------+
| DynamoDB single-table: orders-dev  (on-demand, SSE AWS-owned, sin VPC)                  |
|  PK/SK: ORDER#id/META | ORDER#id/ITEM#sku | INVENTORY#sku/META | ORDER#id/PAYMENT       |
|         ORDER#id/RESERVATION#sku | IDEMPOTENCY#... | OUTBOX#... | NOTIFICATION#...      |
|  [F2] TTL expiresAt     [F3] Streams NEW_AND_OLD_IMAGES     [F5] transacciones de saga |
+------------------------------------------+----------------------------------------------+
                                           | DynamoDB Streams (items OUTBOX PENDING)
                                           v
                                  +---------------------------------------------+
                                  | Lambda: outbox-publisher (Go)               |
                                  |  [F3] OUTBOX -> EventBridge -> PUBLISHED    |
                                  |  partial batch failures                     |
                                  +----------------------+----------------------+
                                                         | events:PutEvents
                                                         v
+-----------------------------------------------------------------------------------------+
| EventBridge Custom Event Bus - Classic: orders-bus-dev     source=com.orders.service   |
|  OrderCreated | OrderConfirmed | OrderCancelled                                        |
+-------------+-------------------------+-----------------------------+-------------------+
              | [F3] audit              | [F4] notify                 | [F5] OrderCreated
              v                         v                             v
 +-------------------------+  +--------------------------+  +----------------------------------+
 | CloudWatch Logs         |  | SQS: notifications-dev   |  | Step Functions Standard          |
 | /aws/events/orders-dev  |  |  + DLQ: notifications-dlq|  |  Saga orchestrator (ASL)         |
 | retencion 7 dias        |  +------------+-------------+  |  ReserveStock -> ChargePayment   |
 +-------------------------+               | ESM (batch)    |  -> ConfirmOrder                 |
                                           v                |  fallo -> compensacion:          |
                                 +----------------------+   |  ReleaseStock / RefundPayment    |
                                 | Lambda: notifier     |   |  -> CancelOrder                  |
                                 | dedupe + log email   |   +----------------+-----------------+
                                 +----------------------+                    | Task invokes
                                                                             v
                                                                  +--------------------------+
                                                                  | Lambdas de dominio [F5]  |
                                                                  |  saga-inventory          |
                                                                  |  saga-payment            |
                                                                  |  saga-order-finalizer    |
                                                                  +------------+-------------+
                                                                               | TransactWriteItems
                                                                               v
                                                                  (Inventory / Payment / Order / Outbox)
                                                                  OrderConfirmed / OrderCancelled
                                                                  vuelven a Streams -> EventBridge
                                                                  -> SQS -> notifier

  [F0] Terraform: bootstrap/state (bucket S3 + Budgets, state local) -> environments/dev
  [F7] Observabilidad: logs JSON + EMF metrics + X-Ray + Alarmas -> SNS email + Dashboard
  [F10]* KMS CMK opcional     [F11]* Dominio propio opcional (ACM + Route 53)
  (*) opcionales, consumen creditos.  Sin VPC, sin NAT, sin WAF, sin multi-region.
```

Cada Lambda tiene su propio rol IAM y política acotada desde la fase en que nace; en F6 se hace una auditoría formal de mínimo privilegio. La observabilidad de F7 aplica de forma transversal a todos los componentes.

## 3. Componentes y responsabilidades

| Componente | Responsabilidad |
|---|---|
| API Gateway HTTP API | Exponer `POST /orders` y `GET /orders/{id}`, validar JWT con Cognito, aplicar throttling y access logs |
| Lambda `orders-api` | Validar request, calcular total, aplicar idempotencia, crear pedido `PENDING` + items + outbox en una transacción, consultar pedidos |
| DynamoDB `orders-<env>` | Single-table para Orders, Items, Inventory, Reservations, Payments, Idempotency, Outbox y Notification dedupe; Streams para outbox |
| Lambda `outbox-publisher` | Consumir Streams, publicar eventos de items `OUTBOX` en EventBridge y marcarlos `PUBLISHED` de forma idempotente |
| EventBridge `orders-bus-<env>` | Enrutar `OrderCreated`, `OrderConfirmed`, `OrderCancelled` a auditoría, notificaciones y saga |
| CloudWatch Logs `/aws/events/orders-<env>` | Auditoría de todos los eventos de dominio (retención 7 días) |
| SQS `notifications-<env>` + DLQ | Desacoplar notificaciones, reintentar y retener mensajes fallidos |
| Lambda `notifier` | Consumir SQS, deduplicar por `(orderId, eventType)` y simular email con log estructurado |
| Step Functions Standard | Orquestar la saga: reservar stock, cobrar, confirmar, compensar y cancelar |
| Lambdas de saga | `saga-inventory` (reserve/release), `saga-payment` (charge/refund), `saga-order-finalizer` (confirm/cancel + outbox) |
| Cognito User Pool | Emitir JWT para clientes de la API |
| Módulo observabilidad | SNS de alertas, alarmas CloudWatch, dashboard, configuración X-Ray |
| Stack `bootstrap/state` | Root module one-time: bucket S3 de state con versioning/SSE-S3/BPA, política TLS-only y AWS Budgets; usa state local en `bootstrap/state/terraform.tfstate` |

## 4. Decisiones de diseño y alternativas

### 4.1 Runtime de Lambdas: Go con `provided.al2023` y `arm64`

- **Decisión:** binario `bootstrap` compilado con `GOOS=linux`, `GOARCH=arm64`, `CGO_ENABLED=0`, runtime `provided.al2023`. Ver ADR 0001/0004.
- **Por qué:** Go es el stack del usuario; el runtime gestionado `go1.x` está deprecado; `provided.al2023` es la opción recomendada vigente y soporta `arm64` (Graviton), con mejor precio por GB-segundo.
- **Alternativa descartada:** contenedores en ECR; añaden complejidad sin beneficio para este tamaño.

### 4.2 API Gateway HTTP API vs REST API

- **Decisión:** HTTP API (payload v2.0) con JWT authorizer nativo.
- **Por qué:** ~70% más barata por request que REST API, autorización JWT gestionada sin código, menor latencia y configuración más simple.
- **Contrapartidas:** sin validación de modelos ni API keys/usage plans propios; el trazado activo de X-Ray de API Gateway está soportado en REST API, no en HTTP API. Con HTTP API las trazas de X-Ray empiezan en Lambda y las integraciones instrumentadas. Se acepta por costo y simplicidad. Ver ADR 0001.

### 4.3 DynamoDB single-table on-demand

- **Decisión:** una tabla `orders-<env>` con PK/SK string, `PAY_PER_REQUEST`, Streams en F3, TTL en F2/F3; sin GSI inicialmente.
- **Por qué:** practicar modelado por access patterns, transacciones atómicas entre entidades y reducir costo/operación. Solo se necesita crear pedido y consultarlo por ID; listar por cliente queda fuera de alcance.
- **Alternativas:** tablas separadas por entidad (más simples de leer, pero no se practica single-table ni transacciones multi-entidad); GSI por cliente (se puede agregar después si se pide listado). Ver ADR 0002 y `docs/spec/data-model.md`.

### 4.4 Outbox con Streams + Lambda publicador + EventBridge Classic

- **Decisión:** guardar el evento en un item `OUTBOX#<eventId>` dentro de la misma transacción que el cambio de estado; DynamoDB Streams dispara un Lambda que publica a EventBridge y marca `PUBLISHED`.
- **Por qué:** evita perder eventos o publicar eventos de cambios no confirmados; enseña entrega at-least-once, idempotencia y fallos parciales de batch. EventBridge desacopla productor y consumidores por tipo de evento.
- **Alternativas:** EventBridge Pipes directo de Streams al bus (menos código, pero no se practica el publicador ni el marcado idempotente); SNS/SQS directo desde la API (más simple, pero acopla ruteo al productor). EventBridge Custom Event Bus nuevo (`eventsv2`, 2026) es una alternativa moderna con retención/orden/dedupe, pero el bus Classic está disponible en todas las regiones, tiene más documentación y encaja con aprender reglas/targets/DLQ. Ver ADR 0003 y 0005.

### 4.5 Notificaciones con SQS + DLQ y envío simulado

- **Decisión:** regla EventBridge para `OrderCreated`, `OrderConfirmed`, `OrderCancelled` -> SQS -> Lambda `notifier`; DLQ con `maxReceiveCount`; consumidor idempotente con dedupe en DynamoDB; el email se simula con log estructurado.
- **Por qué:** practicar desacoplamiento, reintentos, DLQ, visibility timeout y fallos parciales sin configurar SES (verificación de dominio/identidad, sandbox, entregabilidad) ni gastar.
- **Alternativa futura:** reemplazar el log por Amazon SES manteniendo la cola y el contrato de eventos.

### 4.6 Saga orquestada con Step Functions Standard

- **Decisión:** regla EventBridge `OrderCreated` -> Step Functions Standard; tareas Lambda por dominio (`saga-inventory`, `saga-payment`, `saga-order-finalizer`), con `Retry`, `Catch`, `Choice` y rutas de compensación.
- **Por qué:** historial de ejecución auditable, compensaciones explícitas y menor acoplamiento que coreografía; Standard permite ejecuciones de hasta 1 año y trazabilidad. Express es más barata a alto volumen pero sin historial por ejecución y at-least-once. Lambda Durable Functions es una alternativa code-first, pero el soporte de Go está en preview y el usuario quiere practicar Step Functions/ASL.
- **Regla de fallos:** errores técnicos -> excepción -> `Retry`/`Catch`; fallos de negocio (stock insuficiente, pago rechazado) -> resultado `{"ok": false}` -> estado `Choice` hacia compensación. Cada tarea es idempotente. Ver `docs/spec/saga.md`.

### 4.7 Autenticación: Cognito + JWT authorizer

- **Decisión:** User Pool + App Client público (sin secret) + JWT authorizer en HTTP API; `customerId` sale del claim `sub` (F6).
- **Por qué:** API Gateway valida firma, expiración, issuer y audience antes de invocar la Lambda; sin Lambda authorizer ni código de autorización. Practica identidad JWT y mínimo privilegio.
- **Transición:** F1–F5 usan API pública en `dev` y `customerId` en el body para poder probar; F6 elimina `customerId` del body y protege las rutas. No usar así en producción. Ver ADR 0004.

### 4.8 IAM de mínimo privilegio desde el día uno

- **Decisión:** un rol por Lambda/dominio; trust policy `lambda.amazonaws.com`; permissions policy inline con acciones específicas sobre ARNs específicos, incluyendo escritura de logs solo a su propio log group. F6 audita con `aws iam simulate-principal-policy`.
- **Por qué:** reducir blast radius y aprender la diferencia entre rol, trust policy y permissions policy; evitar políticas administradas amplias (`*FullAccess`) y `AWSLambdaBasicExecutionRole` si se busca mínimo privilegio estricto.
- **Alternativa:** rol compartido para todas las Lambdas (menos recursos, pero cualquier función podría tocar todos los datos). Ver `docs/spec/iam-matrix.md`.

### 4.9 Red, cifrado y otros

- **Sin VPC/NAT:** Lambdas fuera de VPC acceden a DynamoDB/EventBridge/SQS/CloudWatch por endpoints públicos de AWS; se evita NAT Gateway (~USD 32/mes). No hay RDS ni recursos privados que justifiquen VPC.
- **Cifrado:** SSE-S3 (AES256) en bucket de estado; cifrado por defecto de DynamoDB, SQS y CloudWatch Logs. KMS propio (CMK con costo fijo) queda opcional en F10.
- **Auditoría:** regla EventBridge que envía todos los eventos de dominio a un log group `/aws/events/orders-<env>` con retención 7 días. Alternativa: EventBridge Archive (replay) o Lambda auditora; se descartan inicialmente por costo/complejidad.
- **Dominio/CloudFront:** F11 opcional usa dominio regional en API Gateway + ACM en la misma región + Route 53. CloudFront no es buena opción por defecto para una API JSON dinámica: puede cachear respuestas (`PENDING` viejo), añade hop/costo y requiere certificado ACM en `us-east-1` para CloudFront, lo que choca con la región única. Solo se añadiría con un frontend estático y cache policy deshabilitada para la API.

## 5. Estructura final esperada del repositorio

```text
api-pedidos-terraform-aws/
├── AGENTS.md
├── README.md
├── Makefile
├── .gitignore
├── docs/
│   ├── STATE.md
│   ├── plan/
│   ├── spec/
│   ├── tasks/
│   ├── adr/
│   └── runbooks/
├── scripts/
│   ├── build-lambdas.sh
│   ├── seed-inventory.sh
│   ├── wait-order.sh
│   └── e2e.sh
├── services/
│   ├── go.mod
│   ├── go.sum
│   ├── cmd/
│   │   ├── orders-api/main.go
│   │   ├── outbox-publisher/main.go
│   │   ├── notifier/main.go
│   │   ├── saga-inventory/main.go
│   │   ├── saga-payment/main.go
│   │   └── saga-order-finalizer/main.go
│   └── internal/
│       ├── config/
│       ├── domain/
│       ├── validation/
│       ├── repository/
│       ├── idempotency/
│       ├── outbox/
│       ├── events/
│       ├── saga/
│       ├── payment/
│       ├── notifier/
│       ├── logging/
│       └── httpapi/
├── infra/
│   └── terraform/
│       ├── modules/
│       │   ├── dynamodb/
│       │   ├── lambda/             # función, rol IAM y log group
│       │   ├── http-api/
│       │   ├── eventbridge/
│       │   ├── sqs/
│       │   ├── step-functions/
│       │   ├── cognito/
│       │   ├── observability/
│       │   ├── kms/                  # F10 opcional
│       │   └── dns/                  # F11 opcional
│       ├── bootstrap/
│       │   └── state/                # root module one-time: bucket S3 de state (+ Budgets)
│       │       ├── versions.tf
│       │       ├── providers.tf      # region, allowed_account_ids, default_tags
│       │       ├── variables.tf
│       │       ├── locals.tf
│       │       ├── s3.tf             # bucket de state, configuraciones y bucket policy
│       │       ├── budget.tf         # AWS Budgets mensual (sin creditos/reembolsos)
│       │       ├── outputs.tf
│       │       ├── README.md
│       │       └── terraform.tfvars.example
│       └── environments/
│           ├── dev/                  # root module de la aplicacion (creado, sin recursos)
│           ├── prod/                 # root module de produccion (creado, sin recursos)
│           └── staging/              # al final (ligero, pendiente)
└── build/                            # zips de Lambda (gitignored)
```

### 5.1 Layout de Terraform y estado

- Todo el código Terraform vive bajo `infra/terraform/` (`modules/`, `bootstrap/state/`, `environments/`) para separar claramente la IaC de `services/` y `docs/`. Ver ADR 0006.
- `infra/terraform/bootstrap/state/` es el **root module de bootstrap** que se ejecuta una sola vez para crear el bucket S3 de state remoto (y el presupuesto de la Fase 0). Usa el **state local por defecto** en `bootstrap/state/terraform.tfstate`, ignorado por Git; no declara `backend.tf` ni migra su state a S3.
- Los entornos de aplicación viven en `infra/terraform/environments/<env>/` (primero `dev`) y usan backend S3 con la convención de keys `<env>/terraform.tfstate` (`dev/terraform.tfstate`, `staging/terraform.tfstate`, `prod/terraform.tfstate`) y `use_lockfile = true`; el lockfile nativo queda al lado (`*.tflock`).
- Cada root stack configura `allowed_account_ids` en el provider AWS para abortar si las credenciales no pertenecen a la cuenta esperada.
- Los valores sensibles o específicos del entorno viven en `terraform.tfvars` (ignorado); se versiona `terraform.tfvars.example` y se copia con `make tf-bootstrap-tfvars`, `make tf-dev-tfvars` o `make tf-prod-tfvars`.

## 6. Flujo de una petición y de un evento

1. `POST /orders` -> JWT authorizer (F6) -> Lambda `orders-api`.
2. Valida payload e idempotencia; en una transacción escribe Order `PENDING`, items, idempotency record (F2) y evento `OrderCreated` en outbox (F3). Devuelve 201.
3. DynamoDB Streams entrega los items de outbox al `outbox-publisher`.
4. `outbox-publisher` publica `OrderCreated` en `orders-bus-dev` y marca el outbox como `PUBLISHED`.
5. Reglas de EventBridge: auditoría -> CloudWatch Logs; notificaciones -> SQS -> notifier; saga -> Step Functions.
6. La saga ejecuta ReserveStock -> ChargePayment -> ConfirmOrder. Si todo va bien, `saga-order-finalizer` actualiza el pedido a `CONFIRMED` y escribe `OrderConfirmed` en outbox; si algo falla, ejecuta compensaciones y actualiza a `CANCELLED` con `OrderCancelled` en outbox.
7. Los eventos finales pasan por Streams -> publisher -> EventBridge -> SQS -> notifier.

## 7. Riesgos clave de arquitectura

- Entrega at-least-once en todos lados: todos los consumidores y tareas de saga deben ser idempotentes.
- Duplicados de `OrderCreated` podrían iniciar dos ejecuciones de saga; las tareas idempotentes y el finalizador condicional (`PENDING -> CONFIRMED/CANCELLED`) limitan el impacto. Se documenta y prueba en F5/F8.
- Step Functions registra input/output en el historial: no pasar tokens ni PII innecesaria; solo IDs, items y montos.
- Las dimensiones de métricas EMF nunca deben incluir `orderId`/`customerId` (cardinalidad y costo).
