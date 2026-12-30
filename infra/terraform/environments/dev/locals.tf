locals {
  common_tags = {
    App         = var.project_name
    Environment = var.environment
    ManagedBy   = "terraform"
    Project     = var.project_name
  }

  name_prefix                    = "${var.project_name}-${var.environment}"
  orders_api_function_name       = "${var.project_name}-api-${var.environment}"
  outbox_publisher_function_name = "outbox-publisher-${var.environment}"
}
