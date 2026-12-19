# Tags comunes aplicados por defecto a todos los recursos vía default_tags.
locals {
  common_tags = {
    App         = var.project_name
    Environment = "shared"
    ManagedBy   = "terraform"
    Project     = var.project_name
    Component   = "terraform-bootstrap"
  }
}
