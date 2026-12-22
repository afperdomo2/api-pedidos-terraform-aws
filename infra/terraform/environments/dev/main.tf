# Recursos base de la aplicación en dev.

# Obtiene datos de la cuenta y partición para construir el ARN del log group sin un ciclo entre módulos.
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}

# Tabla single-table de pedidos; TTL y Streams se habilitarán en fases posteriores.
module "orders_table" {
  source = "../../modules/dynamodb"

  name         = local.name_prefix
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "PK"
  range_key    = "SK"
  attributes = [
    {
      name = "PK"
      type = "S"
    },
    {
      name = "SK"
      type = "S"
    }
  ]
  deletion_protection_enabled    = false
  server_side_encryption_enabled = true
  stream_enabled                 = false
  ttl_enabled                    = false
  point_in_time_recovery_enabled = false
  tags                           = local.common_tags
}

# Rol propio de orders-api con acceso mínimo a la tabla y a su log group.
module "orders_api_role" {
  source = "../../modules/lambda-role"

  role_name          = local.orders_api_function_name
  dynamodb_table_arn = module.orders_table.table_arn
  log_group_arn      = local.orders_api_log_group_arn
  tags               = local.common_tags
}

# Lambda Go ARM64 para crear y consultar pedidos; el ZIP se genera con make build-lambdas.
module "orders_api" {
  source = "../../modules/lambda-function"

  function_name = local.orders_api_function_name
  role_arn      = module.orders_api_role.role_arn
  package_path  = "${path.root}/../../../../build/orders-api.zip"
  runtime       = "provided.al2023"
  architecture  = "arm64"
  handler       = "bootstrap"
  environment_variables = {
    ENVIRONMENT = var.environment
    TABLE_NAME  = module.orders_table.table_name
  }
  log_retention_days = 7
  tags               = local.common_tags
}
