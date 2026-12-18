---
phase: 0
name: bootstrap
status: in_progress
depends_on: []
---

# Fase 0 — Base, estado remoto y presupuesto

## Objetivo

Dejar el repositorio listo para trabajar con Terraform: Git, `.gitignore`, Makefile base, versiones fijadas, backend remoto S3 con bloqueo nativo, tags comunes, presupuesto con alertas por email y stack `dev` vacío apuntando al backend remoto.

## Referencias

- `docs/plan/architecture.md`
- `docs/plan/costs-and-risks.md` (secciones 1–4)
- `docs/runbooks/destroy.md`
- `docs/spec/nfr.md` (secciones 1 y 2)

## Tareas atómicas

- [x] Confirmar región (`us-east-2`) y cuenta con `aws sts get-caller-identity`; verificar plan FREE.
- [x] Inicializar Git (`git init`) y crear `.gitignore` (`build/`, `.terraform/`, `*.tfstate*`, `terraform.tfvars`, `*.zip`, `.env*`, etc.).
- [x] Crear `Makefile` base con objetivos `fmt`, `validate`, `plan`, `apply`, `destroy` (sin código de aplicación todavía).
- [ ] Crear `infra/bootstrap/` con `versions.tf` (fijar `required_version` y provider `hashicorp/aws` tras verificar con `terraform init`), `providers.tf`, `variables.tf`, `main.tf`, `outputs.tf`.
- [ ] En bootstrap crear bucket S3 de estado: versioning habilitado, SSE-S3 (`AES256`), ownership controls (`BucketOwnerEnforced`), block public access total, bucket policy que deniegue requests sin TLS (`aws:SecureTransport = false`). Nombre único (account ID o `bucket_prefix`).
- [ ] Crear `aws_budgets_budget` mensual (límite USD 10) con notificaciones por email: `ACTUAL` 50%, `ACTUAL` 100%, `FORECASTED` 100%. Email por variable en `terraform.tfvars` local (no commitear).
- [ ] Aplicar bootstrap con estado local inicial; luego agregar backend S3 al propio bootstrap (`key = "bootstrap/terraform.tfstate"`, `use_lockfile = true`, `encrypt = true`) y migrar con `terraform init -migrate-state`.
- [ ] Crear `infra/stacks/dev/` con backend S3 (`key = "stacks/dev/terraform.tfstate"`, `use_lockfile = true`, `encrypt = true`), provider con `default_tags` (`App`, `Environment`, `ManagedBy`, `Project`), `locals.tf` de convención de nombres y variables base. Sin recursos de aplicación aún.
- [ ] Verificar que `terraform plan` en `stacks/dev` no crea recursos (solo valida backend/provider).
- [ ] Crear `.terraform.lock.hcl` en ambos stacks y commitearlos (no commitear state).
- [ ] Primer commit y tag `phase-00`; actualizar `docs/STATE.md` y evidencia de esta task.

## Archivos esperados (+ / ~)

```text
+ .gitignore
+ Makefile
+ infra/bootstrap/versions.tf
+ infra/bootstrap/providers.tf
+ infra/bootstrap/variables.tf
+ infra/bootstrap/main.tf
+ infra/bootstrap/outputs.tf
+ infra/stacks/dev/backend.tf
+ infra/stacks/dev/versions.tf
+ infra/stacks/dev/providers.tf
+ infra/stacks/dev/locals.tf
+ infra/stacks/dev/variables.tf
+ infra/stacks/dev/outputs.tf
+ infra/stacks/dev/terraform.tfvars.example
~ docs/STATE.md
~ docs/tasks/phase-00-bootstrap.md
```

## Verificación (bash)

```bash
# Formato y validación
terraform -chdir=infra/bootstrap fmt -check -recursive
terraform -chdir=infra/stacks/dev fmt -check -recursive
terraform -chdir=infra/bootstrap validate
terraform -chdir=infra/stacks/dev validate

# Backend y recursos de bootstrap (usar el nombre real del bucket output)
export STATE_BUCKET="<bucket-de-estado>"
aws s3api get-bucket-versioning --bucket "$STATE_BUCKET"
aws s3api get-bucket-encryption --bucket "$STATE_BUCKET"
aws s3api get-public-access-block --bucket "$STATE_BUCKET"
aws s3 ls "s3://${STATE_BUCKET}/bootstrap/"
aws s3 ls "s3://${STATE_BUCKET}/stacks/dev/"

# Presupuesto (verificar en Billing/Budgets que aparezca y que el email esté confirmado)
aws budgets describe-budgets \
  --account-id "$(aws sts get-caller-identity --query Account --output text)" \
  --query 'Budgets[].{Name:BudgetName,Limit:BudgetLimit}'
```

Resultado esperado: `fmt` y `validate` sin errores; versioning `Enabled`; cifrado `AES256`; bloqueo público en `true`; archivos de estado de bootstrap en S3; presupuesto listado.

## Definition of Done

- [ ] No hay secretos, `tfstate` ni `terraform.tfvars` reales en Git.
- [ ] Bootstrap y stack `dev` usan backend S3 con `use_lockfile = true`.
- [ ] Presupuesto creado y alertas configuradas; email de confirmación recibido.
- [ ] `terraform plan` en `stacks/dev` es limpio (sin recursos nuevos).
- [ ] `docs/STATE.md` actualizado y tag `phase-00` creado.
- [ ] Se explicó al usuario cada recurso, argumento y dependencia; diagrama IAM si aplica (F0 no crea roles de ejecución).

## Resultado y evidencia

> En progreso: puntos 1–3 de 11 completados (2026-12-18). Pendiente desde el punto 4.

- **Punto 1 (identidad/plan/región):** `aws sts get-caller-identity` OK (cuenta de la sesión `us-east-2`); `freetier get-account-plan-state`: `FREE` / `ACTIVE`, créditos ~USD 177.82, vencimiento 2027-05-27.
- **Punto 2 (Git):** `git init -b main`; `.gitignore` creado (Terraform state/plan/locks, tfvars/secretos, `build/`, zips, `.env*`, editores/SO).
- **Punto 3 (Makefile):** objetivos `help`, `fmt`, `fmt-check`, `init`, `init-bootstrap`, `validate`, `validate-bootstrap`, `validate-stack`, `plan`, `plan-bootstrap`, `apply`, `apply-bootstrap`, `destroy`, `destroy-bootstrap`; `ENV ?= dev`; sin código de aplicación.
- Fecha: 2026-12-18 (puntos 1–3).
- Versiones fijadas (Terraform/providers): pendiente (punto 4; según docs AWS vigentes, `use_lockfile` está GA desde Terraform 1.11, así que fijar `required_version >= 1.11`; en el entorno hay Terraform 1.17.3).
- Recursos creados: ninguno.
- Salida resumida de verificación: `make help` lista los 14 objetivos; `make -n plan`/`validate` resuelven `infra/stacks/dev` e `infra/bootstrap`; `git check-ignore` confirma que se ignoran `build/x.zip`, `.terraform/providers`, `*.tfstate`, `*.tflock`, `terraform.tfvars`, `terraform.tfvars.json`, `.env` y `.env.local`, y que siguen trackeables `docs/`, `Makefile`, `.gitignore`, `terraform.tfvars.example` e `infra/`; `git status` en rama `main` sin commits aún.
- Incidencias / ajustes: ninguno.
- Aprendizajes clave:
- Pendientes / deuda:
