locals {
  common_tags = {
    App         = var.project_name
    Environment = "shared"
    ManagedBy   = "terraform"
    Project     = var.project_name
    Component   = "terraform-bootstrap"
  }
}
