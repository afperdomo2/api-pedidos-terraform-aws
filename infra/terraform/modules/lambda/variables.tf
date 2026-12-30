variable "function_name" {
  description = "Nombre de la función Lambda y de su rol de ejecución."
  type        = string
}

variable "dynamodb_table_arn" {
  description = "ARN de la tabla DynamoDB a la que tendrá acceso la función."
  type        = string
}

variable "dynamodb_actions" {
  description = "Acciones DynamoDB permitidas sobre la tabla."
  type        = set(string)
  default     = ["dynamodb:GetItem", "dynamodb:PutItem", "dynamodb:Query"]
}

variable "dynamodb_stream_arn" {
  description = "ARN del DynamoDB Stream al que tendrá acceso la función; null si no aplica."
  type        = string
  default     = null
}

variable "dynamodb_stream_actions" {
  description = "Acciones de DynamoDB Streams permitidas sobre el stream."
  type        = set(string)
  default     = ["dynamodb:DescribeStream", "dynamodb:GetRecords", "dynamodb:GetShardIterator", "dynamodb:ListStreams"]
}

variable "event_bus_arn" {
  description = "ARN del event bus de EventBridge al que la función podrá publicar; null si no aplica."
  type        = string
  default     = null
}

variable "event_bus_actions" {
  description = "Acciones de EventBridge permitidas sobre el event bus."
  type        = set(string)
  default     = ["events:PutEvents"]
}

variable "log_actions" {
  description = "Acciones de CloudWatch Logs permitidas sobre el log group propio."
  type        = set(string)
  default     = ["logs:CreateLogStream", "logs:PutLogEvents"]
}

variable "policy_name" {
  description = "Nombre de la política inline de permisos mínimos."
  type        = string
  default     = "least-privilege"
}

variable "package_path" {
  description = "Ruta local al archivo ZIP de despliegue."
  type        = string
}

variable "runtime" {
  description = "Runtime de la función Lambda."
  type        = string
  default     = "provided.al2023"
}

variable "architecture" {
  description = "Arquitectura de la función Lambda."
  type        = string
  default     = "arm64"

  validation {
    condition     = contains(["arm64", "x86_64"], var.architecture)
    error_message = "architecture debe ser arm64 o x86_64."
  }
}

variable "handler" {
  description = "Nombre del ejecutable dentro del ZIP."
  type        = string
  default     = "bootstrap"
}

variable "environment_variables" {
  description = "Variables de entorno de la función Lambda."
  type        = map(string)
  default     = {}
}

variable "log_retention_days" {
  description = "Retención de logs en días."
  type        = number
  default     = 7

  validation {
    condition = contains([
      1, 3, 5, 7, 14, 30, 60, 90, 120, 150, 180, 365, 400, 545, 731, 1096,
      1827, 2192, 2557, 2922, 3288, 3653
    ], var.log_retention_days)
    error_message = "log_retention_days debe usar un valor permitido por CloudWatch Logs."
  }
}

variable "timeout" {
  description = "Timeout de la función en segundos."
  type        = number
  default     = 10

  validation {
    condition     = var.timeout > 0 && var.timeout <= 900
    error_message = "timeout debe estar entre 1 y 900 segundos."
  }
}

variable "memory_size" {
  description = "Memoria asignada a la función en MB."
  type        = number
  default     = 128

  validation {
    condition     = var.memory_size >= 128 && var.memory_size <= 10240
    error_message = "memory_size debe estar entre 128 y 10240 MB."
  }
}

variable "reserved_concurrent_executions" {
  description = "Concurrencia reservada; -1 no reserva concurrencia para esta función."
  type        = number
  default     = -1
}

variable "tags" {
  description = "Etiquetas adicionales para los recursos de Lambda."
  type        = map(string)
  default     = {}
}
