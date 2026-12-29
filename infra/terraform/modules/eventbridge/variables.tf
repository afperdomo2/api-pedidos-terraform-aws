variable "name" {
  description = "Nombre del event bus."
  type        = string
}

variable "description" {
  description = "Descripción del event bus."
  type        = string
  default     = null
}

variable "rules" {
  description = "Reglas del bus, indexadas por nombre; event_pattern debe ser JSON válido."
  type = map(object({
    description   = string
    event_pattern = string
    state         = optional(string, "ENABLED")
  }))
  default = {}

  validation {
    condition = alltrue([
      for rule in values(var.rules) :
      contains(["ENABLED", "DISABLED"], rule.state) && can(keys(jsondecode(rule.event_pattern)))
    ])
    error_message = "Cada regla debe tener un patrón JSON tipo objeto y state ENABLED o DISABLED."
  }
}

variable "targets" {
  description = "Targets indexados por target_id y asociados con una regla existente."
  type = map(object({
    rule_name = string
    arn       = string
    role_arn  = optional(string)
    input     = optional(string)
  }))
  default = {}

  validation {
    condition = alltrue([
      for target in values(var.targets) :
      contains(keys(var.rules), target.rule_name) &&
      (target.input == null || can(jsondecode(target.input)))
    ])
    error_message = "Cada target debe referenciar una regla definida; input, si se provee, debe ser JSON válido."
  }
}

variable "tags" {
  description = "Etiquetas aplicadas al event bus y a sus reglas."
  type        = map(string)
  default     = {}
}
