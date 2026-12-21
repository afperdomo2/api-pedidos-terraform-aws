variable "name" {
  description = "Nombre del HTTP API."
  type        = string
}

variable "stage_name" {
  description = "Nombre del stage del HTTP API."
  type        = string
}

variable "lambda_function_name" {
  description = "Nombre de la función Lambda a invocar."
  type        = string
}

variable "lambda_function_arn" {
  description = "ARN de la función Lambda a invocar."
  type        = string
}

variable "lambda_invoke_arn" {
  description = "ARN de integración usado para invocar la Lambda."
  type        = string
}

variable "routes" {
  description = "Lista de claves de ruta en formato \"METHOD /path\"."
  type        = set(string)
  default     = ["POST /orders", "GET /orders/{orderId}"]

  validation {
    condition = alltrue([
      for route in var.routes : can(regex("^[A-Z]+ /[^ ]*$", route))
    ])
    error_message = "Cada ruta debe usar el formato \"METHOD /path\", por ejemplo \"POST /orders\"."
  }
}

variable "throttle_rate_limit" {
  description = "Límite sostenido de solicitudes por segundo."
  type        = number
  default     = 10

  validation {
    condition     = var.throttle_rate_limit > 0
    error_message = "throttle_rate_limit debe ser mayor que cero."
  }
}

variable "throttle_burst_limit" {
  description = "Límite de ráfaga de solicitudes."
  type        = number
  default     = 20

  validation {
    condition     = var.throttle_burst_limit > 0
    error_message = "throttle_burst_limit debe ser mayor que cero."
  }
}

variable "tags" {
  description = "Etiquetas adicionales para los recursos del HTTP API."
  type        = map(string)
  default     = {}
}
