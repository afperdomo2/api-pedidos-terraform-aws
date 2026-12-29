output "bus_name" {
  description = "Nombre del event bus creado."
  value       = aws_cloudwatch_event_bus.main.name
}

output "bus_arn" {
  description = "ARN del event bus creado."
  value       = aws_cloudwatch_event_bus.main.arn
}

output "rule_arns" {
  description = "ARN de cada regla, indexado por su nombre."
  value       = { for name, rule in aws_cloudwatch_event_rule.main : name => rule.arn }
}
