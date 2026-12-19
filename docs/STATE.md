# Estado del proyecto

> Fuente única de verdad del avance. Actualizar al inicio y al cierre de cada fase.
> Última actualización: 2026-12-18 (Fase 0 en progreso: puntos 1–8 completados; bootstrap aplicado: bucket S3 + presupuesto AWS Budgets creados).

## Resumen

- **Fase en ejecución:** Fase 0 — Base, estado remoto y presupuesto (`in_progress`, puntos 1–8 de 11 completados).
- **Fases completadas:** ninguna (0/12).
- **Próxima acción:** punto 9 — validar con `terraform plan` que `environments/dev` y `environments/prod` no crean recursos de aplicación; luego lockfiles de entornos y commit/tag `phase-00`.
- **Infraestructura desplegada:** bucket S3 de state `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2` y presupuesto AWS Budgets `orders-monthly-budget` (creados el 2026-12-18); pendiente confirmar el correo de suscripción de AWS Budgets.
- **Limpieza pendiente:** no (recursos de Fase 0 activos y protegidos; el bucket tiene `prevent_destroy`).
- **Repositorio Git:** inicializado en rama `main` con `.gitignore`; sin commit todavía (se crea al cerrar la fase).
- **Región:** `us-east-2` (detectada en `~/.aws/config` y usada en la consulta de identidad; confirmar en AWS Settings si aún no se hizo).
- **Plan/créditos AWS:** `FREE` / `ACTIVE`; créditos restantes ~USD 177.82; vencimiento 2027-05-27 (consultado 2026-12-18).
- **Presupuesto:** creado en `infra/terraform/bootstrap/state/budget.tf`: `orders-monthly-budget` (COST, USD 10/mes, `cost_types` sin créditos ni reembolsos, notificaciones `ACTUAL` 50/100 y `FORECASTED` 100 a `budget_alert_email`). Verificado en AWS CLI/API; pendiente confirmar el correo de suscripción.
- **Makefile:** seccionado con ayuda agrupada (`##@`): global (`tf-fmt`, `tf-fmt-check`, `tf-validate`), bootstrap (`tf-bootstrap-tfvars/init/plan/apply/output/destroy`), dev (`tf-dev-*`) y prod (`tf-prod-*`); destroy exige `CONFIRM=<entorno>`.
- **Terraform en este repo:** `infra/terraform/` (`bootstrap/state/` como root module one-time con state local y bucket S3 definido; `environments/dev/` y `environments/prod/` creados como esqueletos con backend S3; `modules/` se agrega en fases posteriores); provider con `allowed_account_ids` y `default_tags`.
- **Regla de ejecución:** el agente no ejecuta comandos de Terraform; entrega comandos bash al usuario y solo ejecuta si el usuario lo autoriza explícitamente (ver `AGENTS.md`).

## Avance por fase

| Fase | Nombre | Estado | Evidencia |
|---|---|---|---|
| 0 | Base, estado remoto y presupuesto | `in_progress` | Puntos 1–8 completados 2026-12-18: identidad/plan, Git + `.gitignore`, Makefile seccionado, root module `bootstrap/state` (`s3.tf` con bucket versionado/SSE/BPA/TLS/lifecycle/prevent_destroy; `budget.tf` con AWS Budgets USD 10, alertas 50/100/100 previsto, sin créditos/reembolsos), entornos `dev`/`prod` con backend S3 y planes vacíos pendientes, bootstrap aplicado (`1 added, 0 changed, 0 destroyed`, outputs OK, presupuesto verificado en AWS). Pendientes: 9 plan de entornos, 10 lockfiles de entornos, 11 commit/tag, y confirmar email de Budgets |
| 1 | API mínima de pedidos | `todo` | — |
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

1. **Fase 0:** repo, `.gitignore`, Makefile seccionado, bootstrap `bootstrap/state` (bucket S3 definido; falta Budgets y apply), entornos `dev`/`prod` creados (falta verificar plan) y verificación del usuario.
2. **Fase 1:** tabla DynamoDB, Lambda `orders-api`, HTTP API y verificación con `curl`.
