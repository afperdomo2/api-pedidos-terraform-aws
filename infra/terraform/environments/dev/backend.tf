# State remoto del entorno dev. El bucket debe existir antes de ejecutar
# `terraform init` aquí (lo crea el root module bootstrap/state).
terraform {
  backend "s3" {
    bucket       = "orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2"
    key          = "dev/terraform.tfstate"
    region       = "us-east-2"
    encrypt      = true
    use_lockfile = true
  }
}
