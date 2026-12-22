locals {
  common_tags = {
    App         = var.project_name
    Environment = var.environment
    ManagedBy   = "terraform"
    Project     = var.project_name
  }

  name_prefix              = "${var.project_name}-${var.environment}"
  orders_api_function_name = "${var.project_name}-api-${var.environment}"
  orders_api_log_group_arn = "arn:${data.aws_partition.current.partition}:logs:${var.aws_region}:${data.aws_caller_identity.current.account_id}:log-group:/aws/lambda/${local.orders_api_function_name}"
}
