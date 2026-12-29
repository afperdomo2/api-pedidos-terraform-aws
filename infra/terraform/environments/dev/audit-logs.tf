# Registro de auditoría que recibirá los eventos del bus de EventBridge.
resource "aws_cloudwatch_log_group" "eventbridge_audit" {
  name              = "/aws/events/${local.name_prefix}"
  retention_in_days = 7
  tags              = local.common_tags
}

# EventBridge requiere permisos de escritura en el log group y sus streams.
data "aws_iam_policy_document" "eventbridge_audit" {
  statement {
    sid       = "EventBridgeCreateLogStream"
    effect    = "Allow"
    actions   = ["logs:CreateLogStream"]
    resources = ["${aws_cloudwatch_log_group.eventbridge_audit.arn}:*"]

    principals {
      type        = "Service"
      identifiers = ["events.amazonaws.com", "delivery.logs.amazonaws.com"]
    }
  }

  statement {
    sid       = "EventBridgePutLogEvents"
    effect    = "Allow"
    actions   = ["logs:PutLogEvents"]
    resources = ["${aws_cloudwatch_log_group.eventbridge_audit.arn}:*:*"]

    principals {
      type        = "Service"
      identifiers = ["events.amazonaws.com", "delivery.logs.amazonaws.com"]
    }
  }
}

# La policy se adjunta solo al log group de auditoría de este entorno.
resource "aws_cloudwatch_log_resource_policy" "eventbridge_audit" {
  resource_arn    = aws_cloudwatch_log_group.eventbridge_audit.arn
  policy_document = data.aws_iam_policy_document.eventbridge_audit.json
}
