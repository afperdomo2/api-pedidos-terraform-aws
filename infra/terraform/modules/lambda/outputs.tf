output "function_name" {
  description = "Nombre de la función Lambda."
  value       = aws_lambda_function.main.function_name
}

output "function_arn" {
  description = "ARN de la función Lambda."
  value       = aws_lambda_function.main.arn
}

output "invoke_arn" {
  description = "ARN usado para integrar la Lambda con API Gateway."
  value       = aws_lambda_function.main.invoke_arn
}

output "role_name" {
  description = "Nombre del rol exclusivo de ejecución de esta Lambda."
  value       = aws_iam_role.main.name
}

output "role_arn" {
  description = "ARN del rol de ejecución de esta Lambda."
  value       = aws_iam_role.main.arn
}

output "log_group_name" {
  description = "Nombre del log group de la Lambda."
  value       = aws_cloudwatch_log_group.main.name
}

output "log_group_arn" {
  description = "ARN del log group de la Lambda."
  value       = aws_cloudwatch_log_group.main.arn
}
