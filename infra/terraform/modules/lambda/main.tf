# Función ZIP que depende de su rol, permisos IAM y log group.
resource "aws_lambda_function" "main" {
  function_name                  = var.function_name
  role                           = aws_iam_role.main.arn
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

  depends_on = [
    aws_cloudwatch_log_group.main,
    aws_iam_role_policy.main
  ]
}
