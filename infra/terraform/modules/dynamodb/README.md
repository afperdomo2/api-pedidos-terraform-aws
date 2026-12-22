# Módulo DynamoDB

Módulo reutilizable para crear una tabla DynamoDB single-table. El root module que lo invoque define el nombre, las claves, las opciones de cifrado y las etiquetas.

El root module `dev` instancia este módulo para declarar la tabla `orders-dev`. En Fase 1 se usa capacidad on-demand, claves string `PK`/`SK`, cifrado administrado por AWS y Streams/TTL deshabilitados.

## Recursos

| Recurso | Propósito |
|---|---|
| `aws_dynamodb_table.main` | Tabla con capacidad, claves y opciones configurables. Puede habilitar Streams, TTL y recuperación point-in-time. |

Con los valores predeterminados, la tabla usa `PAY_PER_REQUEST`, claves string `PK` y `SK`, y no habilita protección contra borrado, Streams, TTL ni recuperación point-in-time. Al no configurar una CMK, DynamoDB cifra los datos en reposo con una clave administrada por AWS.

## Entradas

| Variable | Requerida | Default | Uso |
|---|---:|---|---|
| `name` | Sí | — | Nombre de la tabla. |
| `billing_mode` | No | `PAY_PER_REQUEST` | Modo de capacidad (`PAY_PER_REQUEST` o `PROVISIONED`). |
| `hash_key` / `range_key` | No | `PK` / `SK` | Nombres de las claves de partición y ordenamiento. |
| `attributes` | No | `PK` y `SK` string | Atributos que definen las claves de la tabla. |
| `deletion_protection_enabled` | No | `false` | Protección contra eliminación accidental. |
| `server_side_encryption_enabled` | No | `false` | Habilita la configuración explícita de cifrado del módulo. |
| `kms_key_arn` | No | `null` | CMK opcional para cifrado; si se omite, AWS usa su clave administrada. |
| `stream_enabled` / `stream_view_type` | No | `false` / `null` | Configuración de DynamoDB Streams. |
| `ttl_enabled` / `ttl_attribute_name` | No | `false` / `null` | Configuración de TTL y atributo de expiración. |
| `point_in_time_recovery_enabled` | No | `false` | Recuperación point-in-time. |
| `table_class` | No | `STANDARD` | Clase de almacenamiento. |
| `tags` | No | `{}` | Etiquetas adicionales. |

Si se habilitan Streams o TTL, también debe entregarse respectivamente `stream_view_type` o `ttl_attribute_name`.

## Outputs

- `table_name`: nombre de la tabla.
- `table_arn`: ARN de la tabla, por ejemplo para permisos IAM.
- `table_id`: ID de la tabla.

## Uso desde un root module

```hcl
module "orders_table" {
  source = "../../modules/dynamodb"

  name                        = "orders-dev"
  billing_mode                = "PAY_PER_REQUEST"
  hash_key                    = "PK"
  range_key                   = "SK"
  deletion_protection_enabled = false
  tags                        = local.common_tags
}
```

La tabla de Fase 1 mantiene Streams y TTL deshabilitados; se habilitarán en fases posteriores cuando se implementen sus consumidores.
