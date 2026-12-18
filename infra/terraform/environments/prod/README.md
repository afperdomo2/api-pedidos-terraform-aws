# Entorno `prod` — Terraform

Root module de la aplicación para el entorno de producción.

## Estado actual

Esqueleto base sin recursos de aplicación todavía. Los recursos (DynamoDB, Lambdas, HTTP API, EventBridge, SQS, Step Functions, Cognito y observabilidad) se agregan en fases posteriores.

## Backend remoto

- Bucket: `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2` (lo crea el root module `infra/terraform/bootstrap/state`).
- Key: `prod/terraform.tfstate`.
- `encrypt = true` y `use_lockfile = true` (bloqueo nativo de S3, sin tabla DynamoDB).
- El bucket debe existir antes de ejecutar `terraform init` en este directorio: primero se aplica el bootstrap.

## Variables

`terraform.tfvars` está ignorado por Git. Se versiona solo `terraform.tfvars.example`:

```bash
make tf-prod-tfvars
```

Reemplaza el placeholder `<AWS_ACCOUNT_ID>` por el account ID real si todavía no existe el archivo local.

## Uso (lo ejecuta el usuario)

```bash
make tf-prod-init
make tf-prod-plan
make tf-prod-apply
make tf-prod-output
```

Para destruir el entorno: `make tf-prod-destroy CONFIRM=prod`.
