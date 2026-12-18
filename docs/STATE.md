# Estado del proyecto

> Fuente única de verdad del avance. Actualizar al inicio y al cierre de cada fase.
> Última actualización: 2026-12-18 (Fase 0 en progreso: puntos 1–5 y 8 completados; entornos dev/prod creados; Makefile seccionado; sin recursos AWS todavía).

## Resumen

- **Fase en ejecución:** Fase 0 — Base, estado remoto y presupuesto (`in_progress`, puntos 1–5 y 8 de 11 completados).
- **Fases completadas:** ninguna (0/12).
- **Próxima acción:** continuar Fase 0 desde el punto 6 (presupuesto AWS Budgets en `infra/terraform/bootstrap/state/main.tf`).
- **Infraestructura desplegada:** ninguna.
- **Limpieza pendiente:** no.
- **Repositorio Git:** inicializado en rama `main` con `.gitignore`; sin commit todavía (se crea al cerrar la fase).
- **Región:** `us-east-2` (detectada en `~/.aws/config` y usada en la consulta de identidad; confirmar en AWS Settings si aún no se hizo).
- **Plan/créditos AWS:** `FREE` / `ACTIVE`; créditos restantes ~USD 177.82; vencimiento 2027-05-27 (consultado 2026-12-18).
- **Presupuesto:** pendiente de crear en Fase 0 (límite propuesto: USD 10/mes con alertas).
- **Makefile:** seccionado con ayuda agrupada (`##@`): global (`tf-fmt`, `tf-fmt-check`, `tf-validate`), bootstrap (`tf-bootstrap-tfvars/init/plan/apply/output/destroy`), dev (`tf-dev-*`) y prod (`tf-prod-*`); destroy exige `CONFIRM=<entorno>`.
- **Terraform en este repo:** `infra/terraform/` (`bootstrap/state/` como root module one-time con state local y bucket S3 definido; `environments/dev/` y `environments/prod/` creados como esqueletos con backend S3; `modules/` se agrega en fases posteriores); provider con `allowed_account_ids` y `default_tags`.
- **Regla de ejecución:** el agente no ejecuta comandos de Terraform; entrega comandos bash al usuario y solo ejecuta si el usuario lo autoriza explícitamente (ver `AGENTS.md`).

## Avance por fase

| Fase | Nombre | Estado | Evidencia |
|---|---|---|---|
| 0 | Base, estado remoto y presupuesto | `in_progress` | Puntos 1–5 y 8 completados 2026-12-18: identidad/plan, Git + `.gitignore`, Makefile seccionado, root module `bootstrap/state` con provider/variables/tags y bucket S3 definido (versioning, SSE-S3, BPA, ownership, TLS-only, lifecycle, `prevent_destroy`, outputs), entornos `dev` y `prod` con backend S3 (`dev/terraform.tfstate`, `prod/terraform.tfstate`) y README; ADR 0006. Pendientes: 6 presupuesto, 7 apply bootstrap, 9 plan de entornos, 10 lockfiles de entornos, 11 commit/tag |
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
