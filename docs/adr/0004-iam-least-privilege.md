# ADR 0004 — IAM de mínimo privilegio por Lambda y autenticación con Cognito

- Fecha: 2026-12-17
- Estado: Aceptado

## Contexto

El usuario quiere comprender a fondo la diferencia entre roles y políticas IAM y aplicar mínimo privilegio. Además, la API debe autenticar clientes y derivar la identidad del pedido de un token verificado.

## Decisión

1. **IAM:** cada Lambda tiene su propio rol con trust policy `lambda.amazonaws.com` y una permissions policy inline con acciones específicas sobre ARNs específicos (tabla DynamoDB, bus, cola, su propio log group). Desde F1 se crea así; en F6 se audita formalmente con `aws iam simulate-principal-policy` y se ajustan permisos sobrantes. Las políticas resource-based (API Gateway -> Lambda, EventBridge -> SQS, EventBridge -> CloudWatch Logs, CloudWatch -> SNS) se documentan separadas en `docs/spec/iam-matrix.md`.
2. **Autenticación:** Cognito User Pool + App Client público (sin secret) + JWT authorizer en HTTP API. `customerId` se obtiene del claim `sub` (F6). `GET /orders/{orderId}` valida ownership y responde 404 si no pertenece al cliente.
3. **Transición dev:** F1–F5 usan API pública y `customerId` en el body solo en `dev`, con throttling, presupuesto y destrucción al practicar.

## Alternativas consideradas

- **Rol compartido para todas las Lambdas:** menos recursos, pero un compromiso de cualquier función permitiría tocar todos los datos; no enseña mínimo privilegio.
- **Políticas administradas de AWS:** cómodas pero amplias (ej. logs sobre `*`); se prefieren políticas inline acotadas.
- **Lambda authorizer:** más flexible pero añade código, permisos y latencia; el JWT authorizer de HTTP API resuelve el caso estándar.
- **API keys:** no autentican usuarios ni protegen datos; solo sirven para cuotas/identificación de clientes.

## Consecuencias

- Positivas: blast radius reducido; identidad verificada antes de invocar Lambda; sin código de autorización; práctica completa de IAM.
- Negativas: más roles y políticas que mantener (se gestionan con módulos Terraform reutilizables); la API queda pública en dev hasta F6 (riesgo aceptado y acotado).
- Cognito en plan FREE tiene límites de MAU; para pocos usuarios de prueba el costo es ~0. En producción se debe usar authorization code + PKCE y no `USER_PASSWORD_AUTH`.
