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
