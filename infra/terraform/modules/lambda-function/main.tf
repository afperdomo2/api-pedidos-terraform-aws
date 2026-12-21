# Log group propio de la función con retención configurable.
resource "aws_cloudwatch_log_group" "main" {
  name              = "/aws/lambda/${var.function_name}"
  retention_in_days = var.log_retention_days
  tags              = var.tags
}

# Función Go empaquetada como ZIP, con arquitectura y runtime configurables.
resource "aws_lambda_function" "main" {
  function_name                  = var.function_name
  role                           = var.role_arn
  filename                       = var.package_path
  source_code_hash               = filebase64sha256(var.package_path)
  package_type                   = "Zip"
  runtime                        = var.runtime
  handler                        = var.handler
  architectures                  = [var.architecture]
  timeout                        = var.timeout
  memory_size                    = var.memory_size
  reserved_concurrent_executions = var.reserved_concurrent_executions
  tags                           = var.tags

  dynamic "environment" {
    for_each = length(var.environment_variables) > 0 ? [1] : []

    content {
      variables = var.environment_variables
    }
  }

  logging_config {
    log_format = "JSON"
    log_group  = aws_cloudwatch_log_group.main.name
  }

  depends_on = [aws_cloudwatch_log_group.main]
}
