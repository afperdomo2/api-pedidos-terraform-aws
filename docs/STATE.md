# Estado del proyecto

> Fuente única de verdad del avance. Actualizar al inicio y al cierre de cada fase.
> Última actualización: 2026-12-29 (Fase 3 en curso: `outbox-publisher` y regla de auditoría `orders-audit-dev` configurados; pendiente validación/despliegue y E2E).

## Resumen

- **Fase en ejecución:** Fase 3 — Eventos: Streams + outbox + EventBridge (`in_progress`).
- **Fases completadas:** 3/12 (Fase 0 — Base, estado remoto y presupuesto; Fase 1 — API mínima de pedidos; Fase 2 — Idempotencia y validación).
- **Próxima acción:** validar/aplicar Terraform con los cambios de `outbox-publisher` y la regla de auditoría, ejecutar la prueba E2E del punto 7 (pedido → `OUTBOX` `PUBLISHED` → evento en `/aws/events/orders-dev`; simular fallo/reintento) y cerrar la fase (punto 8).
- **Infraestructura:** bootstrap (state remoto y presupuesto) permanece activo. El usuario destruyó los recursos de aplicación de `dev` con `make tf-dev-destroy`; se pueden recrear con `make tf-dev-init-reconfigure`, `make build-lambdas`, `make tf-dev-plan` y `make tf-dev-apply`.
- **Limpieza pendiente:** no (recursos de Fase 0 activos y protegidos; el bucket tiene `prevent_destroy`).
- **Repositorio Git:** rama `main` con tags anotados `phase-00`, `phase-01` y `phase-02`.
- **Región:** `us-east-2` (detectada en `~/.aws/config` y usada en la consulta de identidad; confirmar en AWS Settings si aún no se hizo).
- **Plan/créditos AWS:** `FREE` / `ACTIVE`; créditos restantes ~USD 177.82; vencimiento 2027-05-27 (consultado 2026-12-18).
- **Presupuesto:** creado en `infra/terraform/bootstrap/state/budget.tf`: `orders-monthly-budget` (COST, USD 10/mes, `cost_types` sin créditos ni reembolsos, notificaciones `ACTUAL` 50/100 y `FORECASTED` 100 a `budget_alert_email`). Verificado en AWS CLI/API y email de confirmación confirmado por el usuario.
- **Makefile:** seccionado con ayuda agrupada (`##@`): build (`build-lambdas`, `clean-build`), Terraform (`tf-fmt`, `tf-fmt-check`, `tf-validate`, `tf-bootstrap`, `tf-bootstrap-tfvars`), dev (`tf-dev-*`) y prod (`tf-prod-*`); `tf-bootstrap` ejecuta init/plan/apply en secuencia y el destroy exige `CONFIRM=<entorno>` para los entornos.
- **Terraform en este repo:** `infra/terraform/` (`bootstrap/state/` como root module one-time con state local y bucket S3 definido; `environments/dev/` declara tabla DynamoDB con Streams, Lambdas `orders-api` y `outbox-publisher` con su rol y ESM, bus y regla de auditoría de EventBridge, log group de auditoría y HTTP API, actualmente destruidos; `environments/prod/` sigue como skeleton; `modules/` contiene módulos reutilizables); provider con `allowed_account_ids` y `default_tags`.
- **Regla de ejecución:** el agente no ejecuta comandos de Terraform; entrega comandos bash al usuario y solo ejecuta si el usuario lo autoriza explícitamente (ver `AGENTS.md`).

## Avance por fase

| Fase | Nombre | Estado | Evidencia |
|---|---|---|---|
| 0 | Base, estado remoto y presupuesto | `done` | **Fase 0 completada 2026-12-19** (tag `phase-00`): bootstrap aplicado (bucket `s3.tf` + presupuesto `budget.tf`), entornos `dev`/`prod` con backend S3, planes sin recursos (solo outputs), lockfiles versionados, email de Budgets confirmado, checklist 11/11 |
| 1 | API mínima de pedidos | `done` | Fase desplegada y verificada en `dev`; POST `201` con total 3198, GET `200`, ID inexistente `404 ORDER_NOT_FOUND`; handler corregido para usar `RouteKey`, `go test ./...` OK, logs JSON revisados sin body/customerId. Tag anotado `phase-01`. |
| 2 | Idempotencia y validación | `done` | Implementación y pruebas unitarias; build `linux/arm64` exitoso; flujo Postman Crear/Replay/Conflicto confirmado por el usuario con HTTP 201/201/409; tag `phase-02`. Infraestructura `dev` destruida por el usuario al cierre. |
| 3 | Eventos: Streams + outbox + EventBridge | `in_progress` | Especificación de eventos validada; transacción de `orders-api` escribe `OrderCreated` en outbox; Terraform configura Streams `NEW_AND_OLD_IMAGES`, log group de auditoría (7 días) con resource policy acotada, bus `orders-bus-<env>` y módulo `eventbridge`; Lambda `outbox-publisher-dev` con rol de mínimo privilegio (Streams, `UpdateItem`, `PutEvents`, logs), ESM con `TRIM_HORIZON` y `ReportBatchItemFailures`, y pruebas unitarias OK; regla `orders-audit-dev` con target a CloudWatch Logs y `aws:SourceArn` en la resource policy. Pendiente: validación/plan/apply de Terraform y prueba E2E en `dev`. |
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
2. **Fase 1:** completada y etiquetada `phase-01`.
3. **Fase 2:** completada y etiquetada `phase-02`.
4. **Fase 3:** en curso; implementados los puntos 1–6 de la task (`outbox-publisher` con rol y ESM, regla de auditoría `orders-audit-dev` + `aws:SourceArn`). Pendiente: validar/aplicar Terraform (usuario), prueba E2E (punto 7) y cierre (punto 8).
