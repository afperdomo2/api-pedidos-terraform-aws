output "environment" {
  description = "Entorno de este root module."
  value       = var.environment
}

output "name_prefix" {
  description = "Prefijo estándar para recursos del entorno."
  value       = local.name_prefix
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
