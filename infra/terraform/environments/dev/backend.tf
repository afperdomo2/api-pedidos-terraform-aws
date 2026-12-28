# State remoto del entorno dev. El bucket debe existir antes de ejecutar
# `terraform init` aquí (lo crea el root module bootstrap/state).
terraform {
  backend "s3" {}
}
