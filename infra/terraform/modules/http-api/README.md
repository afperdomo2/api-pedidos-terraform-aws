# Módulo HTTP API

Crea un API Gateway HTTP API que envía sus rutas a una función Lambda mediante integración proxy. Todas las rutas declaradas en `routes` comparten la misma integración Lambda.

El módulo está conectado al root module `dev` para exponer la API de pedidos en el stage `dev`. En F1 las rutas son públicas; el JWT authorizer se incorporará en F6.

## Recursos

| Recurso | Propósito |
|---|---|
| `aws_apigatewayv2_api.main` | HTTP API regional. |
| `aws_apigatewayv2_integration.main` | Integración `AWS_PROXY` con payload format `2.0`. |
| `aws_apigatewayv2_route.main` | Una ruta por cada clave de `var.routes`. |
| `aws_apigatewayv2_stage.main` | Stage con despliegue automático y throttling. |
| `aws_lambda_permission.main` | Permiso para que API Gateway invoque Lambda desde cada ruta configurada. |

Las rutas usan el formato `"METHOD /path"`, por ejemplo `"POST /orders"`. El permiso de invocación se limita al API, stage, método y ruta; los parámetros de ruta como `{orderId}` se convierten en wildcard en el ARN de origen.

## Entradas

| Variable | Requerida | Default | Uso |
|---|---:|---|---|
| `name` | Sí | — | Nombre del HTTP API. |
| `stage_name` | Sí | — | Nombre del stage, por ejemplo `dev`. |
| `lambda_function_arn` | Sí | — | ARN de la función para el permiso de invocación. |
| `lambda_invoke_arn` | Sí | — | ARN de integración proxy de la Lambda. |
| `routes` | No | `POST /orders`, `GET /orders/{orderId}` | Rutas que usan la integración. |
| `throttle_rate_limit` | No | `10` | Límite sostenido de solicitudes por segundo. |
| `throttle_burst_limit` | No | `20` | Límite de ráfaga. |
| `tags` | No | `{}` | Etiquetas adicionales. |

## Outputs

- `api_id`: ID del API.
- `api_endpoint`: endpoint base del API.
- `stage_name`: nombre del stage.
- `execution_arn`: ARN de ejecución del API.
- `stage_invoke_url`: URL completa del stage.

## Uso desde un root module

```hcl
module "orders_http_api" {
  source = "../../modules/http-api"

  name                = "orders-api-dev"
  stage_name          = "dev"
  lambda_function_arn = module.orders_api.function_arn
  lambda_invoke_arn   = module.orders_api.invoke_arn
  routes = [
    "POST /orders",
    "GET /orders/{orderId}"
  ]
  throttle_rate_limit  = 10
  throttle_burst_limit = 20
  tags                 = local.common_tags
}
```

En F1, las rutas son públicas en `dev`; la autenticación JWT se incorpora en Fase 6. El módulo no crea access logs de API Gateway.
