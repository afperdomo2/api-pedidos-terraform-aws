# 🛒 API de Pedidos Serverless (AWS + Go + Terraform)

Proyecto de aprendizaje DevOps: API de pedidos/e-commerce orientada a eventos, 100% serverless en AWS, con Lambdas en Go (`provided.al2023`, `arm64`) y Terraform organizado por módulos y entornos.

## 🚦 Estado actual

- **Fase:** Fase 1 — API mínima de pedidos **completada** (`phase-01`). Próxima: **Fase 2 — Idempotencia y validación** (pendiente de confirmación).
- **Fases completadas:** 2/12 (Fase 0 — Base, estado remoto y presupuesto; Fase 1 — API mínima de pedidos).
- **Infraestructura AWS desplegada:** bootstrap (`orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2`, presupuesto `orders-monthly-budget`) y recursos de `dev` (tabla `orders-dev`, Lambda `orders-api-dev` con rol IAM/log group y HTTP API `orders-api-dev`, stage `dev`).
- **Siguiente paso:** esperar confirmación antes de iniciar la Fase 2 (`docs/tasks/phase-02-idempotency.md`).

Ver [`docs/STATE.md`](docs/STATE.md) para el estado detallado y actualizado.

## 🧱 Stack tecnológico

| Capa | Tecnología |
|---|---|
| Lenguaje | Go (`provided.al2023`, `arm64`, binario `bootstrap`) |
| Cómputo | AWS Lambda |
| API | Amazon API Gateway HTTP API (payload 2.0) |
| Datos | Amazon DynamoDB single-table (`PAY_PER_REQUEST`) |
| Eventos | DynamoDB Streams, Amazon EventBridge, Amazon SQS + DLQ |
| Orquestación | AWS Step Functions Standard (saga) |
| Autenticación | Amazon Cognito + JWT authorizer (F6) |
| Observabilidad | Amazon CloudWatch Logs/Metrics/Alarms, X-Ray, SNS (F7) |
| Infraestructura | Terraform + Makefile + backend S3 con `use_lockfile` |
| Región | `us-east-2` |

## 🏗️ Arquitectura

![Arquitectura serverless de pedidos](docs/diagrams/architecture.png)

Diagrama de **arquitectura objetivo** (HTTP API, DynamoDB single-table, outbox con Streams + EventBridge, notificaciones SQS/DLQ y saga con Step Functions).

- Diagrama oscuro: [`docs/diagrams/architecture-dark.png`](docs/diagrams/architecture-dark.png)
- Diagrama HTML autocontenido: [`docs/diagrams/architecture.html`](docs/diagrams/architecture.html)
- **Arquitectura detallada, flujos complejos, entornos `dev`/`prod` y diagrama de recursos Terraform ↔ AWS:** [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md)
- Diseño y decisiones: [`docs/plan/architecture.md`](docs/plan/architecture.md)

## ⚙️ Flujo de negocio

1. El cliente autenticado crea un pedido (`POST /orders`) con `Idempotency-Key`.
2. El pedido se guarda como `PENDING` junto con sus items, el registro de idempotencia y el evento `OrderCreated` en outbox (transacción atómica).
3. DynamoDB Streams → Lambda `outbox-publisher` → EventBridge `orders-bus-dev`.
4. `OrderCreated` dispara la saga (Step Functions): reserva stock, cobra pago simulado y confirma; si algo falla, compensa (libera stock, reembolsa) y cancela.
5. `OrderConfirmed` / `OrderCancelled` se publican vía outbox y alimentan notificaciones (SQS + DLQ → Lambda `notifier`).

## 🚀 Puesta en marcha

Requisitos: WSL Ubuntu, Go, Terraform, AWS CLI configurado y `jq`. Los comandos de Terraform los ejecuta el usuario (ver [`AGENTS.md`](AGENTS.md)).

```bash
# 1. Compilar Lambdas (linux/arm64) -> build/*.zip
make build-lambdas

# 2. Bootstrap (una sola vez): bucket S3 de state + presupuesto
make tf-bootstrap-tfvars
make tf-bootstrap

# 3. Entorno dev
make tf-dev-tfvars
make tf-dev-init
make tf-dev-plan
make tf-dev-apply
make tf-dev-output
```

> `terraform.tfvars` reales, `*.tfstate*`, `build/` y artefactos están ignorados por Git. No commitear secretos.

## 🧰 Comandos útiles (Makefile)

| Comando | Descripción |
|---|---|
| `make` / `make help` | Muestra la ayuda agrupada por secciones |
| `make build-lambdas` | Compila las Lambdas (`linux/arm64`) y genera los zips en `build/` |
| `make tf-fmt` / `make tf-fmt-check` | Formatea o verifica el formato de Terraform |
| `make tf-validate` | Valida bootstrap, dev y prod sin configurar backend remoto |
| `make tf-bootstrap` | Inicializa, planifica y aplica el bootstrap |
| `make tf-dev-init` / `tf-dev-plan` / `tf-dev-apply` | Ciclo de Terraform de `dev` |
| `make tf-dev-output` | Muestra los outputs de `dev` |
| `make tf-dev-destroy CONFIRM=dev` | Destruye `dev` (exige confirmación) |
| `make tf-prod-*` | Equivalentes para `prod` (hoy skeleton sin recursos) |

## 📁 Estructura del repositorio

```text
api-pedidos-terraform-aws/
├── AGENTS.md
├── README.md
├── Makefile
├── docs/
│   ├── STATE.md
│   ├── ARCHITECTURE.md
│   ├── diagrams/          # diagrama stack-diagram (HTML + PNG)
│   ├── plan/
│   ├── spec/
│   ├── tasks/
│   ├── adr/
│   └── runbooks/
├── scripts/
│   └── build-lambdas.sh
├── services/              # código Go de las Lambdas
└── infra/terraform/
    ├── modules/           # dynamodb, lambda, http-api
    ├── bootstrap/state/   # bucket S3 de state + presupuesto
    └── environments/
        ├── dev/           # recursos desplegados (F1)
        └── prod/          # skeleton
```

## 📚 Documentación (fuente de verdad en el repo)

| Documento | Contenido |
|---|---|
| [`AGENTS.md`](AGENTS.md) | Reglas de trabajo para agentes y colaboradores |
| [`docs/STATE.md`](docs/STATE.md) | Estado actual, fases completadas y próxima acción |
| [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) | Arquitectura, flujos complejos, entornos dev/prod y recursos Terraform ↔ AWS |
| [`docs/plan/architecture.md`](docs/plan/architecture.md) | Arquitectura, decisiones y estructura final del repo |
| [`docs/plan/phases.md`](docs/plan/phases.md) | Tabla de fases, orden y dependencias |
| [`docs/plan/costs-and-risks.md`](docs/plan/costs-and-risks.md) | Supuestos de costo, créditos, riesgos y errores comunes |
| [`docs/spec/requirements.md`](docs/spec/requirements.md) | Requisitos funcionales y no funcionales |
| [`docs/spec/api/openapi.yaml`](docs/spec/api/openapi.yaml) | Contrato HTTP (OpenAPI 3.1) |
| [`docs/spec/events/`](docs/spec/events/) | Contrato de eventos (JSON Schema y documentación) |
| [`docs/spec/data-model.md`](docs/spec/data-model.md) | DynamoDB single-table y access patterns |
| [`docs/spec/saga.md`](docs/spec/saga.md) | Saga con Step Functions y compensaciones |
| [`docs/spec/iam-matrix.md`](docs/spec/iam-matrix.md) | Roles, trust policies y permisos por Lambda |
| [`docs/spec/nfr.md`](docs/spec/nfr.md) | Seguridad, observabilidad, límites y costos |
| [`docs/tasks/`](docs/tasks/) | Tasks atómicas y evidencia por fase |
| [`docs/adr/`](docs/adr/) | Decisiones de arquitectura |
| [`docs/runbooks/`](docs/runbooks/) | Destroy y troubleshooting |

## 🧭 Convenciones

- Documentación en español; código, identificadores y respuestas de API en inglés.
- Comandos para bash (WSL Ubuntu); `curl` en sintaxis bash.
- Diagramas de arquitectura con `stack-diagram` y flujos en Mermaid dentro de `docs/ARCHITECTURE.md`.
- Cada Lambda con su propio rol IAM de mínimo privilegio.
- Sin VPC/NAT, sin WAF inicialmente, sin multi-región.
- Presupuesto con alertas desde Fase 0 y retención de logs de 7 días.
