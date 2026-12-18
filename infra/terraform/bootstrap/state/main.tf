# Los recursos del bootstrap se agregan de forma incremental durante la Fase 0:
# - Punto 5: bucket S3 para el estado remoto de Terraform
#   (versionado, SSE-S3, Block Public Access, política TLS-only).
# - Punto 6: presupuesto mensual de AWS Budgets con notificaciones por email.
#
# Los valores comunes viven en locals.tf.
