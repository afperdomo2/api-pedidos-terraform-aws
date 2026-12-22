# Recursos base de la aplicación en dev.

# Tabla single-table de pedidos; TTL y Streams se habilitarán en fases posteriores.
module "orders_table" {
  source = "../../modules/dynamodb"

  name         = local.name_prefix
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "PK"
  range_key    = "SK"
  attributes = [
    {
      name = "PK"
      type = "S"
    },
    {
      name = "SK"
      type = "S"
    }
  ]
  deletion_protection_enabled    = false
  server_side_encryption_enabled = true
  stream_enabled                 = false
  ttl_enabled                    = false
  point_in_time_recovery_enabled = false
  tags                           = local.common_tags
}
