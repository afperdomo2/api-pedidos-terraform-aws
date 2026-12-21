# Módulo de rol IAM para Lambda

Crea un rol de ejecución propio para una Lambda y limita su política inline a una tabla DynamoDB y al log group de esa función.

El módulo es reutilizable y todavía no está conectado al root module `dev`; esa integración se hace al implementar los recursos de Fase 1.

## Recursos y permisos

| Elemento | Propósito |
|---|---|
| `data.aws_iam_policy_document.assume_role` | Trust policy que permite a `lambda.amazonaws.com` asumir el rol. |
| `data.aws_iam_policy_document.permissions` | Permissions policy con acciones acotadas a los ARNs recibidos. |
| `aws_iam_role.main` | Rol de ejecución de la función. |
| `aws_iam_role_policy.main` | Política inline adjunta al rol. |

Por defecto, DynamoDB permite `GetItem`, `PutItem` y `Query` solo sobre la tabla indicada. CloudWatch Logs permite `CreateLogStream` y `PutLogEvents` solo sobre el log group indicado y sus streams. Las acciones se pueden adaptar desde el root module según las necesidades de cada Lambda.

## Entradas

| Variable | Requerida | Default | Uso |
|---|---:|---|---|
| `role_name` | Sí | — | Nombre del rol de ejecución. |
| `dynamodb_table_arn` | Sí | — | ARN de la tabla permitida. |
| `dynamodb_actions` | No | `GetItem`, `PutItem`, `Query` | Acciones DynamoDB permitidas sobre esa tabla. |
| `log_group_arn` | Sí | — | ARN del log group propio de la Lambda. |
| `log_actions` | No | `CreateLogStream`, `PutLogEvents` | Acciones de logs permitidas sobre ese grupo. |
| `policy_name` | No | `least-privilege` | Nombre de la política inline. |
| `tags` | No | `{}` | Etiquetas adicionales. |

## Outputs

- `role_name`: nombre del rol.
- `role_arn`: ARN para configurar la Lambda.
- `role_id`: ID del rol.

## Uso desde un root module

```hcl
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}

locals {
  orders_api_log_group_arn = "arn:${data.aws_partition.current.partition}:logs:${var.aws_region}:${data.aws_caller_identity.current.account_id}:log-group:/aws/lambda/orders-api-dev"
}

module "orders_api_role" {
  source = "../../modules/lambda-role"

  role_name          = "orders-api-dev"
  dynamodb_table_arn = module.orders_table.table_arn
  log_group_arn       = local.orders_api_log_group_arn
  tags                = local.common_tags
}
```

Se calcula el ARN del log group a partir del nombre conocido, la región y la cuenta para evitar una dependencia circular: la Lambda necesita el ARN del rol, mientras que la política del rol necesita el ARN del log group que crea el módulo Lambda.

En Fase 1, este rol no necesita políticas administradas amplias ni `iam:PassRole`. La función Lambda lo asume mediante la trust policy; API Gateway invoca la función mediante un permiso resource-based separado.
