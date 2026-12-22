# Estado del proyecto

> Fuente única de verdad del avance. Actualizar al inicio y al cierre de cada fase.
> Última actualización: 2026-12-21 (Fase 1 en ejecución: puntos 1–10/12 completados — contrato, estructura Go, POST/GET, logs JSON, build de Lambdas, módulos, tabla, Lambda con rol IAM y HTTP API declarados para dev).

## Resumen

- **Fase en ejecución:** Fase 1 — API mínima de pedidos (`in_progress`, puntos 1–10 de 12 completados).
- **Fases completadas:** 1/12 (Fase 0 — Base, estado remoto y presupuesto).
- **Próxima acción:** continuar Fase 1 desde el punto 11: ejecutar formato, validación y plan de Terraform; aplicar solo con autorización del usuario.
- **Infraestructura desplegada:** bucket S3 de state `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2` y presupuesto AWS Budgets `orders-monthly-budget` (creados el 2026-12-18); email de confirmación de Budgets confirmado por el usuario.
- **Limpieza pendiente:** no (recursos de Fase 0 activos y protegidos; el bucket tiene `prevent_destroy`).
- **Repositorio Git:** rama `main` con commits locales y tag anotado `phase-00` creado el 2026-12-19.
- **Región:** `us-east-2` (detectada en `~/.aws/config` y usada en la consulta de identidad; confirmar en AWS Settings si aún no se hizo).
- **Plan/créditos AWS:** `FREE` / `ACTIVE`; créditos restantes ~USD 177.82; vencimiento 2027-05-27 (consultado 2026-12-18).
- **Presupuesto:** creado en `infra/terraform/bootstrap/state/budget.tf`: `orders-monthly-budget` (COST, USD 10/mes, `cost_types` sin créditos ni reembolsos, notificaciones `ACTUAL` 50/100 y `FORECASTED` 100 a `budget_alert_email`). Verificado en AWS CLI/API y email de confirmación confirmado por el usuario.
- **Makefile:** seccionado con ayuda agrupada (`##@`): build (`build-lambdas`, `clean-build`), Terraform (`tf-fmt`, `tf-fmt-check`, `tf-validate`, `tf-bootstrap`, `tf-bootstrap-tfvars`), dev (`tf-dev-*`) y prod (`tf-prod-*`); `tf-bootstrap` ejecuta init/plan/apply en secuencia y el destroy exige `CONFIRM=<entorno>` para los entornos.
- **Terraform en este repo:** `infra/terraform/` (`bootstrap/state/` como root module one-time con state local y bucket S3 definido; `environments/dev/` con la tabla DynamoDB, Lambda y HTTP API declarados pero aún no aplicados y `environments/prod/` como skeleton; `modules/` contiene módulos reutilizables); provider con `allowed_account_ids` y `default_tags`.
- **Regla de ejecución:** el agente no ejecuta comandos de Terraform; entrega comandos bash al usuario y solo ejecuta si el usuario lo autoriza explícitamente (ver `AGENTS.md`).

## Avance por fase

| Fase | Nombre | Estado | Evidencia |
|---|---|---|---|
| 0 | Base, estado remoto y presupuesto | `done` | **Fase 0 completada 2026-12-19** (tag `phase-00`): bootstrap aplicado (bucket `s3.tf` + presupuesto `budget.tf`), entornos `dev`/`prod` con backend S3, planes sin recursos (solo outputs), lockfiles versionados, email de Budgets confirmado, checklist 11/11 |
| 1 | API mínima de pedidos | `in_progress` | Puntos 1–10/12 completados 2026-12-21: contrato F1 vs F6+; módulo Go y estructura; `POST /orders` (validación/totales/UUID/UTC/`TransactWriteItems`); `GET /orders/{id}` (`Query` por PK, `ConsistentRead`, `404 ORDER_NOT_FOUND`); logs JSON con `slog` (`timestamp`, `level`, `message`, `service`, `environment`, route/status/outcome/duration/requestId/orderId; sin PII) y `ENVIRONMENT`/`TABLE_NAME` en config; `scripts/build-lambdas.sh` (linux/arm64, `lambda.norpc`, `bootstrap` en raíz del zip, `make build-lambdas`); módulos Terraform reutilizables `dynamodb`, `lambda` (función, rol IAM y log group), `http-api`; tabla `orders-dev`; Lambda `orders-api-dev` ARM64 con permisos mínimos; HTTP API público con `AWS_PROXY` payload 2.0, rutas de pedidos, stage `dev`, throttling 10/20 y permiso por ruta, todo declarado sin aplicar. Pendiente: fmt/validate/plan/apply y verificación con curl. |
| 2 | Idempotencia y validación | `todo` | — |
| 3 | Eventos: Streams + outbox + EventBridge | `todo` | — |
| 4 | Notificaciones con SQS + DLQ | `todo` | — |
| 5 | Saga con Step Functions | `todo` | — |
| 6 | Autenticación con Cognito + auditoría IAM | `todo` | — |
| 7 | Observabilidad | `todo` | — |
| 8 | Pruebas unitarias y E2E | `todo` | — |
| 9 | Endurecimiento y control de costos | `todo` | — |
| 10 | *(Opcional)* KMS con clave propia | `todo` | — |
| 11 | *(Opcional)* Dominio propio y HTTPS | `todo` | — |

Estados posibles: `todo`, `in_progress`, `blocked`, `done`, `skipped`.

## Hecho fuera de fase

- Estructura SDD creada en `docs/` (`plan/`, `spec/`, `tasks/`, `adr/`, `runbooks/`) y guías `AGENTS.md` / `README.md`.
- Ajustes de layout aplicados el 2026-12-18 (alineado con `my_pets_monorepo`): Terraform en `infra/terraform/`; root module de bootstrap en `infra/terraform/bootstrap/state/` con state local por defecto y sin `backend.tf`; entornos `dev` y `prod` en `infra/terraform/environments/<env>/` con keys `<env>/terraform.tfstate`; `allowed_account_ids`, `locals.tf`, `terraform.tfvars.example` y Makefile seccionado (ADR 0006).

## Decisiones pendientes o por confirmar

- Confirmar región `us-east-2`.
- Confirmar si se harán las fases opcionales 10 y 11.
- Confirmar si se mantiene la API pública en `dev` durante F1–F5 (Cognito entra en F6) o se adelanta F6.

## Próximos hitos

1. **Fase 0:** completada y etiquetada como `phase-00`.
2. **Fase 1:** en progreso — puntos 1–10 completados; siguiente punto 11 (formato, validación y plan/aplicación con autorización).
