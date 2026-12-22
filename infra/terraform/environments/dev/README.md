# Entorno `dev` — Terraform

Root module de la aplicación para el entorno de desarrollo.

## Estado actual

La tabla DynamoDB single-table `orders-dev` está declarada mediante el módulo `modules/dynamodb` (Fase 1, punto 8). Todavía no se ha aplicado; la Lambda, el rol IAM y el HTTP API se agregarán en los puntos siguientes.

Configuración declarada para la tabla:

- Capacidad on-demand (`PAY_PER_REQUEST`), claves string `PK` y `SK`.
- Cifrado en reposo activado con clave administrada por AWS; no se configura una CMK.
- Protección contra borrado desactivada para el entorno de práctica.
- Streams, TTL y PITR deshabilitados en Fase 1.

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

La tabla se instancia con `project_name` y `environment` (`orders` + `dev`), por lo que su nombre resulta `orders-dev`. Sus outputs `orders_table_name` y `orders_table_arn` estarán disponibles tras el `apply`.

## Uso (lo ejecuta el usuario)

```bash
make tf-dev-init
make tf-dev-plan
make tf-dev-apply
make tf-dev-output
```

Para destruir el entorno: `make tf-dev-destroy CONFIRM=dev`.
