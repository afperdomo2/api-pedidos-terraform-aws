---
phase: 10
name: kms-optional
status: todo
depends_on: [9]
optional: true
---

# Fase 10 (Opcional) — KMS con clave propia

## Objetivo

Cifrar DynamoDB, SQS y CloudWatch Logs con una CMK propia, entendiendo key policies, permisos por servicio, rotación y costo fijo. Solo ejecutar si el usuario acepta el costo (~USD 1/mes por CMK + requests).

## Referencias

- `docs/spec/requirements.md` (FR-10a)
- `docs/spec/nfr.md` (seguridad, costos)
- `docs/spec/iam-matrix.md` (políticas KMS)
- `docs/plan/costs-and-risks.md`

## Tareas atómicas

- [ ] Confirmar con el usuario que acepta el costo fijo y el riesgo de key policy mal configurada (puede bloquear acceso a datos/logs).
- [ ] Spec-first: documentar en `nfr.md`/`iam-matrix.md` la CMK, recursos cifrados y acciones KMS por servicio.
- [ ] Crear módulo `kms`: key simétrica con rotación automática, alias, key policy con administradores (root/rol de Terraform) y uso por servicios; `deletion_window_in_days` corto (7) para dev; evitar borrar la clave antes de destruir recursos que la usan.
- [ ] Aplicar cifrado con CMK a: tabla DynamoDB, colas SQS (y DLQ), log groups (incluidos access logs/auditoría); verificar si el bucket de estado S3 también (opcional; evaluar costo/complejidad).
- [ ] Ajustar políticas IAM de roles/servicios para `kms:Decrypt`, `kms:GenerateDataKey*`, `kms:Encrypt`, `kms:DescribeKey` según corresponda (verificar permisos exactos por servicio en docs AWS).
- [ ] Verificar funcionamiento completo (crear pedido, saga, notificación, logs, alarmas) y que no haya `AccessDenied` por KMS.
- [ ] Documentar destroy ordenado (recursos primero, clave al final con ventana de eliminación) y actualizar evidencia, `STATE.md`, `iam-matrix.md`, tag `phase-10`.

## Archivos esperados (+ / ~)

```text
+ infra/terraform/modules/kms/{main,variables,outputs,versions}.tf
~ infra/terraform/environments/dev/main.tf
~ infra/terraform/modules/dynamodb/*.tf
~ infra/terraform/modules/sqs/*.tf
~ infra/terraform/modules/observability/*.tf
~ roles/políticas IAM de Lambdas y servicios (KMS)
~ docs/STATE.md
~ docs/spec/nfr.md
~ docs/spec/iam-matrix.md
~ docs/tasks/phase-10-kms-optional.md
```

## Verificación (bash)

```bash
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan

aws kms describe-key --key-id alias/orders-dev
aws dynamodb describe-table --table-name orders-dev \
  --query 'Table.SSEDescription'
aws logs describe-log-groups --query 'logGroups[?logGroupName==`/aws/lambda/orders-api-dev`].kmsKeyId'
aws sqs get-queue-attributes --queue-url "<queue-url>" --attribute-names KmsMasterKeyId
```

Resultado esperado: recursos cifrados con la CMK; flujo E2E sigue pasando; logs y alarmas funcionando; sin `AccessDenied` de KMS.

## Definition of Done

- [ ] Costo fijo aceptado y documentado.
- [ ] Todos los recursos objetivo cifrados con CMK y permisos mínimos por servicio.
- [ ] Flujo E2E completo verificado tras el cambio.
- [ ] Runbook de destroy actualizado (clave al final).
- [ ] `STATE.md`, `iam-matrix.md`, `nfr.md` actualizados y tag `phase-10`.

## Resultado y evidencia

- Fecha:
- CMK y recursos cifrados:
- Pruebas de acceso/denegación:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
