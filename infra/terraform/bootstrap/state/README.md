# Bootstrap del state de Terraform

Root module de Terraform que se ejecuta **una sola vez** para crear el bucket S3 dedicado que usará el state remoto de los entornos de la aplicación (`dev` y `prod`).

No es un entorno de aplicación. Se llama `state` porque su responsabilidad principal es provisionar el bucket de state remoto.

## Estado actual de la Fase 0

- **Punto 5 implementado:** el bucket S3 de state y sus configuraciones ya están definidos en `main.tf` y los outputs en `outputs.tf`. Pendiente que el usuario ejecute `terraform init/plan/apply`.
- **Punto 6 pendiente:** presupuesto mensual de AWS Budgets con notificaciones por email (se agregará en este mismo root module).

## Recursos que crea `main.tf`

| Recurso | Configuración |
|---|---|
| `aws_s3_bucket.tfstate` | Bucket de state con `Name` y `Purpose=terraform-state`; `lifecycle.prevent_destroy = true` |
| `aws_s3_bucket_ownership_controls` | `BucketOwnerEnforced` (ACLs deshabilitadas) |
| `aws_s3_bucket_public_access_block` | Bloqueo total de acceso público |
| `aws_s3_bucket_versioning` | `Enabled` |
| `aws_s3_bucket_server_side_encryption_configuration` | SSE-S3 (`AES256`) |
| `aws_s3_bucket_lifecycle_configuration` | Aborta multipart incompletos a 7 días y expira versiones no actuales a 90 días |
| `aws_s3_bucket_policy` + `aws_iam_policy_document` | Deniega `s3:*` sin TLS (`aws:SecureTransport = false`) |

`prevent_destroy = true` evita borrar el bucket por accidente. Para destruirlo (por ejemplo al finalizar todo el aprendizaje) hay que quitar esa protección de forma consciente y vaciar el bucket; ver `docs/runbooks/destroy.md`.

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
| `main.tf` | Bucket S3 de state y sus configuraciones |
| `outputs.tf` | `state_bucket_name` y `state_bucket_arn` |
| `terraform.tfvars.example` | Ejemplo versionado de variables |
| `.terraform.lock.hcl` | Versión exacta y checksums del provider (versionado) |

## Variables

| Variable | Tipo | Default | Descripción |
|---|---|---|---|
| `aws_region` | `string` | `us-east-2` | Región de AWS para el bootstrap y el bucket de estado |
| `project_name` | `string` | `orders` | Nombre corto del proyecto para etiquetas y nombres |
| `allowed_account_ids` | `list(string)` | — (obligatoria) | IDs de cuenta AWS permitidos (12 dígitos); evita aplicar con credenciales de otra cuenta |
| `state_bucket_name` | `string` | — (obligatoria) | Nombre global único del bucket S3 de state (3–63 caracteres, minúsculas, dígitos, puntos o guiones) |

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

```bash
make tf-bootstrap-init
make tf-bootstrap-plan
make tf-bootstrap-apply
make tf-bootstrap-output
```

O directamente en este directorio:

```bash
terraform init
terraform fmt -recursive
terraform validate
terraform plan -out=bootstrap.tfplan
terraform show bootstrap.tfplan
terraform apply bootstrap.tfplan
```

Outputs esperados tras el apply:

- `state_bucket_name`: nombre del bucket creado.
- `state_bucket_arn`: ARN del bucket.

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
