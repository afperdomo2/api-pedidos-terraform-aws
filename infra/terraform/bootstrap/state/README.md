# Bootstrap del state de Terraform

Root module de Terraform que se ejecuta **una sola vez** para crear el bucket S3 dedicado que usará el state remoto de los entornos de la aplicación (`dev` y `prod`).

No es un entorno de aplicación. Se llama `state` porque su responsabilidad principal es provisionar el bucket de state remoto.

## Estado actual de la Fase 0

- **Punto 5 implementado:** bucket S3 de state y sus configuraciones definidos en `s3.tf` y outputs en `outputs.tf`. Pendiente que el usuario ejecute `terraform init/plan/apply` si aún no lo hizo.
- **Punto 6 implementado:** presupuesto mensual de AWS Budgets definido en `budget.tf`, con límite y email por variables, tres notificaciones (`ACTUAL` 50%, `ACTUAL` 100%, `FORECASTED` 100%) y `cost_types` con `include_credit = false` / `include_refund = false` para medir consumo bruto antes de créditos. Pendiente `apply` y confirmar el email de AWS.

## Recursos que crean `s3.tf` y `budget.tf`

| Recurso | Configuración |
|---|---|
| `aws_s3_bucket.tfstate` | Bucket de state con `Name` y `Purpose=terraform-state`; `lifecycle.prevent_destroy = true` |
| `aws_s3_bucket_ownership_controls` | `BucketOwnerEnforced` (ACLs deshabilitadas) |
| `aws_s3_bucket_public_access_block` | Bloqueo total de acceso público |
| `aws_s3_bucket_versioning` | `Enabled` |
| `aws_s3_bucket_server_side_encryption_configuration` | SSE-S3 (`AES256`) |
| `aws_s3_bucket_lifecycle_configuration` | Aborta multipart incompletos a 7 días y expira versiones no actuales a 90 días |
| `aws_s3_bucket_policy` + `aws_iam_policy_document` | Deniega `s3:*` sin TLS (`aws:SecureTransport = false`) |
| `aws_budgets_budget.monthly` | Presupuesto mensual de costos (`orders-monthly-budget`) con límite `budget_limit_usd` USD, `cost_types` sin créditos ni reembolsos y notificaciones `ACTUAL` 50%, `ACTUAL` 100%, `FORECASTED` 100% al email configurado |

`prevent_destroy = true` evita borrar el bucket por accidente. Para destruirlo (por ejemplo al finalizar todo el aprendizaje) hay que quitar esa protección de forma consciente y vaciar el bucket; ver `docs/runbooks/destroy.md`.

> El presupuesto y sus notificaciones requieren confirmar el correo que envía AWS Budgets después del `apply`; los avisos se envían a `budget_alert_email`. Se excluyen créditos y reembolsos (`cost_types`) para que, en el plan FREE, las alertas midan el consumo bruto que está consumiendo créditos y no un costo neto de USD 0.

## Por qué usa state local

Existe un problema de huevo y gallina: el bucket S3 donde vivirá el state remoto todavía no existe. Por eso este root module **no declara `backend.tf`** y usa el backend local por defecto de Terraform:

```text
infra/terraform/bootstrap/state/
└── terraform.tfstate        # state local de este bootstrap (ignorado por Git)
```

- El state local del bootstrap **no se migra a S3**; se queda en esta carpeta, ignorado por Git.
- El `.gitignore` de la raíz ya ignora `.terraform/`, `*.tfstate`, `*.tfstate.*`, `*.tfplan`, `*.tflock` y `terraform.tfvars`.
- El bucket que crea este root module se usa como backend remoto de los entornos, no del propio bootstrap.

## Archivos

| Archivo | Propósito |
|---|---|
| `versions.tf` | Restricciones de Terraform (`>= 1.11.0, < 2.0.0`) y provider `hashicorp/aws ~> 6.75.0` |
| `providers.tf` | Provider AWS: región, `allowed_account_ids` y `default_tags` |
| `variables.tf` | Variables de entrada con validaciones |
| `locals.tf` | Tags comunes |
| `s3.tf` | Bucket S3 de state, ownership, public access block, versioning, cifrado SSE-S3, lifecycle, bucket policy TLS-only |
| `budget.tf` | Presupuesto AWS Budgets y notificaciones; excluye créditos/reembolsos para medir consumo bruto |
| `outputs.tf` | `state_bucket_name`, `state_bucket_arn` y `budget_name` |
| `terraform.tfvars.example` | Ejemplo versionado de variables |
| `.terraform.lock.hcl` | Versión exacta y checksums del provider (versionado) |

## Variables

| Variable | Tipo | Default | Descripción |
|---|---|---|---|
| `aws_region` | `string` | `us-east-2` | Región de AWS para el bootstrap y el bucket de estado |
| `project_name` | `string` | `orders` | Nombre corto del proyecto para etiquetas y nombres |
| `allowed_account_ids` | `list(string)` | — (obligatoria) | IDs de cuenta AWS permitidos (12 dígitos); evita aplicar con credenciales de otra cuenta |
| `state_bucket_name` | `string` | — (obligatoria) | Nombre global único del bucket S3 de state (3–63 caracteres, minúsculas, dígitos, puntos o guiones) |
| `budget_limit_usd` | `number` | `10` | Límite mensual del presupuesto de AWS en USD (debe ser > 0) |
| `budget_alert_email` | `string` | — (obligatoria) | Email que recibe las alertas de AWS Budgets (validado con formato de email); en `terraform.tfvars` local |

`terraform.tfvars` está ignorado por Git. Se versiona solo `terraform.tfvars.example`:

```bash
make tf-bootstrap-tfvars
# o manualmente:
cp terraform.tfvars.example terraform.tfvars
```

Reemplaza los placeholders por el account ID real y el nombre real del bucket.

## Uso (lo ejecuta el usuario)

> Regla del proyecto (`AGENTS.md`): el agente no ejecuta comandos de Terraform; entrega los comandos y explica el resultado esperado. Los ejecuta el usuario.

Desde la raíz del repo:

Atajo compuesto estilo BodegaTech: inicializa, planifica y aplica automáticamente. Revisa antes `terraform.tfvars`; no pausa para inspeccionar el plan:

```bash
make tf-bootstrap
```

`make tf-bootstrap` no pausa para revisar el plan. Si necesitas inspeccionarlo manualmente, ejecuta Terraform directamente desde este directorio:

```bash
terraform init
terraform fmt -recursive
terraform validate
terraform plan -out=bootstrap.tfplan
terraform show bootstrap.tfplan
terraform apply bootstrap.tfplan
```

El `apply` muestra los outputs al terminar. Para consultarlos después:

```bash
terraform -chdir=infra/terraform/bootstrap/state output
```

Outputs disponibles:

- `state_bucket_name`: nombre del bucket creado.
- `state_bucket_arn`: ARN del bucket.
- `budget_name`: nombre del presupuesto mensual (`orders-monthly-budget`).

## Después del bootstrap

Los entornos `dev` y `prod` ya tienen su `backend.tf` apuntando a este bucket:

| Entorno | Bucket | Key |
|---|---|---|
| `dev` | `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2` | `dev/terraform.tfstate` |
| `prod` | `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2` | `prod/terraform.tfstate` |

Cuando el bucket exista, desde cada entorno se ejecuta `make tf-dev-init` / `make tf-prod-init` según corresponda.

## Referencias

- `docs/adr/0006-terraform-layout-and-state.md` — decisión de layout y estado.
- `docs/tasks/phase-00-bootstrap.md` — tareas de la Fase 0.
- `docs/runbooks/destroy.md` — destrucción ordenada.
