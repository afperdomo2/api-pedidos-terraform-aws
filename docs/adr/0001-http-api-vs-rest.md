# ADR 0001 — API Gateway HTTP API en lugar de REST API

- Fecha: 2026-12-17
- Estado: Aceptado

## Contexto

La API necesita dos rutas HTTP (`POST /orders`, `GET /orders/{id}`), autenticación JWT con Cognito, throttling y costos bajos de práctica.

## Decisión

Usar Amazon API Gateway HTTP API (payload v2.0) con integración `AWS_PROXY` hacia Lambda y JWT authorizer nativo para Cognito.

## Alternativas consideradas

- **REST API:** ofrece validación de modelos, API keys/usage plans, WAF nativo, caching y trazado activo de X-Ray en API Gateway. Es ~3.5x más cara por request (USD 3.50 vs USD 1.00 por millón) y más verbosa de configurar.
- **Lambda Function URL:** más simple, pero sin autorización JWT nativa ni throttling/gestión de API centralizada.
- **API Gateway WebSocket:** innecesario para request/response.

## Consecuencias

- Positivas: menor costo, menor latencia, configuración más simple, JWT authorizer gestionado sin Lambda authorizer.
- Negativas: sin validación de modelos (se valida en Go), sin API keys/usage plans propios, y el trazado activo de X-Ray de API Gateway no está soportado para HTTP API (las trazas empiezan en Lambda). Se acepta como trade-off documentado en F7.
- El throttling se configura en el stage (`default_route_settings` / `route_settings`) y se ajusta en F9.
