SHELL := /bin/bash
TF ?= terraform
ENV ?= dev
BOOTSTRAP_DIR ?= infra/bootstrap
STACK_DIR ?= infra/stacks/$(ENV)

.DEFAULT_GOAL := help

.PHONY: help fmt fmt-check init init-bootstrap validate validate-bootstrap validate-stack \
        plan plan-bootstrap apply apply-bootstrap destroy destroy-bootstrap

help: ## Muestra esta ayuda
	@echo "Uso: make <target> [ENV=dev|staging|prod]"
	@echo ""
	@echo "Objetivos disponibles:"
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

fmt: ## Formatea todo el codigo Terraform de infra/
	$(TF) fmt -recursive infra

fmt-check: ## Verifica el formato Terraform sin modificar archivos
	$(TF) fmt -check -recursive infra

init: ## terraform init del stack de aplicacion (ENV, por defecto dev)
	$(TF) -chdir=$(STACK_DIR) init

init-bootstrap: ## terraform init del stack bootstrap (estado, lockfiles y presupuesto)
	$(TF) -chdir=$(BOOTSTRAP_DIR) init

validate: validate-bootstrap validate-stack ## Valida bootstrap y stack de aplicacion

validate-bootstrap: ## terraform validate del stack bootstrap
	$(TF) -chdir=$(BOOTSTRAP_DIR) validate

validate-stack: ## terraform validate del stack de aplicacion
	$(TF) -chdir=$(STACK_DIR) validate

plan: ## terraform plan del stack de aplicacion
	$(TF) -chdir=$(STACK_DIR) plan

plan-bootstrap: ## terraform plan del stack bootstrap
	$(TF) -chdir=$(BOOTSTRAP_DIR) plan

apply: ## terraform apply del stack de aplicacion (pide confirmacion)
	$(TF) -chdir=$(STACK_DIR) apply

apply-bootstrap: ## terraform apply del stack bootstrap (pide confirmacion)
	$(TF) -chdir=$(BOOTSTRAP_DIR) apply

destroy: ## terraform destroy del stack de aplicacion (pide confirmacion)
	$(TF) -chdir=$(STACK_DIR) destroy

destroy-bootstrap: ## terraform destroy del stack bootstrap (pide confirmacion)
	$(TF) -chdir=$(BOOTSTRAP_DIR) destroy
