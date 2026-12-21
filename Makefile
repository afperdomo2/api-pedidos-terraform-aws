# ==============================================================================
# Orders API — Makefile
#
# `make` sin argumentos muestra la ayuda agrupada por secciones.
# Los comandos de Terraform los ejecuta el usuario, no el agente (ver AGENTS.md).
# ==============================================================================

SHELL := /bin/bash
TF ?= terraform

INFRA_DIR ?= infra/terraform
BOOTSTRAP_DIR ?= $(INFRA_DIR)/bootstrap/state
DEV_DIR ?= $(INFRA_DIR)/environments/dev
PROD_DIR ?= $(INFRA_DIR)/environments/prod
CONFIRM ?=

# Colores solo para `make help`: se activan si stdout es una terminal y NO_COLOR no está definido.
# Se puede forzar con `make help HELP_COLOR=1` o desactivar con `HELP_COLOR=0`.
HELP_COLOR ?=

.DEFAULT_GOAL := help

.PHONY: help \
        build-lambdas clean-build \
        tf-fmt tf-fmt-check tf-validate \
        tf-bootstrap-tfvars tf-bootstrap-init tf-bootstrap-plan tf-bootstrap-apply tf-bootstrap-output tf-bootstrap-destroy \
        tf-dev-tfvars tf-dev-init tf-dev-init-reconfigure tf-dev-plan tf-dev-apply tf-dev-output tf-dev-destroy \
        tf-prod-tfvars tf-prod-init tf-prod-init-reconfigure tf-prod-plan tf-prod-apply tf-prod-output tf-prod-destroy

##@ General

help: ## Muestra esta ayuda agrupada por secciones
	@color="$(HELP_COLOR)"; \
	if [ -z "$$color" ]; then \
		if [ -t 1 ] && [ -z "$${NO_COLOR:-}" ]; then color=1; else color=0; fi; \
	fi; \
	awk -v color="$$color" -v tf="$(TF)" 'BEGIN { \
		FS = ":.*##"; \
		if (color == 1) { Y = "\033[1;33m"; C = "\033[36m"; R = "\033[0m" } else { Y = ""; C = ""; R = "" } \
		printf "\nUso: make <target> [VARIABLE=valor]\n" \
	} \
	/^##@/ { printf "\n%s%s%s\n", Y, substr($$0, 5), R; next } \
	/^[a-zA-Z0-9_-]+:.*##/ { printf "  %s%-28s%s %s\n", C, $$1, R, $$2 } \
	END { \
		printf "\n%sVariables:%s\n", Y, R; \
		printf "  %-28s %s\n", "TF", "Binario de Terraform (actual: " tf ")"; \
		printf "  %-28s %s\n", "CONFIRM", "Confirmacion para destroy: bootstrap, dev o prod"; \
		printf "\n%sEjemplos:%s\n", Y, R; \
		printf "  make build-lambdas\n"; \
		printf "  make tf-fmt\n"; \
		printf "  make tf-bootstrap-plan && make tf-bootstrap-apply\n"; \
		printf "  make tf-dev-plan && make tf-dev-apply\n"; \
		printf "  make tf-dev-destroy CONFIRM=dev\n\n"; \
	}' $(MAKEFILE_LIST)

##@ Build (Go Lambdas)

build-lambdas: ## Compila las Lambdas (linux/arm64) y genera los zips en build/
	./scripts/build-lambdas.sh

clean-build: ## Elimina los artefactos generados en build/
	rm -rf build

##@ Terraform — formato y validacion (global)

tf-fmt: ## Formatea todos los archivos .tf y .tfvars de infra/terraform
	$(TF) fmt -recursive $(INFRA_DIR)

tf-fmt-check: ## Verifica el formato Terraform (no modifica archivos)
	$(TF) fmt -check -diff -recursive $(INFRA_DIR)

tf-validate: ## Valida bootstrap, dev y prod sin configurar el backend remoto
	@for dir in $(BOOTSTRAP_DIR) $(DEV_DIR) $(PROD_DIR); do \
		echo "== $$dir =="; \
		$(TF) -chdir=$$dir init -backend=false -input=false >/dev/null; \
		$(TF) -chdir=$$dir validate; \
	done

##@ Terraform — bootstrap (bucket de state, state local)

tf-bootstrap-tfvars: ## Crea bootstrap/state/terraform.tfvars desde el ejemplo si no existe
	@if [ -f "$(BOOTSTRAP_DIR)/terraform.tfvars" ]; then \
		echo "$(BOOTSTRAP_DIR)/terraform.tfvars ya existe; no se sobrescribe"; \
	else \
		cp "$(BOOTSTRAP_DIR)/terraform.tfvars.example" "$(BOOTSTRAP_DIR)/terraform.tfvars"; \
		echo "Creado $(BOOTSTRAP_DIR)/terraform.tfvars; edita allowed_account_ids y state_bucket_name"; \
	fi

tf-bootstrap-init: ## Inicializa Terraform en bootstrap/state (backend local por defecto)
	$(TF) -chdir=$(BOOTSTRAP_DIR) init -input=false

tf-bootstrap-plan: ## Genera bootstrap.tfplan (no aplica cambios)
	@test -f "$(BOOTSTRAP_DIR)/terraform.tfvars" || { echo "Falta $(BOOTSTRAP_DIR)/terraform.tfvars. Ejecuta: make tf-bootstrap-tfvars"; exit 1; }
	$(TF) -chdir=$(BOOTSTRAP_DIR) plan -input=false -out=bootstrap.tfplan

tf-bootstrap-apply: ## Aplica bootstrap.tfplan (requiere make tf-bootstrap-plan)
	@test -f "$(BOOTSTRAP_DIR)/bootstrap.tfplan" || { echo "Falta $(BOOTSTRAP_DIR)/bootstrap.tfplan. Ejecuta: make tf-bootstrap-plan"; exit 1; }
	$(TF) -chdir=$(BOOTSTRAP_DIR) apply -input=false bootstrap.tfplan
	@rm -f "$(BOOTSTRAP_DIR)/bootstrap.tfplan"

tf-bootstrap-output: ## Muestra los outputs del bootstrap
	$(TF) -chdir=$(BOOTSTRAP_DIR) output

tf-bootstrap-destroy: ## Destruye bootstrap (exige CONFIRM=bootstrap; el bucket tiene prevent_destroy)
	@test "$(CONFIRM)" = "bootstrap" || { echo "Usa: make tf-bootstrap-destroy CONFIRM=bootstrap (y quita antes prevent_destroy del bucket)"; exit 1; }
	$(TF) -chdir=$(BOOTSTRAP_DIR) destroy

##@ Terraform — dev

tf-dev-tfvars: ## Crea environments/dev/terraform.tfvars desde el ejemplo si no existe
	@if [ -f "$(DEV_DIR)/terraform.tfvars" ]; then \
		echo "$(DEV_DIR)/terraform.tfvars ya existe; no se sobrescribe"; \
	else \
		cp "$(DEV_DIR)/terraform.tfvars.example" "$(DEV_DIR)/terraform.tfvars"; \
		echo "Creado $(DEV_DIR)/terraform.tfvars; edita allowed_account_ids"; \
	fi

tf-dev-init: ## Inicializa Terraform en environments/dev (backend S3; requiere bucket de state)
	$(TF) -chdir=$(DEV_DIR) init -input=false

tf-dev-init-reconfigure: ## Re-inicializa dev tras cambiar backend.tf (no migra state)
	$(TF) -chdir=$(DEV_DIR) init -input=false -reconfigure

tf-dev-plan: ## Genera dev.tfplan (no aplica cambios)
	@test -f "$(DEV_DIR)/terraform.tfvars" || { echo "Falta $(DEV_DIR)/terraform.tfvars. Ejecuta: make tf-dev-tfvars"; exit 1; }
	$(TF) -chdir=$(DEV_DIR) plan -input=false -out=dev.tfplan

tf-dev-apply: ## Aplica dev.tfplan (requiere make tf-dev-plan)
	@test -f "$(DEV_DIR)/dev.tfplan" || { echo "Falta $(DEV_DIR)/dev.tfplan. Ejecuta: make tf-dev-plan"; exit 1; }
	$(TF) -chdir=$(DEV_DIR) apply -input=false dev.tfplan
	@rm -f "$(DEV_DIR)/dev.tfplan"

tf-dev-output: ## Muestra los outputs de dev
	$(TF) -chdir=$(DEV_DIR) output

tf-dev-destroy: ## Destruye dev (exige CONFIRM=dev)
	@test "$(CONFIRM)" = "dev" || { echo "Usa: make tf-dev-destroy CONFIRM=dev"; exit 1; }
	$(TF) -chdir=$(DEV_DIR) destroy
	@rm -f "$(DEV_DIR)/dev.tfplan"

##@ Terraform — prod

tf-prod-tfvars: ## Crea environments/prod/terraform.tfvars desde el ejemplo si no existe
	@if [ -f "$(PROD_DIR)/terraform.tfvars" ]; then \
		echo "$(PROD_DIR)/terraform.tfvars ya existe; no se sobrescribe"; \
	else \
		cp "$(PROD_DIR)/terraform.tfvars.example" "$(PROD_DIR)/terraform.tfvars"; \
		echo "Creado $(PROD_DIR)/terraform.tfvars; edita allowed_account_ids"; \
	fi

tf-prod-init: ## Inicializa Terraform en environments/prod (backend S3; requiere bucket de state)
	$(TF) -chdir=$(PROD_DIR) init -input=false

tf-prod-init-reconfigure: ## Re-inicializa prod tras cambiar backend.tf (no migra state)
	$(TF) -chdir=$(PROD_DIR) init -input=false -reconfigure

tf-prod-plan: ## Genera prod.tfplan (no aplica cambios)
	@test -f "$(PROD_DIR)/terraform.tfvars" || { echo "Falta $(PROD_DIR)/terraform.tfvars. Ejecuta: make tf-prod-tfvars"; exit 1; }
	$(TF) -chdir=$(PROD_DIR) plan -input=false -out=prod.tfplan

tf-prod-apply: ## Aplica prod.tfplan (requiere make tf-prod-plan)
	@test -f "$(PROD_DIR)/prod.tfplan" || { echo "Falta $(PROD_DIR)/prod.tfplan. Ejecuta: make tf-prod-plan"; exit 1; }
	$(TF) -chdir=$(PROD_DIR) apply -input=false prod.tfplan
	@rm -f "$(PROD_DIR)/prod.tfplan"

tf-prod-output: ## Muestra los outputs de prod
	$(TF) -chdir=$(PROD_DIR) output

tf-prod-destroy: ## Destruye prod (exige CONFIRM=prod)
	@test "$(CONFIRM)" = "prod" || { echo "Usa: make tf-prod-destroy CONFIRM=prod"; exit 1; }
	$(TF) -chdir=$(PROD_DIR) destroy
	@rm -f "$(PROD_DIR)/prod.tfplan"
