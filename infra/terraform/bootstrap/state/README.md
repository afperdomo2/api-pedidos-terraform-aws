# Bootstrap del state de Terraform

Root module de Terraform que se ejecuta **una sola vez** para crear el bucket S3 dedicado que usará el state remoto de los entornos de la aplicación (`dev`, y luego `staging`/`prod`).

No es un entorno de aplicación. Se llama `state` porque su responsabilidad principal es provisionar el bucket de state remoto.

## Estado actual de la Fase 0

El esqueleto del root module ya existe; los recursos se agregan en los siguientes puntos de la Fase 0:

- **Punto 5 (pendiente):** bucket S3 de state (versioning, SSE-S3, Block Public Access, ownership controls y política TLS-only).
- **Punto 6 (pendiente):** presupuesto mensual de AWS Budgets con notificaciones por email.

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
| `main.tf` | Recursos del bootstrap (S3 en el punto 5, Budgets en el punto 6) |
| `outputs.tf` | Outputs del bootstrap (se agregan en los puntos 5 y 6) |
| `terraform.tfvars.example` | Ejemplo versionado de variables |
| `.terraform.lock.hcl` | Versión exacta y checksums del provider (versionado) |

## Variables

| Variable | Tipo | Default | Descripción |
|---|---|---|---|
| `aws_region` | `string` | `us-east-2` | Región de AWS para el bootstrap y el bucket de estado |
| `project_name` | `string` | `orders` | Nombre corto del proyecto para etiquetas y nombres |
| `allowed_account_ids` | `list(string)` | — (obligatoria) | IDs de cuenta AWS permitidos (12 dígitos); evita aplicar con credenciales de otra cuenta |

`terraform.tfvars` está ignorado por Git. Se versiona solo `terraform.tfvars.example`:

```bash
make tfvars-bootstrap
# o manualmente:
cp terraform.tfvars.example terraform.tfvars
```

Reemplaza el placeholder `<AWS_ACCOUNT_ID>` por el account ID real.

## Uso (lo ejecuta el usuario)

> Regla del proyecto (`AGENTS.md`): el agente no ejecuta comandos de Terraform; entrega los comandos y explica el resultado esperado. Los ejecuta el usuario.

Desde la raíz del repo:

```bash
make init-bootstrap
make plan-bootstrap
make apply-bootstrap
```

O directamente en este directorio:

```bash
terraform init
terraform fmt -recursive
terraform validate
terraform plan -out=tfplan
terraform show tfplan
terraform apply tfplan
```

Después del `apply` se pueden consultar los outputs:

```bash
terraform output state_bucket_name
terraform output state_bucket_arn
```

## Después del bootstrap

Cuando existan los entornos (por ejemplo `infra/terraform/environments/dev/`), cada uno configura su `backend.tf` apuntando al bucket creado por este root module:

```hcl
terraform {
  backend "s3" {
    bucket       = "<state_bucket_name>"
    key          = "dev/terraform.tfstate"
    region       = "us-east-2"
    encrypt      = true
    use_lockfile = true
  }
}
```

Convención de keys por entorno: `<env>/terraform.tfstate` (`dev/terraform.tfstate`, `staging/terraform.tfstate`, `prod/terraform.tfstate`). Cada entorno ejecuta `terraform init` en su propio directorio.

## Referencias

- `docs/adr/0006-terraform-layout-and-state.md` — decisión de layout y estado.
- `docs/tasks/phase-00-bootstrap.md` — tareas de la Fase 0.
- `docs/runbooks/destroy.md` — destrucción ordenada.
