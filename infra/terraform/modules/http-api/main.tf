# HTTP API público para exponer las rutas de pedidos.
resource "aws_apigatewayv2_api" "main" {
  name          = var.name
  protocol_type = "HTTP"
  tags          = var.tags
}

# Integra las rutas HTTP con la Lambda usando el formato proxy v2.
resource "aws_apigatewayv2_integration" "main" {
  api_id                 = aws_apigatewayv2_api.main.id
  integration_type       = "AWS_PROXY"
  integration_method     = "POST"
  integration_uri        = var.lambda_invoke_arn
  payload_format_version = "2.0"
}

# Declara las rutas que delegan solicitudes a la integración Lambda.
resource "aws_apigatewayv2_route" "main" {
  for_each = var.routes

  api_id             = aws_apigatewayv2_api.main.id
  route_key          = each.value
  authorization_type = "NONE"
  target             = "integrations/${aws_apigatewayv2_integration.main.id}"
}

# Stage con despliegue automático y límites de throttling base.
resource "aws_apigatewayv2_stage" "main" {
  api_id      = aws_apigatewayv2_api.main.id
  name        = var.stage_name
  auto_deploy = true
  tags        = var.tags

  default_route_settings {
    throttling_rate_limit  = var.throttle_rate_limit
    throttling_burst_limit = var.throttle_burst_limit
  }
}

# Permite a API Gateway invocar Lambda solo desde cada ruta configurada.
resource "aws_lambda_permission" "main" {
  for_each = var.routes

  action        = "lambda:InvokeFunction"
  function_name = var.lambda_function_arn
  principal     = "apigateway.amazonaws.com"
  source_arn = format(
    "%s/%s/%s/%s",
    aws_apigatewayv2_api.main.execution_arn,
    var.stage_name,
    split(" ", each.value)[0],
    replace(
      trimprefix(split(" ", each.value)[1], "/"),
      "/\\{[^}]+\\}/",
      "*"
    )
  )
}
