# 🏗️ Arquitectura de la API de Pedidos Serverless

Documento de referencia para entender cómo está construido el proyecto, cómo fluyen las peticiones y los eventos, y cómo se organizan los entornos `dev` y `prod`.

> Diseño y decisiones: [`plan/architecture.md`](plan/architecture.md) · Estado actual: [`STATE.md`](STATE.md) · Contratos: [`spec/`](spec/) · ADRs: [`adr/`](adr/)

## 🗺️ Vista general

API de pedidos/e-commerce orientada a eventos, 100% serverless en AWS, con Lambdas en Go (`provided.al2023`, `arm64`) y Terraform organizado por módulos y entornos.

![Arquitectura serverless de pedidos](diagrams/architecture.png)

- Diagrama en tema oscuro: [`diagrams/architecture-dark.png`](diagrams/architecture-dark.png)
- Diagrama interactivo/autocontenido (HTML): [`diagrams/architecture.html`](diagrams/architecture.html)
- El diagrama muestra la **arquitectura objetivo**; las fases pendientes están marcadas en este documento y en [`STATE.md`](STATE.md).

### Componentes principales

| Componente | Responsabilidad | Fase |
|---|---|---|
| Amazon API Gateway (HTTP API) | Exponer `POST /orders` y `GET /orders/{orderId}`, validar JWT con Cognito y aplicar throttling/access logs | F1, F6, F7, F9 |
| Amazon Cognito | Emitir JWT para los clientes de la API | F6 |
| AWS Lambda `orders-api` | Validar request, calcular total, aplicar idempotencia, crear pedido `PENDING` + items + outbox y consultar pedidos | F1, F2, F3, F6 |
| Amazon DynamoDB `orders-<env>` | Tabla single-table para Orders, Items, Inventory, Reservations, Payments, Idempotency, Outbox y dedupe de notificaciones | F1–F5 |
| AWS Lambda `outbox-publisher` | Consumir DynamoDB Streams, publicar eventos de items `OUTBOX` en EventBridge y marcarlos `PUBLISHED` | F3 |
| Amazon EventBridge `orders-bus-<env>` | Enrutar `OrderCreated`, `OrderConfirmed` y `OrderCancelled` a auditoría, notificaciones y saga | F3 |
| Amazon CloudWatch | Logs de aplicación, logs de auditoría `/aws/events/orders-<env>` (7 días), métricas, alarmas y dashboard | F1, F3, F7 |
| Amazon SQS `notifications-<env>` + DLQ | Desacoplar notificaciones, reintentar y retener mensajes fallidos | F4 |
| AWS Lambda `notifier` | Consumir SQS, deduplicar por `(orderId, eventType)` y simular el email con un log estructurado | F4 |
| AWS Step Functions `saga-orders-<env>` | Orquestar la saga: reservar stock, cobrar pago simulado, confirmar, compensar y cancelar | F5 |
| AWS Lambda de saga | `saga-inventory` (reserve/release), `saga-payment` (charge/refund), `saga-order-finalizer` (confirm/cancel + outbox) | F5 |
| Amazon SNS `orders-alerts-<env>` | Recibir alarmas de CloudWatch y notificar por email | F7 |
| Terraform | Aprovisionar toda la infraestructura por módulos y entornos | F0+ |

Cada Lambda tiene su propio rol IAM de mínimo privilegio desde la fase en que se crea. Ver [`spec/iam-matrix.md`](spec/iam-matrix.md).

## 🔄 Flujos complejos

### 1. Creación de un pedido y publicación de eventos

```mermaid
sequenceDiagram
    autonumber
    actor Cliente
    participant APIGW as API Gateway (HTTP API)
    participant API as Lambda orders-api
    participant DDB as DynamoDB orders-dev
    participant STREAMS as DynamoDB Streams
    participant PUB as Lambda outbox-publisher
    participant BUS as EventBridge orders-bus-dev
    participant CW as CloudWatch Logs
    participant SQS as SQS notifications-dev
    participant SFN as Step Functions saga-orders

    Cliente->>APIGW: POST /orders + Idempotency-Key
    APIGW->>API: invoca (payload v2.0)
    API->>DDB: TransactWriteItems
    Note over API,DDB: Order PENDING + Items + Idempotency (F2) + Outbox OrderCreated (F3)
    DDB-->>API: OK
    API-->>Cliente: 201 Created

    DDB->>STREAMS: registros NEW_AND_OLD_IMAGES
    STREAMS->>PUB: ESM entrega items OUTBOX PENDING
    PUB->>BUS: PutEvents OrderCreated
    BUS->>CW: regla de auditoría
    BUS->>SQS: regla de notificaciones
    BUS->>SFN: regla OrderCreated
    PUB->>DDB: Update OUTBOX -> PUBLISHED
```

Notas:
- La transacción es atómica: no existe pedido sin evento de outbox ni evento sin pedido.
- La entrega es **at-least-once**: el publisher marca `PUBLISHED` de forma condicional y los consumidores son idempotentes.
- En F1 (estado actual) solo existen el pedido y sus items; idempotencia entra en F2, outbox/Streams/EventBridge en F3 y la saga en F5.

### 2. Consulta de un pedido

```mermaid
sequenceDiagram
    autonumber
    actor Cliente
    participant APIGW as API Gateway (HTTP API)
    participant API as Lambda orders-api
    participant DDB as DynamoDB orders-dev

    Cliente->>APIGW: GET /orders/{orderId}
    APIGW->>API: invoca (payload v2.0)
    API->>DDB: Query PK=ORDER#<orderId>
    DDB-->>API: META + ITEM#... + PAYMENT + RESERVATION#...
    API->>API: filtra por entityType
    alt pedido encontrado
        API-->>Cliente: 200 OK
    else no existe
        API-->>Cliente: 404 ORDER_NOT_FOUND
    end
```

En F6 se valida que `customerId` del pedido coincida con el claim `sub` del JWT antes de responder.

### 3. Saga de pedido (Step Functions)

Regla EventBridge: `source = com.orders.service`, `detail-type = OrderCreated` → Step Functions Standard con `$.detail` como input.

```mermaid
flowchart TD
    A[OrderCreated] --> B[ReserveStock<br/>saga-inventory]
    B -->|ok=false o error| C[CancelOrder<br/>saga-order-finalizer]
    B -->|ok=true| D[ChargePayment<br/>saga-payment]
    D -->|ok=false o error| E[ReleaseStock<br/>saga-inventory]
    E --> C
    D -->|ok=true| F[ConfirmOrder<br/>saga-order-finalizer]
    F -->|ok=true| G[SUCCEED<br/>OrderConfirmed en outbox]
    F -->|error u ok=false| H[RefundPayment<br/>saga-payment]
    H --> E
    C --> I[OrderCancelled en outbox]
```

Reglas clave:
- **Errores técnicos:** `Retry` con backoff y luego `Catch` hacia la ruta de compensación.
- **Fallos de negocio:** la Lambda devuelve `{"ok": false, "reason": "..."}` sin lanzar excepción; un estado `Choice` decide la compensación.
- **Idempotencia:** cada tarea y el finalizador son idempotentes; la confirmación/cancelación es condicional desde `PENDING`.
- **Trazabilidad:** el historial de Step Functions guarda input/output; no se pasan tokens ni PII innecesaria.

Matriz completa de fallos y permisos: [`spec/saga.md`](spec/saga.md).

### 4. Notificaciones con SQS + DLQ

```mermaid
flowchart LR
    BUS[EventBridge orders-bus-dev] -->|OrderCreated /<br/>OrderConfirmed /<br/>OrderCancelled| Q[SQS notifications-dev]
    Q -->|poll ESM| N[Lambda notifier]
    N -->|PutItem condicional| D[(DynamoDB<br/>NOTIFICATION#orderId#eventType)]
    N -->|dedupe OK| L[Log estructurado<br/>email simulado]
    N -->|fallo| Q
    Q -.->|maxReceiveCount| DLQ[SQS notifications-dlq]
```

- La cola tiene una DLQ con `maxReceiveCount`.
- El notifier usa `ReportBatchItemFailures` para reintentar solo los mensajes fallidos.
- Si el dedupe ya existe, el mensaje se elimina sin reenviar la notificación.
- El email es simulado con un log estructurado; se puede sustituir por Amazon SES manteniendo la cola y el contrato de eventos.

### 5. Autenticación y mínimo privilegio (F6)

```mermaid
sequenceDiagram
    autonumber
    actor Cliente
    participant COG as Amazon Cognito
    participant APIGW as API Gateway (JWT authorizer)
    participant API as Lambda orders-api

    Cliente->>COG: login (usuario de prueba)
    COG-->>Cliente: JWT (id/access token)
    Cliente->>APIGW: POST /orders + Authorization: Bearer <JWT>
    APIGW->>APIGW: valida firma, expiración, issuer y audience
    APIGW->>API: invoca con claims del token
    API->>API: customerId = claim sub
    API-->>Cliente: 201 Created
```

- En F1–F5 la API de `dev` es pública para poder probar y `customerId` viaja en el body; **no usar así en producción**.
- En F6 se protegen las rutas con Cognito y se elimina `customerId` del body.
- La auditoría IAM de F6 valida cada rol con `aws iam simulate-principal-policy`.

## 🌎 Entornos: `dev` y `prod`

El repositorio separa la infraestructura en **root modules independientes** con su propio state remoto en S3. El bootstrap se ejecuta una sola vez y crea el bucket de state y el presupuesto compartido.

```mermaid
flowchart LR
    subgraph Bootstrap["infra/terraform/bootstrap/state (state local)"]
        S3[(S3 tfstate<br/>versioning + SSE-S3)]
        BUD[AWS Budgets<br/>USD 10/mes + alertas]
    end

    subgraph DEV["environments/dev · key dev/terraform.tfstate"]
        D1[DynamoDB orders-dev]
        D2[Lambda orders-api-dev<br/>rol IAM + log group 7d]
        D3[HTTP API orders-api-dev<br/>stage dev]
    end

    subgraph PROD["environments/prod · key prod/terraform.tfstate"]
        P1[(Skeleton:<br/>backend + provider + variables)]
    end

    TF[Terraform CLI / Makefile] --> Bootstrap
    TF --> DEV
    TF --> PROD
    DEV --> S3
    PROD --> S3
```

### 🧪 `dev` (entorno activo)

- **Root module:** [`infra/terraform/environments/dev/`](../infra/terraform/environments/dev/)
- **Backend:** S3 `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2`, key `dev/terraform.tfstate`, `use_lockfile = true`.
- **Región:** `us-east-2`; `allowed_account_ids` obliga a usar la cuenta esperada.
- **Recursos desplegados (F1):**
  - Tabla DynamoDB `orders-dev` (`PAY_PER_REQUEST`, PK `PK`, SK `SK`; SSE administrado por AWS; Streams, TTL y PITR deshabilitados por ahora).
  - Lambda `orders-api-dev` (`provided.al2023`, `arm64`, `bootstrap`), con rol IAM propio, política inline acotada y log group con retención de 7 días.
  - HTTP API `orders-api-dev`, stage `dev`, rutas `POST /orders` y `GET /orders/{orderId}`, throttling `10 req/s` / burst `20`.
- **Autenticación:** pública en F1–F5; Cognito entra en F6.
- **Destrucción:** `make tf-dev-destroy CONFIRM=dev` (pensado para practicar y controlar costos).

### 🏭 `prod` (skeleton)

- **Root module:** [`infra/terraform/environments/prod/`](../infra/terraform/environments/prod/)
- **Backend:** S3 `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2`, key `prod/terraform.tfstate`, `use_lockfile = true`.
- **Estado actual:** solo backend, provider, variables, locals y outputs; **sin recursos de aplicación todavía**.
- **Cuándo se completa:** los recursos de aplicación se irán replicando a medida que avancen las fases; antes de exponer tráfico real debe estar F6 (Cognito) aplicado.
- **Diferencias esperadas respecto a `dev`:**
  - API siempre protegida con Cognito (no hay etapa pública).
  - Revisar `deletion_protection` y PITR en DynamoDB según costo/necesidad.
  - Alarmas, presupuesto y retención de logs revisados antes de producción.
  - Nunca ejecutar `destroy` sin autorización explícita; el Makefile exige `CONFIRM=prod`.

### 🔁 Bootstrap compartido

- **Root module:** [`infra/terraform/bootstrap/state/`](../infra/terraform/bootstrap/state/)
- Usa **state local** en `bootstrap/state/terraform.tfstate` (ignorado por Git) porque es el que crea el bucket remoto.
- Crea el bucket S3 de state con versionado, SSE-S3 (AES256), block public access, ownership controls, política TLS-only, lifecycle de multipart/versiones y `prevent_destroy`.
- Crea el presupuesto `orders-monthly-budget` (USD 10/mes, sin créditos ni reembolsos, alertas `ACTUAL` 50/100% y `FORECASTED` 100%).

### 📊 Comparativa rápida

| Aspecto | `dev` | `prod` |
|---|---|---|
| Root module | `environments/dev` | `environments/prod` |
| State key | `dev/terraform.tfstate` | `prod/terraform.tfstate` |
| Recursos de aplicación | F1 desplegado | skeleton (sin recursos) |
| Autenticación | pública en F1–F5; Cognito en F6 | Cognito obligatorio antes de exponer |
| Destroy | permitido con `CONFIRM=dev` | solo con autorización; `CONFIRM=prod` |
| Uso previsto | aprendizaje y pruebas | destino de la versión endurecida |

## 🧰 Terraform y organización del código

- Todo el código Terraform vive en `infra/terraform/` (`modules/`, `bootstrap/state/`, `environments/`).
- Convención de nombres: `<app>-<recurso>-<env>` (ej. `orders-api-dev`, `orders-bus-dev`).
- Etiquetas comunes vía `default_tags`: `App`, `Environment`, `ManagedBy`, `Project`.
- Los `terraform.tfvars` reales están ignorados por Git; se versionan los `.example`.
- Módulos actuales:
  - `modules/dynamodb`: tabla single-table, billing mode, claves, cifrado, Streams/TTL/PITR opcionales.
  - `modules/lambda`: función, rol IAM, política inline y log group como una unidad.
  - `modules/http-api`: HTTP API, stage, rutas, permisos de invocación y throttling.
- Módulos planificados: `eventbridge`, `sqs`, `step-functions`, `cognito`, `observability`, `kms` (F10 opcional), `dns` (F11 opcional).

Comandos habituales (los ejecuta el usuario, ver [`AGENTS.md`](../AGENTS.md)):

```bash
make build-lambdas
make tf-dev-tfvars
make tf-dev-init
make tf-dev-plan
make tf-dev-apply
make tf-dev-output
```

## 🧩 Diagrama de recursos Terraform y AWS

Relaciones entre los root modules de Terraform, el state remoto, los módulos y los recursos de AWS. Las líneas discontinuas representan recursos o relaciones que se agregan en fases posteriores.

```mermaid
flowchart TB
  DEVUSER["👩‍💻 Desarrollador<br/>WSL Ubuntu"]
  MAKE["Makefile<br/>tf-bootstrap / tf-dev-*"]
  TF["Terraform CLI"]

  subgraph BOOT["infra/terraform/bootstrap/state<br/>root module one-time · state local"]
    direction TB
    BSTATE["bootstrap/state/terraform.tfstate<br/>state local (ignorado por Git)"]
    BS3["aws_s3_bucket tfstate<br/>versioning · SSE-S3 · BPA · TLS-only<br/>prevent_destroy"]
    BBUD["aws_budgets_budget monthly<br/>USD 10/mes · alertas email"]
  end

  subgraph DEVROOT["infra/terraform/environments/dev<br/>root module · state remoto"]
    direction TB
    DSTATE["Backend S3<br/>key dev/terraform.tfstate<br/>use_lockfile = true"]

    subgraph MOD_DDB["module.dynamodb"]
      DDB["aws_dynamodb_table orders-dev<br/>PK/SK · PAY_PER_REQUEST · SSE AWS"]
    end

    subgraph MOD_LAMBDA["module.lambda"]
      LAMBDA["aws_lambda_function orders-api-dev<br/>provided.al2023 · arm64"]
      ROLE["aws_iam_role orders-api-dev<br/>trust: lambda.amazonaws.com"]
      POLICY["aws_iam_role_policy inline<br/>dynamodb:PutItem/GetItem/Query<br/>logs:CreateLogStream/PutLogEvents"]
      LOGS["aws_cloudwatch_log_group<br/>/aws/lambda/orders-api-dev · 7 días"]
    end

    subgraph MOD_API["module.http-api"]
      API["aws_apigatewayv2_api orders-api-dev<br/>stage dev · throttling 10/20"]
      ROUTES["Rutas<br/>POST /orders<br/>GET /orders/{orderId}"]
      PERM["aws_lambda_permission<br/>apigateway.amazonaws.com → orders-api-dev"]
    end
  end

  subgraph PRODROOT["infra/terraform/environments/prod<br/>root module · skeleton"]
    direction TB
    PRODSTATE["Backend S3<br/>key prod/terraform.tfstate<br/>sin recursos de aplicación aún"]
  end

  subgraph PLANNED["Recursos planificados · F2–F11 (línea discontinua)"]
    direction TB
    COG["Amazon Cognito User Pool + App Client<br/>JWT authorizer (F6)"]
    STREAMS["DynamoDB Streams NEW_AND_OLD_IMAGES (F3)"]
    PUB["Lambda outbox-publisher + rol (F3)"]
    BUS["EventBridge orders-bus-dev + reglas (F3)"]
    SQS["SQS notifications-dev + DLQ (F4)"]
    NOTI["Lambda notifier + rol (F4)"]
    SFN["Step Functions saga-orders + rol (F5)"]
    SAGAL["Lambdas saga-inventory / saga-payment /<br/>saga-order-finalizer + roles (F5)"]
    OBS["CloudWatch alarmas + SNS orders-alerts-dev (F7)"]
  end

  DEVUSER --> MAKE --> TF

  TF -->|"init/plan/apply bootstrap"| BSTATE
  BSTATE -.->|"gestiona"| BS3
  BSTATE -.->|"gestiona"| BBUD

  TF -->|"init/plan/apply dev"| DSTATE
  DSTATE -->|"lee/escribe state"| BS3
  DSTATE -.->|"gestiona"| DDB
  DSTATE -.->|"gestiona"| LAMBDA
  DSTATE -.->|"gestiona"| ROLE
  DSTATE -.->|"gestiona"| POLICY
  DSTATE -.->|"gestiona"| LOGS
  DSTATE -.->|"gestiona"| API
  DSTATE -.->|"gestiona"| ROUTES
  DSTATE -.->|"gestiona"| PERM

  TF -->|"init/plan prod (sin recursos aún)"| PRODSTATE
  PRODSTATE -->|"lee/escribe state"| BS3

  ROLE -->|"trust policy: permite asumir"| LAMBDA
  LAMBDA -->|"se ejecuta con el rol"| ROLE
  POLICY -->|"se adjunta al rol"| ROLE
  POLICY -->|"permite acceso a la tabla"| DDB
  POLICY -->|"permite escribir solo su log group"| LOGS
  LAMBDA -->|"escribe logs JSON"| LOGS
  LAMBDA -->|"lee y escribe pedidos"| DDB
  API --> ROUTES
  ROUTES -->|"integración AWS_PROXY"| LAMBDA
  PERM -->|"autoriza invocar la Lambda"| LAMBDA
  API -->|"usa el permiso resource-based"| PERM

  API -.->|"JWT authorizer (F6)"| COG
  DDB -.->|"Streams (F3)"| STREAMS
  STREAMS -.->|"ESM"| PUB
  PUB -.->|"PutEvents (F3)"| BUS
  BUS -.->|"regla notificar (F4)"| SQS
  SQS -.->|"ESM"| NOTI
  NOTI -.->|"dedupe en tabla"| DDB
  BUS -.->|"regla OrderCreated (F5)"| SFN
  SFN -.->|"invoca tareas"| SAGAL
  SAGAL -.->|"TransactWriteItems"| DDB
  OBS -.->|"alarmas sobre Lambdas, API y ESM"| LOGS

  classDef deployed fill:#e8f4ff,stroke:#2563eb,color:#0f172a;
  classDef planned fill:#f8fafc,stroke:#94a3b8,stroke-dasharray:5 5,color:#475569;
  class DDB,LAMBDA,ROLE,POLICY,LOGS,API,ROUTES,PERM deployed;
  class COG,STREAMS,PUB,BUS,SQS,NOTI,SFN,SAGAL,OBS planned;
```

Lectura rápida de las relaciones:
- `module.lambda` crea la función, su rol, la política inline y el log group; la función **asume el rol** y la política le permite tocar solo `orders-dev` y su propio log group.
- `module.http-api` crea la API, las rutas, la integración proxy y el `aws_lambda_permission` que autoriza a API Gateway a invocar `orders-api-dev`.
- `module.dynamodb` crea la tabla; Lambda la usa mediante las acciones permitidas por su política inline.
- El state de `dev` y `prod` se guarda en el bucket S3 creado por `bootstrap/state`; el bootstrap usa state local porque es el que crea ese bucket.
- Los recursos de F2–F11 se muestran como planificados para ver cómo encajan sin confundirlos con lo ya desplegado.

## 🔐 Seguridad, observabilidad y costos

- **IAM:** un rol por Lambda; trust policy `lambda.amazonaws.com`; permissions policy inline con acciones y ARNs específicos, incluido el log group propio. Ver [`spec/iam-matrix.md`](spec/iam-matrix.md).
- **Red:** sin VPC/NAT (evita NAT Gateway); sin WAF inicialmente; sin multi-región.
- **Cifrado:** SSE-S3 en el bucket de state y cifrado administrado por AWS por defecto en DynamoDB, SQS y CloudWatch Logs; KMS propio es opcional (F10).
- **Observabilidad (F7):** logs JSON con `requestId`/`traceId`, métricas de negocio con EMF (sin `orderId`/`customerId` como dimensiones), X-Ray, 5 alarmas a SNS email y dashboard.
- **Costos:** presupuesto mensual con alertas desde Fase 0, retención de logs de 7 días y créditos del plan FREE monitoreados en [`plan/costs-and-risks.md`](plan/costs-and-risks.md).

## 📚 Documentación relacionada

| Documento | Contenido |
|---|---|
| [`STATE.md`](STATE.md) | Estado actual, fases completadas y próxima acción |
| [`plan/architecture.md`](plan/architecture.md) | Diseño detallado, decisiones y estructura final del repo |
| [`plan/phases.md`](plan/phases.md) | Tabla de fases, orden y dependencias |
| [`plan/costs-and-risks.md`](plan/costs-and-risks.md) | Supuestos de costo, créditos, riesgos y errores comunes |
| [`spec/requirements.md`](spec/requirements.md) | Requisitos funcionales y no funcionales |
| [`spec/api/openapi.yaml`](spec/api/openapi.yaml) | Contrato HTTP (OpenAPI 3.1) |
| [`spec/events/events.md`](spec/events/events.md) | Contrato de eventos y envelope |
| [`spec/data-model.md`](spec/data-model.md) | DynamoDB single-table y access patterns |
| [`spec/saga.md`](spec/saga.md) | Saga con Step Functions y compensaciones |
| [`spec/iam-matrix.md`](spec/iam-matrix.md) | Roles, trust policies y permisos por Lambda |
| [`spec/nfr.md`](spec/nfr.md) | Seguridad, observabilidad, límites y costos |
| [`tasks/`](tasks/) | Tasks atómicas y evidencia por fase |
| [`adr/`](adr/) | Decisiones de arquitectura |
| [`runbooks/`](runbooks/) | Destroy y troubleshooting |
| [`diagrams/architecture.html`](diagrams/architecture.html) | Diagrama de arquitectura autocontenido |
