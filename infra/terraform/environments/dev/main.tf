# Recursos base de la aplicación en dev.

# Grupo de recursos del entorno, resuelto dinámicamente por las etiquetas comunes.
resource "aws_resourcegroups_group" "orders" {
  name        = "${var.project_name}-resources-${var.environment}"
  description = "AWS resources for ${var.project_name} in ${var.environment}"
  tags        = local.common_tags

  resource_query {
    type = "TAG_FILTERS_1_0"
    query = jsonencode({
      ResourceTypeFilters = ["AWS::AllSupported"]
      TagFilters = [
        {
          Key    = "Project"
          Values = [var.project_name]
        },
        {
          Key    = "Environment"
          Values = [var.environment]
        }
      ]
    })
  }
}

# TTL se habilitó en F2; Streams se habilita en F3 para consumir el outbox.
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
  stream_enabled                 = true
  stream_view_type               = "NEW_AND_OLD_IMAGES"
  ttl_enabled                    = true
  ttl_attribute_name             = "expiresAt"
  point_in_time_recovery_enabled = false
  tags                           = local.common_tags
}

# Bus de dominio con la regla de auditoría que envía todos los eventos a CloudWatch Logs.
module "orders_eventbridge" {
  source = "../../modules/eventbridge"

  name        = "${var.project_name}-bus-${var.environment}"
  description = "Bus clásico de EventBridge para los eventos de ${var.project_name} en ${var.environment}"
  rules = {
    (local.audit_rule_name) = {
      description   = "Envía todos los eventos de dominio a CloudWatch Logs para auditoría"
      event_pattern = jsonencode({ source = ["com.orders.service"] })
    }
  }
  targets = {
    (local.audit_target_id) = {
      rule_name = local.audit_rule_name
      arn       = aws_cloudwatch_log_group.eventbridge_audit.arn
    }
  }
  tags = local.common_tags
}

# Lambda, rol de ejecución y log group de orders-api creados juntos como una unidad.
module "orders_api" {
  source = "../../modules/lambda"

  function_name      = local.orders_api_function_name
  dynamodb_table_arn = module.orders_table.table_arn
  package_path       = "${path.root}/../../../../build/orders-api.zip"
  runtime            = "provided.al2023"
  architecture       = "arm64"
  handler            = "bootstrap"
  environment_variables = {
    ENVIRONMENT = var.environment
    TABLE_NAME  = module.orders_table.table_name
  }
  log_retention_days = 7
  tags               = local.common_tags
}

# Lambda outbox-publisher: rol propio con permisos de Streams, UpdateItem en la tabla,
# PutEvents en el bus y logs.
module "outbox_publisher" {
  source = "../../modules/lambda"

  function_name       = local.outbox_publisher_function_name
  dynamodb_table_arn  = module.orders_table.table_arn
  dynamodb_actions    = ["dynamodb:UpdateItem"]
  dynamodb_stream_arn = module.orders_table.stream_arn
  event_bus_arn       = module.orders_eventbridge.bus_arn
  package_path        = "${path.root}/../../../../build/outbox-publisher.zip"
  runtime             = "provided.al2023"
  architecture        = "arm64"
  handler             = "bootstrap"
  environment_variables = {
    ENVIRONMENT    = var.environment
    TABLE_NAME     = module.orders_table.table_name
    EVENT_BUS_NAME = module.orders_eventbridge.bus_name
  }
  log_retention_days = 7
  tags               = local.common_tags
}

# ESM de DynamoDB Streams: Lambda hace polling del stream y reintenta solo los registros fallidos.
resource "aws_lambda_event_source_mapping" "outbox_publisher" {
  event_source_arn        = module.orders_table.stream_arn
  function_name           = module.outbox_publisher.function_name
  starting_position       = "TRIM_HORIZON"
  function_response_types = ["ReportBatchItemFailures"]
}

# HTTP API público en F1; cada ruta usa orders-api-dev y tiene permiso de invocación acotado.
module "orders_http_api" {
  source = "../../modules/http-api"

  name                 = local.orders_api_function_name
  stage_name           = var.environment
  lambda_function_arn  = module.orders_api.function_arn
  lambda_invoke_arn    = module.orders_api.invoke_arn
  routes               = toset(["POST /orders", "GET /orders/{orderId}"])
  throttle_rate_limit  = 10
  throttle_burst_limit = 20
  tags                 = local.common_tags
}
