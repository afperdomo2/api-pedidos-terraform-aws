# Entorno `dev` — Terraform

Root module de la aplicación para el entorno de desarrollo.

## Estado actual

La tabla DynamoDB single-table `orders-dev` (punto 8) y la Lambda `orders-api-dev` con su rol IAM y log group (punto 9) están declarados mediante módulos reutilizables. Todavía no se han aplicado en AWS; el HTTP API se agregará en el siguiente punto.

Configuración declarada para la tabla:

- Capacidad on-demand (`PAY_PER_REQUEST`), claves string `PK` y `SK`.
- Cifrado en reposo activado con clave administrada por AWS; no se configura una CMK.
- Protección contra borrado desactivada para el entorno de práctica.
- Streams, TTL y PITR deshabilitados en Fase 1.

Configuración declarada para la Lambda:

- Runtime `provided.al2023`, arquitectura `arm64` y handler `bootstrap`.
- ZIP esperado en `build/orders-api.zip`; se genera con `make build-lambdas` antes del plan/apply.
- Variables de entorno `TABLE_NAME=orders-dev` y `ENVIRONMENT=dev`.
- Log group `/aws/lambda/orders-api-dev` con retención de 7 días.
- Rol de ejecución propio; trust policy para Lambda y permisos mínimos para DynamoDB y el log group.

Flujo IAM de la función:

```text
Lambda orders-api-dev
    │ asume
    ▼
Rol orders-api-dev
    ├─ Trust policy: lambda.amazonaws.com → sts:AssumeRole
    └─ Permissions policy:
         ├─ DynamoDB GetItem / PutItem / Query → tabla orders-dev
         └─ Logs CreateLogStream / PutLogEvents → log group propio
```

El ARN del log group se calcula en `locals.tf` usando la región, cuenta y nombre de función. Así, la policy del rol no depende del módulo Lambda que a su vez necesita ese rol, evitando una dependencia circular.

## Backend remoto

- Bucket: `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2` (lo crea el root module `infra/terraform/bootstrap/state`).
- Key: `dev/terraform.tfstate`.
- `encrypt = true` y `use_lockfile = true` (bloqueo nativo de S3, sin tabla DynamoDB).
- El bucket debe existir antes de ejecutar `terraform init` en este directorio: primero se aplica el bootstrap.

## Variables

`terraform.tfvars` está ignorado por Git. Se versiona solo `terraform.tfvars.example`:

```bash
make tf-dev-tfvars
```

Reemplaza el placeholder `<AWS_ACCOUNT_ID>` por el account ID real si todavía no existe el archivo local.

La tabla se instancia con `project_name` y `environment` (`orders` + `dev`), por lo que su nombre resulta `orders-dev`. Sus outputs `orders_table_name` y `orders_table_arn`, junto con `orders_api_function_name`, `orders_api_function_arn` y `orders_api_log_group_name`, estarán disponibles tras el `apply`.

## Uso (lo ejecuta el usuario)

```bash
make tf-dev-init
make tf-dev-plan
make tf-dev-apply
make tf-dev-output
```

Para destruir el entorno: `make tf-dev-destroy CONFIRM=dev`.
