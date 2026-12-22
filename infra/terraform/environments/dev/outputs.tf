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
