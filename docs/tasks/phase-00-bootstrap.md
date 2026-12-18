---
phase: 0
name: bootstrap
status: in_progress
depends_on: []
---

# Fase 0 — Base, estado remoto y presupuesto

## Objetivo

Dejar el repositorio listo para trabajar con Terraform: Git, `.gitignore`, Makefile seccionado con targets de bootstrap y de los entornos `dev`/`prod`, versiones fijadas, root module de bootstrap (`bootstrap/state`) con state local que crea el bucket S3 de state remoto, tags comunes, presupuesto con alertas por email y entornos `dev`/`prod` vacíos apuntando al backend remoto.

## Referencias

- `docs/plan/architecture.md`
- `docs/plan/costs-and-risks.md` (secciones 1–4)
- `docs/runbooks/destroy.md`
- `docs/spec/nfr.md` (secciones 1 y 2)
- `docs/adr/0006-terraform-layout-and-state.md`

## Tareas atómicas

- [x] Confirmar región (`us-east-2`) y cuenta con `aws sts get-caller-identity`; verificar plan FREE.
- [x] Inicializar Git (`git init`) y crear `.gitignore` (`build/`, `.terraform/`, `*.tfstate*`, `terraform.tfvars`, `*.zip`, `.env*`, etc.).
- [x] Crear `Makefile` base con objetivos `fmt`, `validate`, `plan`, `apply`, `destroy` y sus variantes de bootstrap/entorno (sin código de aplicación todavía); luego seccionado y ampliado con targets `tf-*` para bootstrap, dev y prod.
- [x] Crear el root module `infra/terraform/bootstrap/state/` con `versions.tf` (fijar `required_version` y provider `hashicorp/aws` tras verificar con `terraform init`), `providers.tf` (`allowed_account_ids` + `default_tags`), `variables.tf` (incluye `allowed_account_ids`), `locals.tf`, `main.tf`, `outputs.tf`, `terraform.tfvars.example` y `README.md`. Sin `backend.tf`: usa el state local por defecto (`terraform.tfstate` en esa carpeta, ignorado por Git).
- [x] En `bootstrap/state/main.tf` crear el bucket S3 de estado remoto: versioning habilitado, SSE-S3 (`AES256`), ownership controls (`BucketOwnerEnforced`), block public access total, política que deniegue requests sin TLS (`aws:SecureTransport = false`), lifecycle de multipart/versiones no actuales y `prevent_destroy`. Variable `state_bucket_name` + outputs `state_bucket_name`/`state_bucket_arn`. Nombre único `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2`.
- [ ] Crear `aws_budgets_budget` mensual (límite USD 10) con notificaciones por email: `ACTUAL` 50%, `ACTUAL` 100%, `FORECASTED` 100%. Email y límite por variables en `terraform.tfvars` local (no commitear).
- [ ] Validar y aplicar el bootstrap **con state local** en `infra/terraform/bootstrap/state/terraform.tfstate` (ignorado por Git). El state del bootstrap no se migra a S3; los entornos usan el bucket creado por este stack.
- [x] Crear `infra/terraform/environments/dev/` y `infra/terraform/environments/prod/` con `backend.tf` apuntando al bucket de state (`bucket = "orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2"`, `key = "dev/terraform.tfstate"` / `"prod/terraform.tfstate"`, `region = "us-east-2"`, `encrypt = true`, `use_lockfile = true`), provider con `allowed_account_ids` y `default_tags` (`App`, `Environment`, `ManagedBy`, `Project`), `locals.tf`, variables base, `main.tf`/`outputs.tf` sin recursos de aplicación, `terraform.tfvars.example`, `README.md` y `terraform.tfvars` local ignorado.
- [ ] Verificar que `terraform plan` en `environments/dev` y `environments/prod` no crea recursos de aplicación (solo valida backend, provider y variables).
- [ ] Crear/versionar los `.terraform.lock.hcl` en bootstrap y en `environments/dev` y `environments/prod` (no commitear state ni tfvars reales).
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
+ infra/terraform/environments/dev/main.tf
+ infra/terraform/environments/dev/outputs.tf
+ infra/terraform/environments/dev/terraform.tfvars.example
+ infra/terraform/environments/dev/README.md
+ infra/terraform/environments/prod/backend.tf
+ infra/terraform/environments/prod/versions.tf
+ infra/terraform/environments/prod/providers.tf
+ infra/terraform/environments/prod/locals.tf
+ infra/terraform/environments/prod/variables.tf
+ infra/terraform/environments/prod/main.tf
+ infra/terraform/environments/prod/outputs.tf
+ infra/terraform/environments/prod/terraform.tfvars.example
+ infra/terraform/environments/prod/README.md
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
# Variables locales: ya existe infra/terraform/bootstrap/state/terraform.tfvars con el account ID real y el bucket name.
# Si faltara:
# make tf-bootstrap-tfvars

# Bootstrap (state local por defecto en bootstrap/state/terraform.tfstate)
make tf-bootstrap-init
make tf-bootstrap-plan
make tf-bootstrap-apply
make tf-bootstrap-output

# Atajo de formato/validación (sin configurar backend remoto)
# make tf-fmt-check
# make tf-validate

# Verificar bucket de state (usar el output state_bucket_name real)
export STATE_BUCKET="orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2"
aws s3api get-bucket-versioning --bucket "$STATE_BUCKET"
aws s3api get-bucket-encryption --bucket "$STATE_BUCKET"
aws s3api get-public-access-block --bucket "$STATE_BUCKET"

# Presupuesto (verificar en Billing/Budgets que aparezca y que el email esté confirmado)
aws budgets describe-budgets \
  --account-id "$(aws sts get-caller-identity --query Account --output text)" \
  --query 'Budgets[].{Name:BudgetName,Limit:BudgetLimit}'

# Cuando el bucket de bootstrap ya exista (punto 7):
# make tf-dev-init && make tf-dev-plan
# make tf-prod-init && make tf-prod-plan
```

Resultado esperado: `fmt` y `validate` sin errores; versioning `Enabled`; cifrado `AES256`; Block Public Access en `true`; state local del bootstrap en `infra/terraform/bootstrap/state/terraform.tfstate` (ignorado por Git); presupuesto listado; `environments/dev` con backend S3 configurado y `plan` limpio sin recursos de aplicación.

## Definition of Done

- [ ] No hay secretos, `tfstate` ni `terraform.tfvars` reales en Git.
- [ ] El bootstrap usa state local (`bootstrap/state/terraform.tfstate`, ignorado) y crea el bucket S3 de state remoto + presupuesto.
- [ ] `environments/dev` y `environments/prod` usan backend S3 con `key = "dev/terraform.tfstate"` / `"prod/terraform.tfstate"`, `encrypt = true` y `use_lockfile = true`.
- [ ] Presupuesto creado y alertas configuradas; email de confirmación recibido.
- [ ] `terraform plan` en `environments/dev` es limpio (sin recursos nuevos).
- [ ] `.terraform.lock.hcl` versionados y `docs/STATE.md` actualizado; tag `phase-00` creado.
- [ ] Se explicó al usuario cada recurso, argumento y dependencia; diagrama IAM si aplica (F0 no crea roles de ejecución).

## Resultado y evidencia

> En progreso: puntos 1–5 y 8 completados (2026-12-18), Makefile seccionado. Pendientes: 6 (presupuesto), 7 (apply bootstrap), 9 (plan de entornos sin recursos), 10 (lockfiles también en entornos) y 11 (commit/tag).

- **Punto 1 (identidad/plan/región):** `aws sts get-caller-identity` OK (cuenta de la sesión `us-east-2`); `freetier get-account-plan-state`: `FREE` / `ACTIVE`, créditos ~USD 177.82, vencimiento 2027-05-27.
- **Punto 2 (Git):** `git init -b main`; `.gitignore` creado (Terraform state/plan/locks, tfvars/secretos, `build/`, zips, `.env*`, editores/SO).
- **Punto 3 (Makefile):** seccionado con ayuda agrupada (`##@`): global (`tf-fmt`, `tf-fmt-check`, `tf-validate`), bootstrap (`tf-bootstrap-tfvars/init/plan/apply/output/destroy`), dev (`tf-dev-*`) y prod (`tf-prod-*`). Los destroy exigen `CONFIRM=<entorno>`. Destinos: `bootstrap/state`, `environments/dev`, `environments/prod`.
- **Punto 4 (root module bootstrap/state):** `versions.tf`, `providers.tf` (`allowed_account_ids` + `default_tags`), `variables.tf`, `locals.tf`, `main.tf`, `outputs.tf`, `terraform.tfvars.example`, `terraform.tfvars` real (ignorado) y `README.md`. Sin `backend.tf`: backend local por defecto (`bootstrap/state/terraform.tfstate`). `hashicorp/aws v6.75.0` en `.terraform.lock.hcl`.
- **Punto 5 (bucket S3 de state):** implementado en `bootstrap/state/main.tf`: `aws_s3_bucket` (`orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2`, `prevent_destroy = true`), `aws_s3_bucket_ownership_controls` (`BucketOwnerEnforced`), `aws_s3_bucket_public_access_block` (todo `true`), `aws_s3_bucket_versioning` (`Enabled`), `aws_s3_bucket_server_side_encryption_configuration` (`AES256`), `aws_s3_bucket_lifecycle_configuration` (aborta multipart a 7 días, expira versiones no actuales a 90 días), `aws_s3_bucket_policy` con `DenyInsecureTransport` (`aws:SecureTransport=false`). Outputs `state_bucket_name` y `state_bucket_arn`; variable `state_bucket_name` validada.
- **Punto 8 (entornos dev y prod):** creados `infra/terraform/environments/dev/` y `infra/terraform/environments/prod/` con `backend.tf` al bucket de state (`key = "dev/terraform.tfstate"` y `"prod/terraform.tfstate"`, `encrypt = true`, `use_lockfile = true`), `versions.tf`, `providers.tf` (`allowed_account_ids` + `default_tags`), `variables.tf`, `locals.tf`, `main.tf`/`outputs.tf` sin recursos de aplicación, `.tfvars` reales ignorados y `README.md`.
- **Verificación pendiente del usuario:** el agente **no ejecutó Terraform** (regla de `AGENTS.md`). Pendiente ejecutar `make tf-fmt-check`, `make tf-validate` y luego `make tf-bootstrap-init/plan/apply/output` (puntos 7). Cuando exista el bucket: `make tf-dev-init/plan` y `make tf-prod-init/plan` (punto 9).
- Fecha: 2026-12-18.
- Versiones fijadas (Terraform/providers): Terraform `>= 1.11.0, < 2.0.0` (entorno 1.17.3); `hashicorp/aws ~> 6.75.0` → 6.75.0 (lockfile).
- Recursos AWS creados: ninguno todavía (solo código Terraform; pendiente apply del usuario).
- Salida resumida de verificación: chequeos del agente sin Terraform (`make help`/dry-run, `git check-ignore` de `.terraform/`, state, tfvars y `.env*`); `git status` en rama `main` sin commits aún. La verificación con Terraform la ejecuta el usuario.
- Incidencias / ajustes: `use_lockfile` de S3 está GA desde Terraform 1.11 (se fijó `>= 1.11.0`); layout final `infra/terraform/bootstrap/state/` + `infra/terraform/environments/{dev,prod}/`.
- Aprendizajes clave: `bootstrap/state` es un root module con state local (resuelve el huevo y la gallina); los entornos usan state remoto S3 con `use_lockfile`; el bucket de state se protege con `prevent_destroy`.
- Pendientes / deuda: punto 6 (AWS Budgets), punto 7 (apply bootstrap), punto 9 (plan de entornos), punto 10 (lockfiles de entornos), punto 11 (commit/tag); verificación completa del usuario.
