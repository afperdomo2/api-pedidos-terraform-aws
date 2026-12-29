# Bus clásico que recibe los eventos de dominio publicados por la aplicación.
resource "aws_cloudwatch_event_bus" "main" {
  name        = var.name
  description = var.description
  tags        = var.tags
}

# Regla asociada al bus; filtra eventos con el patrón y estado configurados.
resource "aws_cloudwatch_event_rule" "main" {
  for_each = var.rules

  name           = each.key
  description    = each.value.description
  event_bus_name = aws_cloudwatch_event_bus.main.name
  event_pattern  = each.value.event_pattern
  state          = each.value.state
  tags           = var.tags
}

# Conecta cada regla existente con su destino de entrega en el mismo bus.
resource "aws_cloudwatch_event_target" "main" {
  for_each = var.targets

  event_bus_name = aws_cloudwatch_event_bus.main.name
  rule           = aws_cloudwatch_event_rule.main[each.value.rule_name].name
  target_id      = each.key
  arn            = each.value.arn
  role_arn       = each.value.role_arn
  input          = each.value.input
}
