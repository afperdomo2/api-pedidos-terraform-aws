output "environment" {
  description = "Entorno de este root module."
  value       = var.environment
}

output "name_prefix" {
  description = "Prefijo estándar para recursos del entorno."
  value       = local.name_prefix
}

output "orders_resource_group_name" {
  description = "Nombre del grupo de recursos AWS para el entorno dev."
  value       = aws_resourcegroups_group.orders.name
}

output "common_tags" {
  description = "Tags comunes aplicados por default_tags."
  value       = local.common_tags
}

output "orders_table_name" {
  description = "Nombre de la tabla DynamoDB single-table de pedidos."
  value       = module.orders_table.table_name
}

output "orders_table_arn" {
  description = "ARN de la tabla DynamoDB single-table de pedidos."
  value       = module.orders_table.table_arn
}

output "orders_event_bus_name" {
  description = "Nombre del event bus de pedidos."
  value       = module.orders_eventbridge.bus_name
}

output "orders_event_bus_arn" {
  description = "ARN del event bus de pedidos."
  value       = module.orders_eventbridge.bus_arn
}

output "orders_api_function_name" {
  description = "Nombre de la función Lambda de la API de pedidos."
  value       = module.orders_api.function_name
}

output "orders_api_function_arn" {
  description = "ARN de la función Lambda de la API de pedidos."
  value       = module.orders_api.function_arn
}

output "orders_api_role_arn" {
  description = "ARN del rol de ejecución exclusivo de la Lambda de pedidos."
  value       = module.orders_api.role_arn
}

output "orders_api_log_group_name" {
  description = "Nombre del log group de la función Lambda de pedidos."
  value       = module.orders_api.log_group_name
}

output "outbox_publisher_function_name" {
  description = "Nombre de la función Lambda que publica el outbox en EventBridge."
  value       = module.outbox_publisher.function_name
}

output "outbox_publisher_function_arn" {
  description = "ARN de la función Lambda que publica el outbox en EventBridge."
  value       = module.outbox_publisher.function_arn
}

output "outbox_publisher_role_arn" {
  description = "ARN del rol de ejecución exclusivo de outbox-publisher."
  value       = module.outbox_publisher.role_arn
}

output "outbox_publisher_log_group_name" {
  description = "Nombre del log group de la Lambda outbox-publisher."
  value       = module.outbox_publisher.log_group_name
}

output "orders_http_api_id" {
  description = "ID del HTTP API de pedidos."
  value       = module.orders_http_api.api_id
}

output "orders_http_api_endpoint" {
  description = "Endpoint base regional del HTTP API de pedidos."
  value       = module.orders_http_api.api_endpoint
}

output "orders_http_api_stage_name" {
  description = "Stage desplegado del HTTP API de pedidos."
  value       = module.orders_http_api.stage_name
}

output "orders_http_api_stage_invoke_url" {
  description = "URL completa del stage para invocar el HTTP API de pedidos."
  value       = module.orders_http_api.stage_invoke_url
}
