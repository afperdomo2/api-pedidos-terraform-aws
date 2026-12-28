# Entorno `dev` — Terraform

Root module de la aplicación para el entorno de desarrollo.

## Estado actual

El grupo de recursos AWS `orders-resources-dev` consulta recursos compatibles en esta región que tengan las etiquetas `Project=orders` y `Environment=dev`. La membresía se determina por esas etiquetas; el grupo no crea ni modifica los recursos miembro.

La tabla DynamoDB single-table `orders-dev`, la Lambda `orders-api-dev` y el HTTP API se administran mediante módulos reutilizables y ya están aplicados en AWS. El módulo `lambda` crea juntos la función, su rol IAM propio y su log group. El módulo `http-api` conecta las rutas públicas del stage `dev` con esa Lambda.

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

Configuración declarada para el HTTP API:

- Integración `AWS_PROXY` con payload format `2.0`.
- Rutas públicas `POST /orders` y `GET /orders/{orderId}`.
- Stage `dev` con despliegue automático y throttling de 10 solicitudes por segundo / burst 20.
- `aws_lambda_permission` permite invocar la función solo desde el API, stage, método y ruta correspondientes. El parámetro `{orderId}` se convierte en wildcard en el ARN de origen.

Flujo de solicitudes:

```text
Cliente
  │ HTTPS
  ▼
API Gateway HTTP API (stage dev)
  │ permiso aws_lambda_permission
  ▼
Lambda orders-api-dev
  │ rol de ejecución
  ├──► DynamoDB orders-dev
  └──► CloudWatch Logs
```

## Backend remoto

- El bucket lo crea el root module `infra/terraform/bootstrap/state`; su nombre real se configura localmente y no se versiona.
- Key: `dev/terraform.tfstate`.
- `encrypt = true` y `use_lockfile = true` (bloqueo nativo de S3, sin tabla DynamoDB).
- El bucket debe existir antes de ejecutar `terraform init` en este directorio: primero se aplica el bootstrap.
- `backend.local.hcl` está ignorado por Git porque contiene el nombre real del bucket. Créalo desde el ejemplo y reemplaza el placeholder localmente:

```bash
make tf-dev-backend-config
```

## Variables

`terraform.tfvars` está ignorado por Git. Se versiona solo `terraform.tfvars.example`:

```bash
make tf-dev-tfvars
```

Reemplaza el placeholder `<AWS_ACCOUNT_ID>` por el account ID real si todavía no existe el archivo local.

La tabla se instancia con `project_name` y `environment` (`orders` + `dev`), por lo que su nombre resulta `orders-dev`. Sus outputs `orders_table_name` y `orders_table_arn`, el nombre del grupo (`orders_resource_group_name`), junto con los outputs de Lambda (`orders_api_function_name`, `orders_api_function_arn`, `orders_api_role_arn`, `orders_api_log_group_name`) y del HTTP API (`orders_http_api_id`, `orders_http_api_endpoint`, `orders_http_api_stage_name`, `orders_http_api_stage_invoke_url`), están disponibles después del `apply`. Obtén la URL actual del stage con:

```bash
terraform -chdir=infra/terraform/environments/dev output -raw orders_http_api_stage_invoke_url
```

## Uso (lo ejecuta el usuario)

```bash
make tf-dev-backend-config
make tf-dev-init
make tf-dev-plan
make tf-dev-apply
make tf-dev-output
```

Para destruir el entorno: `make tf-dev-destroy CONFIRM=dev`.
