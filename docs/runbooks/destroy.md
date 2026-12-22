# Runbook — Destruir recursos (terraform destroy)

> Regla de `AGENTS.md`: el agente no ejecuta comandos de Terraform; este runbook es para que el usuario ejecute los comandos.
> Estado actual: recursos de Fase 0 desplegados; `orders-dev` y `orders-api-dev` están declarados en Terraform, pero todavía no aplicados.

## 1. Orden de destrucción

```text
1) Destruir entornos: infra/terraform/environments/dev y prod (si existieran)
       |
       v
2) Verificar que no queden recursos regionales de la app en us-east-2
       |
       v
3) Si se quiere eliminar TODO: vaciar el bucket de estado (quitar antes
   prevent_destroy del bucket) y destruir infra/terraform/bootstrap/state
   (bucket S3 de estado + presupuesto)
```

- `infra/terraform/environments/dev` y `infra/terraform/environments/prod` se destruyen con `terraform destroy`; el bucket de estado y el presupuesto viven en el root module `infra/terraform/bootstrap/state` y **no** se destruyen con los entornos.
- El bucket `orders-tfstate-<AWS_ACCOUNT_ID>-us-east-2` tiene `prevent_destroy = true`; para destruirlo hay que quitar esa protección de forma consciente y vaciar el bucket primero.
- No existe un target Makefile para destruir bootstrap deliberadamente: el bucket protege el state remoto de los entornos y el presupuesto vive en el mismo root module. La eliminación es una operación excepcional que requiere inspección manual.
- El bucket de estado contiene los states remotos de los entornos (ej. `dev/terraform.tfstate`); el state del bootstrap es local (`infra/terraform/bootstrap/state/terraform.tfstate`, ignorado por Git) y no está en el bucket. Mientras haya entornos o states en el bucket, no destruir el bucket.
- Si hay dominio (F11) o KMS (F10): destruir primero los recursos que usan la CMK/dominio y la clave al final (ventana de eliminación de KMS de 7 días en dev); en Route 53, eliminar registros/hosted zone solo si se decide no conservar el dominio.

## 2. Comandos bash (desde la raíz del repo)

```bash
# 1. Revisar que destroy no borre algo inesperado (opcional: -refresh=false si el estado esta corrupto)
terraform -chdir=infra/terraform/environments/dev plan -destroy
terraform -chdir=infra/terraform/environments/prod plan -destroy

# 2. Destruir entornos (con confirmacion del usuario; tambien: make tf-dev-destroy CONFIRM=dev / make tf-prod-destroy CONFIRM=prod)
terraform -chdir=infra/terraform/environments/dev destroy
terraform -chdir=infra/terraform/environments/prod destroy

# 3. Verificar que no queden recursos de la app (ejemplos de chequeos)
aws dynamodb list-tables --region us-east-2
aws lambda list-functions --region us-east-2 --query 'Functions[?starts_with(FunctionName, `orders-`)].FunctionName'
aws apigatewayv2 get-apis --region us-east-2 --query 'Items[?starts_with(Name, `orders-`)].Name'
aws sqs list-queues --region us-east-2 --queue-name-prefix orders
aws events list-event-buses --region us-east-2 --query 'EventBuses[].Name'
aws stepfunctions list-state-machines --region us-east-2 --query 'stateMachines[?starts_with(name, `saga-`)].name'

# 4. Solo al final, si se quiere borrar tambien bootstrap:
#    opcion A: vaciar el bucket manualmente (revisar antes que no haya stacks vivos)
export STATE_BUCKET="<bucket-de-estado>"
aws s3 rm "s3://${STATE_BUCKET}" --recursive
terraform -chdir=infra/terraform/bootstrap/state destroy
#    opcion B: configurar force_destroy = true en el bucket de bootstrap de forma consciente y
#    ejecutar terraform destroy (borra todos los objetos del bucket, incluido el estado).
```

## 3. Verificación posterior

- `aws budgets describe-budgets` ya no muestra el presupuesto (si se destruyó bootstrap).
- Billing/Budgets sin cargos nuevos; recordar que los créditos del plan FREE vencen ~2027-05-27 y la cuenta se cierra si no se actualiza.
- Revisar log groups huérfanos creados fuera de Terraform (`/aws/lambda/...` sin retención): eliminarlos si existen.
- Si se pierde el estado local de bootstrap (`infra/terraform/bootstrap/state/terraform.tfstate`), los recursos restantes se pueden importar o recrear; documentar en la task correspondiente.

## 4. Errores comunes al destruir

| Síntoma | Causa probable | Solución |
|---|---|---|
| `BucketNotEmpty` | Bucket de estado con objetos o versiones | Destruir los entornos primero; luego vaciar objetos y versiones o usar `force_destroy` consciente |
| `ResourceInUseException` / dependencias | Orden incorrecto (p. ej. cola con DLQ, state machine con rol, log group con policy) | Revisar `terraform graph` / plan -destroy; Terraform suele resolver dependencias, pero políticas resource-based a veces requieren orden manual; revisar logs |
| KMS `KMSInvalidStateException` / acceso denegado | Clave en ventana de eliminación o key policy mal configurada | Programar eliminación solo después de destruir recursos que la usan; no usar la clave para descifrar tras destruirla |
| Cognito/ DynamoDB no se borran | `deletion_protection` activo | En dev debe estar desactivado; si no, cambiarlo con apply antes de destroy |
| Recursos huérfanos en consola | Creados manualmente o fuera de Terraform | Listar por prefijo `orders-` y eliminar en consola/CLI; mantener IaC como fuente de verdad |
