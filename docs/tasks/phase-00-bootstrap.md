---
phase: 0
name: bootstrap
status: done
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
- [x] Crear el root module `infra/terraform/bootstrap/state/` con `versions.tf` (fijar `required_version` y provider `hashicorp/aws` tras verificar con `terraform init`), `providers.tf` (`allowed_account_ids` + `default_tags`), `variables.tf` (incluye `allowed_account_ids`), `locals.tf`, `outputs.tf`, `terraform.tfvars.example` y `README.md`; los recursos se separan en `s3.tf` (punto 5) y `budget.tf` (punto 6). Sin `backend.tf`: usa el state local por defecto (`terraform.tfstate` en esa carpeta, ignorado por Git).
- [x] En `bootstrap/state/s3.tf` crear el bucket S3 de estado remoto: versioning habilitado, SSE-S3 (`AES256`), ownership controls (`BucketOwnerEnforced`), block public access total, política que deniegue requests sin TLS (`aws:SecureTransport = false`), lifecycle de multipart/versiones no actuales y `prevent_destroy`. Variable `state_bucket_name` + outputs `state_bucket_name`/`state_bucket_arn`. Nombre único `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2`.
- [x] Crear `aws_budgets_budget` mensual en `bootstrap/state/budget.tf` (límite USD 10) con notificaciones por email `ACTUAL` 50%, `ACTUAL` 100% y `FORECASTED` 100%; `cost_types` con `include_credit = false` e `include_refund = false` para medir consumo bruto antes de créditos. Email y límite por variables en `terraform.tfvars` local (no commitear).
- [x] Validar y aplicar el bootstrap **con state local** en `infra/terraform/bootstrap/state/terraform.tfstate` (ignorado por Git). El state del bootstrap no se migra a S3; los entornos usan el bucket creado por este stack. Aplicado 2026-12-18: bucket ya existente + `aws_budgets_budget.monthly` creado (`1 added, 0 changed, 0 destroyed`).
- [x] Crear `infra/terraform/environments/dev/` y `infra/terraform/environments/prod/` con `backend.tf` apuntando al bucket de state (`bucket = "orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2"`, `key = "dev/terraform.tfstate"` / `"prod/terraform.tfstate"`, `region = "us-east-2"`, `encrypt = true`, `use_lockfile = true`), provider con `allowed_account_ids` y `default_tags` (`App`, `Environment`, `ManagedBy`, `Project`), `locals.tf`, variables base, `main.tf`/`outputs.tf` sin recursos de aplicación, `terraform.tfvars.example`, `README.md` y `terraform.tfvars` local ignorado.
- [x] Verificar que `terraform plan` en `environments/dev` y `environments/prod` no crea recursos de aplicación (solo valida backend, provider y variables).
- [x] Crear/versionar los `.terraform.lock.hcl` en bootstrap y en `environments/dev` y `environments/prod` (no commitear state ni tfvars reales).
- [x] Commit final y tag `phase-00`; actualizar `docs/STATE.md` y evidencia de esta task.

## Archivos esperados (+ / ~)

```text
+ .gitignore
+ Makefile
+ infra/terraform/bootstrap/state/versions.tf
+ infra/terraform/bootstrap/state/providers.tf
+ infra/terraform/bootstrap/state/variables.tf
+ infra/terraform/bootstrap/state/locals.tf
+ infra/terraform/bootstrap/state/s3.tf
+ infra/terraform/bootstrap/state/budget.tf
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
# Un solo comando: init + plan + apply automático
make tf-bootstrap

# Para consultar outputs tras el apply:
terraform -chdir=infra/terraform/bootstrap/state output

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

- [x] No hay secretos, `tfstate` ni `terraform.tfvars` reales en Git.
- [x] El bootstrap usa state local (`bootstrap/state/terraform.tfstate`, ignorado) y crea el bucket S3 de state remoto + presupuesto.
- [x] `environments/dev` y `environments/prod` usan backend S3 con `key = "dev/terraform.tfstate"` / `"prod/terraform.tfstate"`, `encrypt = true` y `use_lockfile = true`.
- [x] Presupuesto creado y alertas configuradas; email de confirmación confirmado por el usuario.
- [x] `terraform plan` en `environments/dev` y `environments/prod` es limpio (sin recursos de aplicación).
- [x] `.terraform.lock.hcl` versionados y `docs/STATE.md` actualizado; tag `phase-00` creado.
- [x] Se explicó al usuario cada recurso, argumento y dependencia; diagrama IAM si aplica (F0 no crea roles de ejecución).

## Resultado y evidencia

> **Fase 0 completada (11/11 puntos) — 2026-12-19.**

- **Punto 11 (cierre Fase 0):** commit final de documentación y tag `phase-00` creados el 2026-12-19; `docs/STATE.md` actualizado.

- **Punto 9 (planes de entornos):** `make tf-dev-init` y `make tf-prod-init` inicializaron backend S3; `make tf-dev-plan` y `make tf-prod-plan` mostraron únicamente cambios de outputs (`common_tags`, `environment`, `name_prefix`) y **0 recursos** para crear/cambiar/destruir; no se aplicó. Planes temporales `dev.tfplan`/`prod.tfplan` eliminados. Email de suscripción de AWS Budgets confirmado por el usuario.
- **Punto 10 (lockfiles):** `git ls-files '*terraform.lock.hcl'` confirma versionados los tres lockfiles (`bootstrap/state`, `environments/dev`, `environments/prod`), con `hashicorp/aws 6.75.0`; state y `terraform.tfvars` reales siguen ignorados.

- **Punto 1 (identidad/plan/región):** `aws sts get-caller-identity` OK (cuenta de la sesión `us-east-2`); `freetier get-account-plan-state`: `FREE` / `ACTIVE`, créditos ~USD 177.82, vencimiento 2027-05-27.
- **Punto 2 (Git):** `git init -b main`; `.gitignore` creado (Terraform state/plan/locks, tfvars/secretos, `build/`, zips, `.env*`, editores/SO).
- **Punto 3 (Makefile):** seccionado con ayuda agrupada (`##@`): Terraform (`tf-fmt`, `tf-fmt-check`, `tf-validate`, `tf-bootstrap`, `tf-bootstrap-tfvars`), dev (`tf-dev-*`) y prod (`tf-prod-*`). Se retiraron los targets individuales de init/plan/apply/output/destroy para bootstrap; `tf-bootstrap` ejecuta init, plan y apply automáticamente. Los destroy de entornos exigen `CONFIRM=<entorno>`. Destinos: `bootstrap/state`, `environments/dev`, `environments/prod`.
- **Punto 4 (root module bootstrap/state):** `versions.tf`, `providers.tf` (`allowed_account_ids` + `default_tags`), `variables.tf`, `locals.tf`, `outputs.tf`, `terraform.tfvars.example`, `terraform.tfvars` real (ignorado) y `README.md`. Sin `backend.tf`: backend local por defecto (`bootstrap/state/terraform.tfstate`). `hashicorp/aws v6.75.0` en `.terraform.lock.hcl`. Archivos de recursos separados por dominio: `s3.tf` y `budget.tf` (sin `main.tf`).
- **Punto 5 (bucket S3 de state):** implementado en `bootstrap/state/s3.tf`: `aws_s3_bucket` (`orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2`, `prevent_destroy = true`), `aws_s3_bucket_ownership_controls` (`BucketOwnerEnforced`), `aws_s3_bucket_public_access_block` (todo `true`), `aws_s3_bucket_versioning` (`Enabled`), `aws_s3_bucket_server_side_encryption_configuration` (`AES256`), `aws_s3_bucket_lifecycle_configuration` (aborta multipart a 7 días, expira versiones no actuales a 90 días), `aws_s3_bucket_policy` con `DenyInsecureTransport` (`aws:SecureTransport=false`). Outputs `state_bucket_name` y `state_bucket_arn`; variable `state_bucket_name` validada. El state local existente muestra los recursos del bucket creados por el usuario (sin presupuesto aún).
- **Punto 6 (presupuesto AWS Budgets):** implementado en `bootstrap/state/budget.tf`: `aws_budgets_budget.monthly` (`orders-monthly-budget`, tipo `COST`, `limit_amount = tostring(var.budget_limit_usd)`, `limit_unit = USD`, `time_unit = MONTHLY`, `cost_types { include_credit = false; include_refund = false }`) con tres bloques `notification` (`ACTUAL` 50%, `ACTUAL` 100%, `FORECASTED` 100%, operador `GREATER_THAN`, `threshold_type = PERCENTAGE`, `subscriber_email_addresses = [var.budget_alert_email]`). Variables nuevas: `budget_limit_usd` (default `10`, validación > 0) y `budget_alert_email` (obligatoria, validación de email). `terraform.tfvars` local actualizado con `budget_limit_usd = 10` y email de alertas (ignorado por Git); `.example` con placeholder `alerts@example.com`. Output nuevo: `budget_name`. El bootstrap se aplicó originalmente con el target individual `tf-bootstrap-apply` (posteriormente consolidado en `make tf-bootstrap`); `Apply complete! Resources: 1 added, 0 changed, 0 destroyed.`; notificaciones verificadas en AWS (`ACTUAL` 50/100 y `FORECASTED` 100 en estado `OK`). Pendiente confirmar el correo de suscripción que envía AWS Budgets.
- **Punto 8 (entornos dev y prod):** creados `infra/terraform/environments/dev/` y `infra/terraform/environments/prod/` con `backend.tf` al bucket de state (`key = "dev/terraform.tfstate"` y `"prod/terraform.tfstate"`, `encrypt = true`, `use_lockfile = true`), `versions.tf`, `providers.tf` (`allowed_account_ids` + `default_tags`), `variables.tf`, `locals.tf`, `main.tf`/`outputs.tf` sin recursos de aplicación, `.tfvars` reales ignorados y `README.md`.
- **Punto 7 (apply bootstrap):** en la ejecución original se usaron los targets individuales de plan, apply y output (luego retirados al consolidarlos en `make tf-bootstrap`). `tf-fmt-check` y `tf-validate` pasaron; el plan mostró `1 to add, 0 to change, 0 to destroy`; el apply reportó `1 added, 0 changed, 0 destroyed`. Los outputs fueron `budget_name = "orders-monthly-budget"` y `state_bucket_name = "orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2"`. AWS CLI confirmó el presupuesto y sus notificaciones. State local actualizado (bucket + presupuesto).
- **Verificación pendiente:** ninguna; Fase 0 cerrada con tag `phase-00`.
- Fecha: 2026-12-18.
- Versiones fijadas (Terraform/providers): Terraform `>= 1.11.0, < 2.0.0` (entorno 1.17.3); `hashicorp/aws ~> 6.75.0` → 6.75.0 (lockfile).
- Recursos AWS creados: bucket S3 `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2` (con todas sus configuraciones) y presupuesto AWS Budgets `orders-monthly-budget` (creados 2026-12-18). Pendiente confirmar el correo de suscripción de AWS Budgets.
- Salida resumida de verificación histórica (antes de consolidar los targets bootstrap): `tf-fmt-check` y `tf-validate` OK; el plan mostró 1 recurso nuevo; apply OK (1 added, 0 changed, 0 destroyed); outputs y notificaciones del presupuesto verificados con AWS CLI; `git status` en rama `main` sin commits aún.
- Incidencias / ajustes: `use_lockfile` de S3 está GA desde Terraform 1.11 (se fijó `>= 1.11.0`); layout final `infra/terraform/bootstrap/state/` + `infra/terraform/environments/{dev,prod}/`; presupuesto con `cost_types` que excluye créditos y reembolsos.
- Aprendizajes clave: `bootstrap/state` es un root module con state local (resuelve el huevo y la gallina); los entornos usan state remoto S3 con `use_lockfile`; el bucket de state se protege con `prevent_destroy`; el presupuesto excluye créditos para medir consumo bruto en el plan FREE.
- Pendientes / deuda: ninguno para la Fase 0; siguiente Fase 1 (API mínima de pedidos).
