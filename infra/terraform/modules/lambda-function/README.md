# Módulo de función Lambda

Crea una función Lambda empaquetada como ZIP y su log group propio de CloudWatch Logs. La función recibe el ARN del rol de ejecución como entrada; el rol se administra separadamente con el módulo `lambda-role`.

El módulo todavía no está conectado al root module `dev`; esa integración corresponde al punto 9 de la Fase 1.

## Recursos

| Recurso | Propósito |
|---|---|
| `aws_cloudwatch_log_group.main` | Log group `/aws/lambda/<function_name>` con retención configurable. |
| `aws_lambda_function.main` | Función que ejecuta el ZIP, con runtime, arquitectura, memoria y timeout configurables. |

El hash del ZIP se calcula con `filebase64sha256` para detectar cambios del artefacto. El formato de logs de Lambda se configura como JSON. Las variables de entorno se agregan solo cuando el mapa recibido no está vacío.

## Entradas

| Variable | Requerida | Default | Uso |
|---|---:|---|---|
| `function_name` | Sí | — | Nombre de la función y del log group. |
| `role_arn` | Sí | — | ARN del rol de ejecución. |
| `package_path` | Sí | — | Ruta al ZIP de despliegue. |
| `runtime` | No | `provided.al2023` | Runtime administrado por Lambda. |
| `architecture` | No | `arm64` | Arquitectura del binario (`arm64` o `x86_64`). |
| `handler` | No | `bootstrap` | Ejecutable dentro del ZIP. |
| `environment_variables` | No | `{}` | Configuración de la función; orders-api usará `TABLE_NAME` y `ENVIRONMENT`. |
| `log_retention_days` | No | `7` | Retención del log group. |
| `timeout` | No | `10` | Timeout en segundos. |
| `memory_size` | No | `128` | Memoria en MB. |
| `reserved_concurrent_executions` | No | `-1` | Concurrencia reservada; `-1` deja el límite sin reserva explícita. |
| `tags` | No | `{}` | Etiquetas adicionales. |

## Outputs

- `function_name`: nombre de la función.
- `function_arn`: ARN de la función.
- `invoke_arn`: ARN para la integración de API Gateway.
- `log_group_name`: nombre del log group.
- `log_group_arn`: ARN del log group, usado para limitar permisos IAM.

## Uso desde un root module

```hcl
module "orders_api" {
  source = "../../modules/lambda-function"

  function_name       = "orders-api-dev"
  role_arn            = module.orders_api_role.role_arn
  package_path        = "${path.root}/../../../../build/orders-api.zip"
  environment_variables = {
    TABLE_NAME   = module.orders_table.table_name
    ENVIRONMENT  = var.environment
  }
  log_retention_days = 7
  tags              = local.common_tags
}
```

Construye el ZIP antes de planificar/aplicar, por ejemplo con `make build-lambdas`. El archivo ZIP es un artefacto local generado y no debe versionarse.
