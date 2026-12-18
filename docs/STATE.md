# Estado del proyecto

> Fuente única de verdad del avance. Actualizar al inicio y al cierre de cada fase.
> Última actualización: 2026-12-18 (Fase 0 en progreso: puntos 1–4 completados + ajustes de layout; sin recursos AWS).

## Resumen

- **Fase en ejecución:** Fase 0 — Base, estado remoto y presupuesto (`in_progress`, puntos 1–4 de 11).
- **Fases completadas:** ninguna (0/12).
- **Próxima acción:** continuar Fase 0 desde el punto 5 (bucket S3 de estado en `infra/terraform/bootstrap/state/`).
- **Infraestructura desplegada:** ninguna.
- **Limpieza pendiente:** no.
- **Repositorio Git:** inicializado en rama `main` con `.gitignore`; sin commit todavía (se crea al cerrar la fase).
- **Región:** `us-east-2` (detectada en `~/.aws/config` y usada en la consulta de identidad; confirmar en AWS Settings si aún no se hizo).
- **Plan/créditos AWS:** `FREE` / `ACTIVE`; créditos restantes ~USD 177.82; vencimiento 2027-05-27 (consultado 2026-12-18).
- **Presupuesto:** pendiente de crear en Fase 0 (límite propuesto: USD 10/mes con alertas).
- **Makefile base:** objetivos `fmt`, `fmt-check`, `tfvars`, `tfvars-bootstrap`, `init`, `init-bootstrap`, `validate`, `validate-bootstrap`, `validate-stack`, `plan`, `plan-bootstrap`, `apply`, `apply-bootstrap`, `destroy`, `destroy-bootstrap`; `ENV ?= dev`.
- **Terraform en este repo:** `infra/terraform/` (`bootstrap/state/` como root module one-time con state local, `modules/` y `environments/<env>/` con backend S3 `key = "<env>/terraform.tfstate"`); state local del bootstrap en `infra/terraform/bootstrap/state/terraform.tfstate` (ignorado por Git, no se migra a S3); provider con `allowed_account_ids` y `default_tags`.
- **Regla de ejecución:** el agente no ejecuta comandos de Terraform; entrega comandos bash al usuario y solo ejecuta si el usuario lo autoriza explícitamente (ver `AGENTS.md`).

## Avance por fase

| Fase | Nombre | Estado | Evidencia |
|---|---|---|---|
| 0 | Base, estado remoto y presupuesto | `in_progress` | Puntos 1–4 completados 2026-12-18: identidad/plan, Git + `.gitignore`, Makefile base y root module `infra/terraform/bootstrap/state` (sin `backend.tf`; state local por defecto; `allowed_account_ids`, `locals.tf`, `terraform.tfvars.example`, `terraform.tfvars` real ignorado, `README.md`) + ADR 0006. Verificación Terraform pendiente del usuario tras la alineación |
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
- Ajustes de layout aplicados el 2026-12-18 (alineado con `my_pets_monorepo`): Terraform en `infra/terraform/`; root module de bootstrap en `infra/terraform/bootstrap/state/` con state local por defecto y sin `backend.tf`; entornos futuros en `infra/terraform/environments/<env>/` con keys `<env>/terraform.tfstate`; `allowed_account_ids`, `locals.tf`, `terraform.tfvars.example` y targets `tfvars`/`tfvars-bootstrap` (ADR 0006).

## Decisiones pendientes o por confirmar

- Confirmar región `us-east-2`.
- Confirmar si se harán las fases opcionales 10 y 11.
- Confirmar si se mantiene la API pública en `dev` durante F1–F5 (Cognito entra en F6) o se adelanta F6.

## Próximos hitos

1. **Fase 0:** repo, `.gitignore`, Makefile base, bootstrap Terraform (S3 state + lockfile nativo), tags y presupuesto con alertas.
2. **Fase 1:** tabla DynamoDB, Lambda `orders-api`, HTTP API y verificación con `curl`.
