---
phase: 0
name: bootstrap
status: in_progress
depends_on: []
---

# Fase 0 — Base, estado remoto y presupuesto

## Objetivo

Dejar el repositorio listo para trabajar con Terraform: Git, `.gitignore`, Makefile base, versiones fijadas, root module de bootstrap (`bootstrap/state`) con state local que crea el bucket S3 de state remoto, tags comunes, presupuesto con alertas por email y entorno `dev` vacío apuntando al backend remoto.

## Referencias

- `docs/plan/architecture.md`
- `docs/plan/costs-and-risks.md` (secciones 1–4)
- `docs/runbooks/destroy.md`
- `docs/spec/nfr.md` (secciones 1 y 2)
- `docs/adr/0006-terraform-layout-and-state.md`

## Tareas atómicas

- [x] Confirmar región (`us-east-2`) y cuenta con `aws sts get-caller-identity`; verificar plan FREE.
- [x] Inicializar Git (`git init`) y crear `.gitignore` (`build/`, `.terraform/`, `*.tfstate*`, `terraform.tfvars`, `*.zip`, `.env*`, etc.).
- [x] Crear `Makefile` base con objetivos `fmt`, `validate`, `plan`, `apply`, `destroy` y sus variantes de bootstrap/entorno (sin código de aplicación todavía).
- [x] Crear el root module `infra/terraform/bootstrap/state/` con `versions.tf` (fijar `required_version` y provider `hashicorp/aws` tras verificar con `terraform init`), `providers.tf` (`allowed_account_ids` + `default_tags`), `variables.tf` (incluye `allowed_account_ids`), `locals.tf`, `main.tf`, `outputs.tf`, `terraform.tfvars.example` y `README.md`. Sin `backend.tf`: usa el state local por defecto (`terraform.tfstate` en esa carpeta, ignorado por Git).
- [ ] En `bootstrap/state/main.tf` crear el bucket S3 de estado remoto: versioning habilitado, SSE-S3 (`AES256`), ownership controls (`BucketOwnerEnforced`), block public access total, política que deniegue requests sin TLS (`aws:SecureTransport = false`). Nombre único (account ID o `bucket_prefix`).
- [ ] Crear `aws_budgets_budget` mensual (límite USD 10) con notificaciones por email: `ACTUAL` 50%, `ACTUAL` 100%, `FORECASTED` 100%. Email y límite por variables en `terraform.tfvars` local (no commitear).
- [ ] Validar y aplicar el bootstrap **con state local** en `infra/terraform/bootstrap/state/terraform.tfstate` (ignorado por Git). El state del bootstrap no se migra a S3; los entornos usan el bucket creado por este stack.
- [ ] Crear `infra/terraform/environments/dev/` con `backend.tf` apuntando al bucket de state (`bucket = "<state_bucket_name>"`, `key = "dev/terraform.tfstate"`, `region = "us-east-2"`, `encrypt = true`, `use_lockfile = true`), provider con `allowed_account_ids` y `default_tags` (`App`, `Environment`, `ManagedBy`, `Project`), `locals.tf`, variables base y `terraform.tfvars.example`. Sin recursos de aplicación aún.
- [ ] Verificar que `terraform plan` en `environments/dev` no crea recursos de aplicación (solo valida backend, provider y variables).
- [ ] Crear/versionar `.terraform.lock.hcl` en bootstrap y en `environments/dev` (no commitear state ni tfvars reales).
- [ ] Primer commit y tag `phase-00`; actualizar `docs/STATE.md` y evidencia de esta task.

## Archivos esperados (+ / ~)

```text
+ .gitignore
+ Makefile
+ infra/terraform/bootstrap/state/versions.tf
+ infra/terraform/bootstrap/state/providers.tf
+ infra/terraform/bootstrap/state/variables.tf
+ infra/terraform/bootstrap/state/locals.tf
+ infra/terraform/bootstrap/state/main.tf
+ infra/terraform/bootstrap/state/outputs.tf
+ infra/terraform/bootstrap/state/README.md
+ infra/terraform/bootstrap/state/terraform.tfvars.example
+ infra/terraform/bootstrap/state/.terraform.lock.hcl
+ infra/terraform/environments/dev/backend.tf
+ infra/terraform/environments/dev/versions.tf
+ infra/terraform/environments/dev/providers.tf
+ infra/terraform/environments/dev/locals.tf
+ infra/terraform/environments/dev/variables.tf
+ infra/terraform/environments/dev/outputs.tf
+ infra/terraform/environments/dev/terraform.tfvars.example
+ docs/adr/0006-terraform-layout-and-state.md
~ AGENTS.md
~ docs/STATE.md
~ docs/plan/architecture.md
~ docs/runbooks/destroy.md
~ docs/tasks/phase-00-bootstrap.md
```

No se versionan: `terraform.tfstate*`, `.terraform/`, `terraform.tfvars` reales ni `tfplan`.

## Verificación (bash)

> El usuario ejecuta los comandos de Terraform; el agente no los ejecuta (ver `AGENTS.md`).

```bash
# Variables locales: ya existe infra/terraform/bootstrap/state/terraform.tfvars con el account ID real.
# Si faltara:
# make tfvars-bootstrap

# Bootstrap (state local por defecto en bootstrap/state/terraform.tfstate)
terraform -chdir=infra/terraform/bootstrap/state init
terraform -chdir=infra/terraform/bootstrap/state fmt -check -recursive
terraform -chdir=infra/terraform/bootstrap/state validate
terraform -chdir=infra/terraform/bootstrap/state plan
terraform -chdir=infra/terraform/bootstrap/state apply

# Verificar bucket de state (usar el output state_bucket_name real)
export STATE_BUCKET="<bucket-de-estado>"
aws s3api get-bucket-versioning --bucket "$STATE_BUCKET"
aws s3api get-bucket-encryption --bucket "$STATE_BUCKET"
aws s3api get-public-access-block --bucket "$STATE_BUCKET"

# Presupuesto (verificar en Billing/Budgets que aparezca y que el email esté confirmado)
aws budgets describe-budgets \
  --account-id "$(aws sts get-caller-identity --query Account --output text)" \
  --query 'Budgets[].{Name:BudgetName,Limit:BudgetLimit}'

# Cuando exista environments/dev:
# terraform -chdir=infra/terraform/environments/dev init
# terraform -chdir=infra/terraform/environments/dev validate
# terraform -chdir=infra/terraform/environments/dev plan
# aws s3 ls "s3://${STATE_BUCKET}/dev/"   # aún vacío hasta el primer apply de dev
```

Resultado esperado: `fmt` y `validate` sin errores; versioning `Enabled`; cifrado `AES256`; Block Public Access en `true`; state local del bootstrap en `infra/terraform/bootstrap/state/terraform.tfstate` (ignorado por Git); presupuesto listado; `environments/dev` con backend S3 configurado y `plan` limpio sin recursos de aplicación.

## Definition of Done

- [ ] No hay secretos, `tfstate` ni `terraform.tfvars` reales en Git.
- [ ] El bootstrap usa state local (`bootstrap/state/terraform.tfstate`, ignorado) y crea el bucket S3 de state remoto + presupuesto.
- [ ] `environments/dev` usa backend S3 con `key = "dev/terraform.tfstate"`, `encrypt = true` y `use_lockfile = true`.
- [ ] Presupuesto creado y alertas configuradas; email de confirmación recibido.
- [ ] `terraform plan` en `environments/dev` es limpio (sin recursos nuevos).
- [ ] `.terraform.lock.hcl` versionados y `docs/STATE.md` actualizado; tag `phase-00` creado.
- [ ] Se explicó al usuario cada recurso, argumento y dependencia; diagrama IAM si aplica (F0 no crea roles de ejecución).

## Resultado y evidencia

> En progreso: puntos 1–4 de 11 completados (2026-12-18). Pendiente desde el punto 5.

- **Punto 1 (identidad/plan/región):** `aws sts get-caller-identity` OK (cuenta de la sesión `us-east-2`); `freetier get-account-plan-state`: `FREE` / `ACTIVE`, créditos ~USD 177.82, vencimiento 2027-05-27.
- **Punto 2 (Git):** `git init -b main`; `.gitignore` creado (Terraform state/plan/locks, tfvars/secretos, `build/`, zips, `.env*`, editores/SO).
- **Punto 3 (Makefile):** objetivos `help`, `fmt`, `fmt-check`, `tfvars-bootstrap`, `tfvars`, `init`, `init-bootstrap`, `validate`, `validate-bootstrap`, `validate-stack`, `plan`, `plan-bootstrap`, `apply`, `apply-bootstrap`, `destroy`, `destroy-bootstrap`; `ENV ?= dev`; rutas `bootstrap/state` y `environments/$(ENV)`; sin código de aplicación.
- **Punto 4 (root module bootstrap/state):** creado en `infra/terraform/bootstrap/state/` con `versions.tf`, `providers.tf` (`allowed_account_ids` + `default_tags`), `variables.tf`, `locals.tf`, `main.tf`, `outputs.tf`, `terraform.tfvars.example` (placeholder) y `terraform.tfvars` local con el account ID real (ignorado por Git). Sin `backend.tf`: usa backend local por defecto (`bootstrap/state/terraform.tfstate`). `hashicorp/aws v6.75.0` en `.terraform.lock.hcl`. `README.md` documenta el stack completo.
- **Alineación con my_pets_monorepo (2026-12-18):** root module movido de `infra/terraform/bootstrap/` a `infra/terraform/bootstrap/state/`; eliminados `backend.tf` y `.gitignore` local; entornos futuros en `infra/terraform/environments/<env>/` con keys `<env>/terraform.tfstate`; el state del bootstrap queda local y no se migra a S3 (ver ADR 0006 actualizado).
- **Verificación pendiente del usuario:** el agente **no ejecutó Terraform** tras la regla de `AGENTS.md`. Pendiente ejecutar `terraform -chdir=infra/terraform/bootstrap/state init`, `fmt -check`, `validate` (y `plan` cuando se agreguen recursos en puntos 5–6).
- Fecha: 2026-12-18.
- Versiones fijadas (Terraform/providers): Terraform `>= 1.11.0, < 2.0.0` (entorno 1.17.3); `hashicorp/aws ~> 6.75.0` → 6.75.0 (lockfile).
- Recursos creados: ninguno.
- Salida resumida de verificación: inicialmente `terraform init`/`fmt`/`validate` OK antes de la regla (en la ubicación previa); chequeos del agente sin Terraform: `make help`/dry-run y `git check-ignore` de `.terraform/`, state, tfvars y `.env*`; `git status` en rama `main` sin commits aún.
- Incidencias / ajustes: `use_lockfile` de S3 está GA desde Terraform 1.11 (se fijó `>= 1.11.0`); layout final `infra/terraform/bootstrap/state/` + `infra/terraform/environments/<env>/` y state local del bootstrap.
- Aprendizajes clave:
- Pendientes / deuda: verificación del usuario de `init`/`fmt`/`validate` con la nueva ruta y backend local; completar puntos 5–11.
