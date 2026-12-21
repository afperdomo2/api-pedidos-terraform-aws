variable "role_name" {
  description = "Nombre del rol de ejecución de la Lambda."
  type        = string
}

variable "dynamodb_table_arn" {
  description = "ARN de la tabla DynamoDB a la que tendrá acceso la Lambda."
  type        = string
}

variable "dynamodb_actions" {
  description = "Acciones DynamoDB permitidas sobre la tabla."
  type        = set(string)
  default     = ["dynamodb:GetItem", "dynamodb:PutItem", "dynamodb:Query"]
}

variable "log_group_arn" {
  description = "ARN del log group propio de la Lambda."
  type        = string
}

variable "log_actions" {
  description = "Acciones de logs permitidas sobre el log group propio."
  type        = set(string)
  default     = ["logs:CreateLogStream", "logs:PutLogEvents"]
}

variable "policy_name" {
  description = "Nombre de la política inline del rol."
  type        = string
  default     = "least-privilege"
}

variable "tags" {
  description = "Etiquetas adicionales para el rol."
  type        = map(string)
  default     = {}
}
