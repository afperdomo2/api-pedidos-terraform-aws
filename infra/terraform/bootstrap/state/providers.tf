# Configura el provider de AWS con la región, la cuenta permitida y los tags comunes.
provider "aws" {
  region              = var.aws_region
  allowed_account_ids = var.allowed_account_ids

  default_tags {
    tags = local.common_tags
  }
}
