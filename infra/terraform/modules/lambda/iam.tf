# Permite que el servicio Lambda asuma el rol de ejecución.
data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole"]
    effect  = "Allow"

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

# Limita cada permiso a la tabla, al stream, al bus y al log group de esta función.
data "aws_iam_policy_document" "permissions" {
  statement {
    actions   = sort(var.dynamodb_actions)
    effect    = "Allow"
    resources = [var.dynamodb_table_arn]
  }

  dynamic "statement" {
    for_each = var.dynamodb_stream_arn == null ? [] : [var.dynamodb_stream_arn]

    content {
      actions   = sort(var.dynamodb_stream_actions)
      effect    = "Allow"
      resources = [statement.value]
    }
  }

  dynamic "statement" {
    for_each = var.event_bus_arn == null ? [] : [var.event_bus_arn]

    content {
      actions   = sort(var.event_bus_actions)
      effect    = "Allow"
      resources = [statement.value]
    }
  }

  statement {
    actions   = sort(var.log_actions)
    effect    = "Allow"
    resources = ["${aws_cloudwatch_log_group.main.arn}:*"]
  }
}

# Rol de ejecución exclusivo de la función Lambda.
resource "aws_iam_role" "main" {
  name               = var.function_name
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
  tags               = var.tags
}

# Adjunta al rol la política inline de mínimo privilegio.
resource "aws_iam_role_policy" "main" {
  name   = var.policy_name
  role   = aws_iam_role.main.id
  policy = data.aws_iam_policy_document.permissions.json
}
