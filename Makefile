SHELL := /bin/bash
TF ?= terraform
ENV ?= dev
INFRA_DIR ?= infra/terraform
BOOTSTRAP_DIR ?= $(INFRA_DIR)/bootstrap/state
ENV_DIR ?= $(INFRA_DIR)/environments/$(ENV)

.DEFAULT_GOAL := help

.PHONY: help fmt fmt-check tfvars tfvars-bootstrap init init-bootstrap validate validate-bootstrap validate-stack \
        plan plan-bootstrap apply apply-bootstrap destroy destroy-bootstrap

help: ## Muestra esta ayuda
	@echo "Uso: make <target> [ENV=dev|staging|prod]"
	@echo ""
	@echo "Objetivos disponibles:"
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

fmt: ## Formatea todo el codigo Terraform de infra/terraform/
	$(TF) fmt -recursive $(INFRA_DIR)

fmt-check: ## Verifica el formato Terraform sin modificar archivos
	$(TF) fmt -check -recursive $(INFRA_DIR)

tfvars-bootstrap: ## Crea terraform.tfvars del bootstrap desde el ejemplo si no existe
	@if [ -f "$(BOOTSTRAP_DIR)/terraform.tfvars" ]; then \
		echo "$(BOOTSTRAP_DIR)/terraform.tfvars already exists; not overwriting"; \
	else \
		cp "$(BOOTSTRAP_DIR)/terraform.tfvars.example" "$(BOOTSTRAP_DIR)/terraform.tfvars"; \
		echo "Created $(BOOTSTRAP_DIR)/terraform.tfvars; edit allowed_account_ids and budget settings"; \
	fi

tfvars: ## Crea terraform.tfvars del entorno de aplicacion desde el ejemplo si no existe
	@if [ -f "$(ENV_DIR)/terraform.tfvars" ]; then \
		echo "$(ENV_DIR)/terraform.tfvars already exists; not overwriting"; \
	else \
		cp "$(ENV_DIR)/terraform.tfvars.example" "$(ENV_DIR)/terraform.tfvars"; \
		echo "Created $(ENV_DIR)/terraform.tfvars"; \
	fi

init: ## terraform init del entorno de aplicacion (ENV, por defecto dev)
	$(TF) -chdir=$(ENV_DIR) init

init-bootstrap: ## terraform init del stack bootstrap (estado, lockfiles y presupuesto)
	$(TF) -chdir=$(BOOTSTRAP_DIR) init

validate: validate-bootstrap validate-stack ## Valida bootstrap y entorno de aplicacion

validate-bootstrap: ## terraform validate del stack bootstrap
	$(TF) -chdir=$(BOOTSTRAP_DIR) validate

validate-stack: ## terraform validate del entorno de aplicacion
	$(TF) -chdir=$(ENV_DIR) validate

plan: ## terraform plan del entorno de aplicacion
	$(TF) -chdir=$(ENV_DIR) plan

plan-bootstrap: ## terraform plan del stack bootstrap
	$(TF) -chdir=$(BOOTSTRAP_DIR) plan

apply: ## terraform apply del entorno de aplicacion (pide confirmacion)
	$(TF) -chdir=$(ENV_DIR) apply

apply-bootstrap: ## terraform apply del stack bootstrap (pide confirmacion)
	$(TF) -chdir=$(BOOTSTRAP_DIR) apply

destroy: ## terraform destroy del entorno de aplicacion (pide confirmacion)
	$(TF) -chdir=$(ENV_DIR) destroy

destroy-bootstrap: ## terraform destroy del stack bootstrap (pide confirmacion)
	$(TF) -chdir=$(BOOTSTRAP_DIR) destroy
