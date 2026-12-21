output "api_id" {
  description = "ID del HTTP API."
  value       = aws_apigatewayv2_api.main.id
}

output "api_endpoint" {
  description = "URL base del HTTP API."
  value       = aws_apigatewayv2_api.main.api_endpoint
}

output "stage_name" {
  description = "Nombre del stage desplegado."
  value       = aws_apigatewayv2_stage.main.name
}

output "execution_arn" {
  description = "ARN de ejecución del HTTP API."
  value       = aws_apigatewayv2_api.main.execution_arn
}

output "stage_invoke_url" {
  description = "URL completa para invocar el stage."
  value       = aws_apigatewayv2_stage.main.invoke_url
}
