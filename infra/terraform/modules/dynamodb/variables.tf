variable "name" {
  description = "Nombre único de la tabla DynamoDB."
  type        = string

  validation {
    condition     = length(var.name) > 0
    error_message = "name no puede estar vacío."
  }
}

variable "billing_mode" {
  description = "Modo de facturación de la tabla."
  type        = string
  default     = "PAY_PER_REQUEST"

  validation {
    condition     = contains(["PAY_PER_REQUEST", "PROVISIONED"], var.billing_mode)
    error_message = "billing_mode debe ser PAY_PER_REQUEST o PROVISIONED."
  }
}

variable "hash_key" {
  description = "Atributo usado como clave de partición."
  type        = string
  default     = "PK"
}

variable "range_key" {
  description = "Atributo usado como clave de ordenamiento."
  type        = string
  default     = "SK"
}

variable "attributes" {
  description = "Definición de atributos usados por las claves de la tabla."
  type = list(object({
    name = string
    type = string
  }))
  default = [
    {
      name = "PK"
      type = "S"
    },
    {
      name = "SK"
      type = "S"
    }
  ]
}

variable "deletion_protection_enabled" {
  description = "Habilita la protección contra eliminación de la tabla."
  type        = bool
  default     = false
}

variable "server_side_encryption_enabled" {
  description = "Habilita el bloque de cifrado administrado por el módulo."
  type        = bool
  default     = false
}

variable "kms_key_arn" {
  description = "ARN de una CMK opcional. Cuando se omite, AWS usa una clave administrada por AWS."
  type        = string
  default     = null
}

variable "stream_enabled" {
  description = "Habilita DynamoDB Streams."
  type        = bool
  default     = false
}

variable "stream_view_type" {
  description = "Tipo de vista de registros de DynamoDB Streams."
  type        = string
  default     = null

  validation {
    condition = var.stream_view_type == null || contains([
      "KEYS_ONLY",
      "NEW_IMAGE",
      "OLD_IMAGE",
      "NEW_AND_OLD_IMAGES"
    ], var.stream_view_type)
    error_message = "stream_view_type debe ser KEYS_ONLY, NEW_IMAGE, OLD_IMAGE o NEW_AND_OLD_IMAGES."
  }
}

variable "ttl_enabled" {
  description = "Habilita TTL en la tabla."
  type        = bool
  default     = false
}

variable "ttl_attribute_name" {
  description = "Nombre del atributo usado por TTL."
  type        = string
  default     = null
}

variable "point_in_time_recovery_enabled" {
  description = "Habilita recuperación point-in-time."
  type        = bool
  default     = false
}

variable "table_class" {
  description = "Clase de almacenamiento de DynamoDB."
  type        = string
  default     = "STANDARD"

  validation {
    condition     = contains(["STANDARD", "STANDARD_INFREQUENT_ACCESS"], var.table_class)
    error_message = "table_class debe ser STANDARD o STANDARD_INFREQUENT_ACCESS."
  }
}

variable "tags" {
  description = "Etiquetas adicionales para la tabla."
  type        = map(string)
  default     = {}
}
