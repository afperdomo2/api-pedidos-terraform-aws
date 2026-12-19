# ADR 0006 — Layout Terraform en `infra/terraform/` y `bootstrap/state/` como root module

- Fecha: 2026-12-18
- Estado: Aceptado

## Contexto

El proyecto tiene código de aplicación Go (`services/`), documentación (`docs/`) e infraestructura Terraform. Se compararon las convenciones de `bodegatech` y `my_pets_monorepo`, donde:

- Todo Terraform vive bajo `terraform/` o `infra/terraform/`.
- `bootstrap/state/` es un **root module de Terraform** que se ejecuta una vez para crear el bucket S3 de state remoto (no es una carpeta para almacenar archivos de estado).
- Ese root module usa **state local por defecto** (`terraform.tfstate` en su propio directorio, ignorado por Git), porque el bucket que crea todavía no existe (huevo y gallina).
- Los entornos viven en `environments/<env>/` y usan backend S3 con keys `<env>/terraform.tfstate` y `use_lockfile = true`.

Se busca además evitar ejecuciones accidentales de Terraform contra la cuenta equivocada y separar valores reales de ejemplos versionados.

## Decisión

1. Todo el código Terraform vive en `infra/terraform/`, con `modules/`, `bootstrap/state/` y `environments/<env>/`.
2. `infra/terraform/bootstrap/state/` es el root module one-time para el bootstrap (bucket S3 de state remoto; también el presupuesto mensual de la Fase 0). Contiene `versions.tf`, `providers.tf`, `variables.tf`, `locals.tf`, `s3.tf`, `budget.tf`, `outputs.tf`, `README.md` y `terraform.tfvars.example`.
3. El bootstrap **no declara `backend`**: usa el backend local por defecto y su state queda en `infra/terraform/bootstrap/state/terraform.tfstate`, ignorado por el `.gitignore` de la raíz. No se migra a S3.
4. Los entornos de aplicación viven en `infra/terraform/environments/<env>/` (primero `dev`), con `backend.tf` hacia el bucket creado por el bootstrap:
   - `bucket = "<state_bucket_name>"`
   - `key = "dev/terraform.tfstate"` (y `staging/...`, `prod/...` en el futuro)
   - `region = "us-east-2"`, `encrypt = true`, `use_lockfile = true`
5. Cada root stack configura `allowed_account_ids` en el provider AWS mediante la variable obligatoria `allowed_account_ids` (`list(string)`, 12 dígitos) y un `terraform.tfvars` local ignorado por Git; se versiona `terraform.tfvars.example`.
6. Los locales van en `locals.tf`; los recursos se separan por dominio (`s3.tf` para bucket y bucket policy; `budget.tf` para AWS Budgets). La bucket policy de S3 se mantiene junto al bucket porque es una resource-based policy de S3, no un rol IAM.
7. El agente no ejecuta comandos de Terraform; el usuario los ejecuta y comparte la salida (ver `AGENTS.md`).

## Alternativas consideradas

- **`terraform/` en la raíz:** válido para repos solo de Terraform; se prefirió `infra/terraform/` para separar explícitamente IaC de `services/` y `docs/`.
- **`infra/` con Terraform directamente:** válido; se eligió `infra/terraform/` para dejar espacio a otras herramientas de infraestructura.
- **Root module en `bootstrap/` con subcarpeta `state/` para guardar el state local:** se descartó porque no sigue la convención de los repos de referencia y confunde el propósito de `bootstrap/state/`.
- **Migrar el state del bootstrap a S3 después de crear el bucket:** se descartó; el bootstrap se ejecuta una vez y su state local (ignorado) es suficiente y es lo que hacen los repos de referencia. El bucket creado se usa para los states de los entornos.
- **Estado remoto en `bootstrap/state/terraform.tfstate` o `stacks/dev/state/terraform.tfstate`:** descartado; se usa la convención `<env>/terraform.tfstate`.

## Consecuencias

- Positivas: layout alineado con `my_pets_monorepo` y `bodegatech`; queda claro que `bootstrap/state/` es un root module; sin backend especial para el bootstrap; los entornos usan el bucket S3 con keys simples por entorno; menos archivos auxiliares (sin `.gitignore` local ni `backend.tf` en bootstrap).
- Negativas: el state del bootstrap es local y debe conservarse en la máquina (si se pierde, los recursos del bootstrap se importan o recrean); `allowed_account_ids` no protege frente a un operador malicioso, solo evita errores de cuenta.
- El presupuesto de AWS de la Fase 0 vivirá en el mismo root module `bootstrap/state/` (bucket + budget) para tener un solo state local de bootstrap.
