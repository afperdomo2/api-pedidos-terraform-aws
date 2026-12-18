# API de Pedidos Serverless (AWS + Go + Terraform)

Proyecto de aprendizaje DevOps: API de pedidos/e-commerce orientada a eventos, 100% serverless en AWS, con Lambdas en Go (`provided.al2023`, `arm64`) y Terraform organizado por módulos y entornos.

## Estado actual

- **Fase:** documentación base creada; **Fase 0 pendiente de ejecución**.
- **Infraestructura AWS desplegada:** ninguna.
- **Siguiente paso:** ejecutar la Fase 0 (`docs/tasks/phase-00-bootstrap.md`).

Ver [`docs/STATE.md`](docs/STATE.md) para el estado detallado y actualizado.

## Arquitectura objetivo (resumen)

```text
Cliente -> API Gateway HTTP API (JWT Cognito) -> Lambda orders-api -> DynamoDB single-table
                                                                          |
                                                                   DynamoDB Streams
                                                                          v
                                                       Lambda outbox-publisher -> EventBridge
                                                                          |
                         +------------------------------------------------+----------------+
                         v                                                v                v
              CloudWatch Logs (auditoria)                     SQS + DLQ -> Lambda     Step Functions (saga)
                                                                 notifier                reserve -> charge -> confirm
                                                                                         fallo -> compensate -> cancel
```

Diagrama completo y decisiones de diseño: [`docs/plan/architecture.md`](docs/plan/architecture.md).

## Documentación (fuente de verdad en el repo)

| Documento | Contenido |
|---|---|
| [`AGENTS.md`](AGENTS.md) | Reglas de trabajo para agentes y colaboradores |
| [`docs/STATE.md`](docs/STATE.md) | Estado actual, fases completadas y próxima acción |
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

## Flujo de negocio

1. Cliente autenticado crea un pedido (`POST /orders`) con `Idempotency-Key`.
2. El pedido se guarda como `PENDING` junto con sus items, el registro de idempotencia y el evento `OrderCreated` en outbox (transacción atómica).
3. DynamoDB Streams -> Lambda `outbox-publisher` -> EventBridge `orders-bus-dev`.
4. `OrderCreated` dispara la saga (Step Functions): reserva stock, cobra pago simulado y confirma; si algo falla, compensa (libera stock, reembolsa) y cancela.
5. `OrderConfirmed` / `OrderCancelled` se publican vía outbox y alimentan notificaciones (SQS + DLQ -> Lambda notifier).

## Convenciones

- Documentación en español; código, identificadores y respuestas de API en inglés.
- Comandos para bash (WSL Ubuntu); `curl` en sintaxis bash.
- Diagramas en ASCII.
- Cada Lambda con su propio rol IAM de mínimo privilegio.
- Sin VPC/NAT, sin WAF inicialmente, sin multi-región.
