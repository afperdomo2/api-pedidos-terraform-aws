# Define la trust policy para que el servicio Lambda pueda asumir el rol.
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

# Limita los permisos a la tabla DynamoDB y al log group de esta Lambda.
data "aws_iam_policy_document" "permissions" {
  statement {
    actions   = sort(var.dynamodb_actions)
    effect    = "Allow"
    resources = [var.dynamodb_table_arn]
  }

  statement {
    actions   = sort(var.log_actions)
    effect    = "Allow"
    resources = ["${var.log_group_arn}:*"]
  }
}

# Rol de ejecución propio que Lambda asume para ejecutar la función.
resource "aws_iam_role" "main" {
  name               = var.role_name
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
  tags               = var.tags
}

# Adjunta al rol la política inline de mínimo privilegio.
resource "aws_iam_role_policy" "main" {
  name   = var.policy_name
  role   = aws_iam_role.main.id
  policy = data.aws_iam_policy_document.permissions.json
}
