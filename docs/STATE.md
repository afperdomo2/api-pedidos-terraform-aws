# Estado del proyecto

> Fuente única de verdad del avance. Actualizar al inicio y al cierre de cada fase.
> Última actualización: 2026-12-18 (Fase 0 en progreso: puntos 1–3 completados; sin recursos AWS).

## Resumen

- **Fase en ejecución:** Fase 0 — Base, estado remoto y presupuesto (`in_progress`, puntos 1–3 de 11).
- **Fases completadas:** ninguna (0/12).
- **Próxima acción:** continuar Fase 0 desde el punto 4 (crear `infra/bootstrap/`).
- **Infraestructura desplegada:** ninguna.
- **Limpieza pendiente:** no.
- **Repositorio Git:** inicializado en rama `main` con `.gitignore`; sin commit todavía (se crea al cerrar la fase).
- **Región:** `us-east-2` (detectada en `~/.aws/config` y usada en la consulta de identidad; confirmar en AWS Settings si aún no se hizo).
- **Plan/créditos AWS:** `FREE` / `ACTIVE`; créditos restantes ~USD 177.82; vencimiento 2027-05-27 (consultado 2026-12-18).
- **Presupuesto:** pendiente de crear en Fase 0 (límite propuesto: USD 10/mes con alertas).
- **Makefile base:** creado con objetivos `fmt`, `fmt-check`, `init`, `init-bootstrap`, `validate`, `plan`, `apply`, `destroy` y equivalentes de bootstrap.

## Avance por fase

| Fase | Nombre | Estado | Evidencia |
|---|---|---|---|
| 0 | Base, estado remoto y presupuesto | `in_progress` | Puntos 1–3 completados 2026-12-18: identidad/plan verificados, Git + `.gitignore`, Makefile base |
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

## Decisiones pendientes o por confirmar

- Confirmar región `us-east-2`.
- Confirmar si se harán las fases opcionales 10 y 11.
- Confirmar si se mantiene la API pública en `dev` durante F1–F5 (Cognito entra en F6) o se adelanta F6.

## Próximos hitos

1. **Fase 0:** repo, `.gitignore`, Makefile base, bootstrap Terraform (S3 state + lockfile nativo), tags y presupuesto con alertas.
2. **Fase 1:** tabla DynamoDB, Lambda `orders-api`, HTTP API y verificación con `curl`.
