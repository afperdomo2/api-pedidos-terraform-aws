variable "aws_region" {
  description = "Región de AWS para el stack de bootstrap y el bucket de estado remoto."
  type        = string
  default     = "us-east-2"

  validation {
    condition     = can(regex("^[a-z]{2}(-[a-z]+)+-[0-9]+$", var.aws_region))
    error_message = "aws_region debe ser un código de región de AWS válido, por ejemplo us-east-2."
  }
}

variable "project_name" {
  description = "Nombre corto del proyecto usado en etiquetas y nombres de recursos."
  type        = string
  default     = "orders"

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{1,20}$", var.project_name))
    error_message = "project_name debe tener entre 2 y 21 caracteres, comenzar con una letra minúscula y contener solo letras minúsculas, dígitos o guiones."
  }
}

variable "allowed_account_ids" {
  description = "IDs de cuentas de AWS permitidas para este stack; evita usar credenciales de la cuenta equivocada."
  type        = list(string)

  validation {
    condition = length(var.allowed_account_ids) > 0 && alltrue([
      for account_id in var.allowed_account_ids : can(regex("^[0-9]{12}$", account_id))
    ])
    error_message = "allowed_account_ids debe contener al menos un ID de cuenta de AWS de 12 dígitos."
  }
}

variable "state_bucket_name" {
  description = "Nombre global único del bucket S3 para el state remoto de Terraform."
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$", var.state_bucket_name))
    error_message = "state_bucket_name debe ser un nombre válido de bucket S3 (3-63 caracteres, minúsculas, dígitos, puntos o guiones)."
  }
}

variable "budget_limit_usd" {
  description = "Límite mensual del presupuesto de AWS en USD."
  type        = number
  default     = 10

  validation {
    condition     = var.budget_limit_usd > 0
    error_message = "budget_limit_usd debe ser mayor que 0."
  }
}

variable "budget_alert_email" {
  description = "Email que recibe las alertas del presupuesto mensual de AWS Budgets."
  type        = string

  validation {
    condition     = can(regex("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$", var.budget_alert_email))
    error_message = "budget_alert_email debe ser una dirección de email válida."
  }
}
