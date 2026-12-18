---
phase: 8
name: testing
status: todo
depends_on: [7]
---

# Fase 8 — Pruebas unitarias y E2E

## Objetivo

Automatizar la confianza en el sistema: pruebas unitarias Go con fakes y un script E2E en bash contra el stack real que cubra caminos felices, fallos compensados, idempotencia y autenticación.

## Referencias

- `docs/spec/requirements.md` (FR-9)
- `docs/spec/saga.md` (escenarios de prueba)
- `docs/spec/api/openapi.yaml`, `docs/spec/events/envelope.schema.json`
- `docs/plan/costs-and-risks.md`

## Tareas atómicas

- [ ] Spec-first: derivar checklist de pruebas desde requisitos y escenarios de saga; documentar en esta task o en `docs/spec/requirements.md` si falta algún caso.
- [ ] Pruebas unitarias Go (tabla, `t.TempDir`, fakes de repositorio/reloj/IDs):
  - Validación de pedidos (límites, SKU duplicado, tipos, paymentMethod, moneda/totales).
  - Idempotencia (hash, replay, conflicto, expiración por `expiresAt`).
  - Mapeo outbox -> evento EventBridge y manejo de fallos de batch.
  - Notifier (parseo envelope, dedupe, fallos parciales).
  - Tareas de saga (`reserve`, `release`, `charge`, `refund`, `confirm`, `cancel`) con estados existentes/duplicados.
- [ ] `go test -race ./...`, `go vet ./...`, cobertura razonable (no obsesionarse con 100%).
- [ ] Crear `scripts/wait-order.sh` (polling hasta estado terminal con timeout) y `scripts/e2e.sh`:
  - Crear usuario/token de prueba (o reutilizar variables de entorno).
  - Happy path: crear pedido -> `CONFIRMED`.
  - Pago rechazado: `card_declined` -> `CANCELLED`, stock restaurado.
  - Stock insuficiente -> `CANCELLED`.
  - Idempotencia: mismo request -> mismo `orderId`; payload distinto -> 409.
  - Sin token -> 401/403; pedido de otro usuario -> 404.
  - Validar al menos estructura de eventos en logs de auditoría o salida de notifier.
- [ ] Objetivos de Makefile: `test`, `e2e`, `check` (fmt + vet + test + terraform fmt/validate).
- [ ] Ejecutar suite completa y guardar resumen en evidencia; actualizar `STATE.md` y tag `phase-08`.

## Archivos esperados (+ / ~)

```text
+ services/internal/**/*_test.go
+ services/cmd/**/*_test.go (si aplica)
+ scripts/wait-order.sh
+ scripts/e2e.sh
~ Makefile
~ docs/STATE.md
~ docs/tasks/phase-08-testing.md
```

## Verificación (bash)

```bash
make check
./scripts/e2e.sh
```

Resultado esperado: todos los tests Go en verde con `-race`; script E2E termina con código 0 y reporta cada escenario como PASS; no deja pedidos en `PENDING`.

## Definition of Done

- [ ] `go test -race ./...` y `go vet ./...` pasan.
- [ ] `terraform fmt -check -recursive` y `terraform validate` pasan.
- [ ] E2E cubre happy path, 2 fallos compensados, idempotencia y auth.
- [ ] Scripts usan bash (WSL) y `curl` bash; sin dependencias no documentadas (requieren `aws`, `jq`, `curl`, `uuidgen`).
- [ ] `STATE.md` actualizado y tag `phase-08`.

## Resultado y evidencia

- Fecha:
- Resultados de tests (resumen):
- Resultados E2E por escenario:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
