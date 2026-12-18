---
phase: 11
name: custom-domain-optional
status: todo
depends_on: [9]
optional: true
---

# Fase 11 (Opcional) — Dominio propio y HTTPS

## Objetivo

Exponer la API con un dominio propio y TLS usando ACM regional + API Gateway custom domain + Route 53 alias. CloudFront solo si se decide con un frontend y sin cachear la API. Solo ejecutar si el usuario acepta costos de dominio/hosted zone.

## Referencias

- `docs/spec/requirements.md` (FR-10b)
- `docs/spec/nfr.md`
- `docs/plan/architecture.md` (4.9)
- `docs/plan/costs-and-risks.md`

## Tareas atómicas

- [ ] Confirmar con el usuario dominio, hosted zone y si CloudFront se incluye o no; advertir costo de hosted zone (~USD 0.50/mes) y registro de dominio.
- [ ] Spec-first: agregar el dominio a `openapi.yaml` (servers) y `examples.md` (BASE_URL); documentar en `architecture.md` la decisión.
- [ ] Crear módulo `dns`: hosted zone Route 53, certificate ACM regional en `us-east-2` (validación DNS), registros de validación y alias A/AAAA hacia el dominio de API Gateway.
- [ ] Crear `aws_apigatewayv2_domain_name` y `aws_apigatewayv2_api_mapping` para el stage `dev`; verificar que el certificado ACM esté en la misma región que el HTTP API.
- [ ] Si se decide CloudFront (solo con frontend estático): distribución con origen API, certificado ACM en `us-east-1` (evaluar restricción de región única), cache policy deshabilitada/TTL 0 para `/orders*`, y documentar los trade-offs.
- [ ] Verificar TLS y enrutamiento con `curl` bash (sin `-k`), certificado válido, respuestas de API iguales al endpoint execute-api.
- [ ] Actualizar evidencia, `STATE.md`, `architecture.md`, `nfr.md`, runbook de destroy y tag `phase-11`.

## Archivos esperados (+ / ~)

```text
+ infra/terraform/modules/dns/{main,variables,outputs,versions}.tf
~ infra/terraform/environments/dev/main.tf
~ infra/terraform/modules/http-api/*.tf (o dominio en stack)
~ docs/STATE.md
~ docs/spec/api/openapi.yaml
~ docs/spec/api/examples.md
~ docs/plan/architecture.md
~ docs/runbooks/destroy.md
~ docs/tasks/phase-11-domain-optional.md
```

## Verificación (bash)

```bash
terraform -chdir=infra/terraform/environments/dev validate
terraform -chdir=infra/terraform/environments/dev plan

export BASE_URL="https://<tu-dominio>"

# Certificado y TLS válidos
curl -sS -i "${BASE_URL}/orders/${ORDER_ID}" \
  -H "Authorization: Bearer ${TOKEN}"

# Verificar DNS
dig +short <tu-dominio> A
dig +short <tu-dominio> AAAA
```

Resultado esperado: `200` por HTTPS con certificado válido; DNS alias resuelto al dominio de API Gateway; sin cambios funcionales en la API.

## Definition of Done

- [ ] Dominio responde HTTPS con certificado ACM válido y renovación gestionada.
- [ ] Registros DNS de validación y alias creados; hosted zone delegada correctamente.
- [ ] Documentación de costos y destroy actualizada.
- [ ] Si hay CloudFront: caching deshabilitado para la API y trade-offs documentados.
- [ ] `STATE.md` actualizado y tag `phase-11`.

## Resultado y evidencia

- Fecha:
- Dominio y certificado:
- Pruebas curl/DNS:
- Incidencias / ajustes:
- Aprendizajes clave:
- Pendientes / deuda:
