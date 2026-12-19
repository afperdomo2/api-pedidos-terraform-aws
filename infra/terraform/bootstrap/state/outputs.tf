output "state_bucket_name" {
  description = "Nombre del bucket S3 usado para el state remoto de Terraform."
  value       = aws_s3_bucket.tfstate.bucket
}

output "state_bucket_arn" {
  description = "ARN del bucket S3 usado para el state remoto de Terraform."
  value       = aws_s3_bucket.tfstate.arn
}

output "budget_name" {
  description = "Nombre del presupuesto mensual de AWS Budgets."
  value       = aws_budgets_budget.monthly.name
}
