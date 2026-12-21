# Tabla single-table de pedidos; Streams y TTL se habilitan en fases posteriores.
resource "aws_dynamodb_table" "main" {
  name                        = var.name
  billing_mode                = var.billing_mode
  hash_key                    = var.hash_key
  range_key                   = var.range_key
  deletion_protection_enabled = var.deletion_protection_enabled
  stream_enabled              = var.stream_enabled
  stream_view_type            = var.stream_enabled ? var.stream_view_type : null
  table_class                 = var.table_class
  tags                        = var.tags

  dynamic "attribute" {
    for_each = var.attributes

    content {
      name = attribute.value.name
      type = attribute.value.type
    }
  }

  dynamic "server_side_encryption" {
    for_each = var.server_side_encryption_enabled ? [1] : []

    content {
      enabled     = true
      kms_key_arn = var.kms_key_arn
    }
  }

  dynamic "ttl" {
    for_each = var.ttl_enabled ? [1] : []

    content {
      enabled        = true
      attribute_name = var.ttl_attribute_name
    }
  }

  point_in_time_recovery {
    enabled = var.point_in_time_recovery_enabled
  }

  lifecycle {
    precondition {
      condition     = !var.stream_enabled || var.stream_view_type != null
      error_message = "stream_view_type es obligatorio cuando stream_enabled es true."
    }

    precondition {
      condition     = !var.ttl_enabled || var.ttl_attribute_name != null
      error_message = "ttl_attribute_name es obligatorio cuando ttl_enabled es true."
    }
  }
}
