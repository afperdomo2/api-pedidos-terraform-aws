variable "aws_region" {
  description = "Región de AWS para el entorno."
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

variable "environment" {
  description = "Nombre del entorno de despliegue."
  type        = string

  validation {
    condition     = contains(["dev", "prod"], var.environment)
    error_message = "environment debe ser dev o prod."
  }
}

variable "allowed_account_ids" {
  description = "IDs de cuentas de AWS permitidas para este entorno; evita usar credenciales de la cuenta equivocada."
  type        = list(string)

  validation {
    condition = length(var.allowed_account_ids) > 0 && alltrue([
      for account_id in var.allowed_account_ids : can(regex("^[0-9]{12}$", account_id))
    ])
    error_message = "allowed_account_ids debe contener al menos un ID de cuenta de AWS de 12 dígitos."
  }
}
