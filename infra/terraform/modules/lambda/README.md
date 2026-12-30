# Módulo Lambda

Crea una función Lambda y los recursos que forman su unidad de ejecución: rol IAM exclusivo, trust policy, permissions policy y log group propio. Los recursos se separan en `iam.tf`, `logs.tf` y `main.tf`, pero se administran como un único módulo.

El módulo es reutilizable y recibe el ARN de una tabla DynamoDB. Los permisos DynamoDB se limitan a esa tabla; los permisos de escritura de logs se limitan al log group que crea el propio módulo. Cada instancia del módulo crea su propio rol. Opcionalmente puede recibir el ARN de un DynamoDB Stream y el ARN de un event bus de EventBridge para agregar statements acotados a esos recursos.

## Recursos

| Recurso | Archivo | Propósito |
|---|---|---|
| `aws_iam_role.main` | `iam.tf` | Rol exclusivo cuyo nombre coincide con la función. |
| `aws_iam_role_policy.main` | `iam.tf` | Política inline con permisos DynamoDB, DynamoDB Streams (opcional), EventBridge (opcional) y CloudWatch Logs limitados por ARN. |
| `aws_cloudwatch_log_group.main` | `logs.tf` | Log group `/aws/lambda/<function_name>` con retención configurable. |
| `aws_lambda_function.main` | `main.tf` | Función empaquetada como ZIP. Espera al log group y la política IAM. |

La trust policy permite `sts:AssumeRole` al servicio `lambda.amazonaws.com`. Por defecto, la permissions policy permite `GetItem`, `PutItem` y `Query` sobre la tabla, y `CreateLogStream`/`PutLogEvents` sobre los streams de su propio log group. Si se definen `dynamodb_stream_arn` y/o `event_bus_arn`, agrega statements con las acciones de Streams (`DescribeStream`, `GetRecords`, `GetShardIterator`, `ListStreams`) o EventBridge (`PutEvents`) sobre esos ARNs exactos.

## Entradas

| Variable | Requerida | Default | Uso |
|---|---:|---|---|
| `function_name` | Sí | — | Nombre de la función y del rol asociado. |
| `dynamodb_table_arn` | Sí | — | Tabla permitida por la política del rol. |
| `dynamodb_actions` | No | `GetItem`, `PutItem`, `Query` | Acciones DynamoDB permitidas sobre esa tabla. |
| `dynamodb_stream_arn` | No | `null` | ARN del stream permitido; si se define, agrega las acciones de Streams. |
| `dynamodb_stream_actions` | No | `DescribeStream`, `GetRecords`, `GetShardIterator`, `ListStreams` | Acciones de DynamoDB Streams permitidas sobre el stream. |
| `event_bus_arn` | No | `null` | ARN del event bus permitido; si se define, agrega las acciones de EventBridge. |
| `event_bus_actions` | No | `events:PutEvents` | Acciones de EventBridge permitidas sobre el bus. |
| `log_actions` | No | `CreateLogStream`, `PutLogEvents` | Acciones de logs permitidas sobre el log group propio. |
| `policy_name` | No | `least-privilege` | Nombre de la política inline. |
| `package_path` | Sí | — | Ruta al ZIP de despliegue. |
| `runtime` | No | `provided.al2023` | Runtime de Lambda. |
| `architecture` | No | `arm64` | Arquitectura (`arm64` o `x86_64`). |
| `handler` | No | `bootstrap` | Ejecutable dentro del ZIP. |
| `environment_variables` | No | `{}` | Variables de entorno de la función. |
| `log_retention_days` | No | `7` | Retención del log group. |
| `timeout` | No | `10` | Timeout en segundos. |
| `memory_size` | No | `128` | Memoria en MB. |
| `reserved_concurrent_executions` | No | `-1` | Concurrencia reservada; `-1` no reserva concurrencia. |
| `tags` | No | `{}` | Etiquetas adicionales. |

## Outputs

- `function_name`, `function_arn`, `invoke_arn`: datos de la función.
- `role_name`, `role_arn`: datos del rol exclusivo.
- `log_group_name`, `log_group_arn`: datos del log group.

## Uso desde `environments/dev`

```hcl
module "orders_api" {
  source = "../../modules/lambda"

  function_name      = "${var.project_name}-api-${var.environment}"
  dynamodb_table_arn = module.orders_table.table_arn
  package_path       = "${path.root}/../../../../build/orders-api.zip"
  environment_variables = {
    ENVIRONMENT = var.environment
    TABLE_NAME  = module.orders_table.table_name
  }
  log_retention_days = 7
  tags               = local.common_tags
}
```

Para `outbox-publisher` se restringe DynamoDB a `UpdateItem`, se agregan Streams y EventBridge, y se pasan las variables `ENVIRONMENT`, `TABLE_NAME` y `EVENT_BUS_NAME`:

```hcl
module "outbox_publisher" {
  source = "../../modules/lambda"

  function_name       = "outbox-publisher-${var.environment}"
  dynamodb_table_arn  = module.orders_table.table_arn
  dynamodb_actions    = ["dynamodb:UpdateItem"]
  dynamodb_stream_arn = module.orders_table.stream_arn
  event_bus_arn       = module.orders_eventbridge.bus_arn
  package_path        = "${path.root}/../../../../build/outbox-publisher.zip"
  environment_variables = {
    ENVIRONMENT    = var.environment
    TABLE_NAME     = module.orders_table.table_name
    EVENT_BUS_NAME = module.orders_eventbridge.bus_name
  }
  log_retention_days = 7
  tags               = local.common_tags
}
```

Construye el ZIP antes de planificar/aplicar, por ejemplo con `make build-lambdas`. El archivo ZIP es un artefacto local generado y no debe versionarse. Este módulo todavía no está aplicado en AWS.
