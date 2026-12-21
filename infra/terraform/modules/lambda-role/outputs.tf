output "role_name" {
  description = "Nombre del rol de ejecución de la Lambda."
  value       = aws_iam_role.main.name
}

output "role_arn" {
  description = "ARN del rol de ejecución de la Lambda."
  value       = aws_iam_role.main.arn
}

output "role_id" {
  description = "ID del rol de ejecución de la Lambda."
  value       = aws_iam_role.main.id
}
