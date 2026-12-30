# AGENTS.md — Guía para agentes y colaboradores

## Propósito

Proyecto de aprendizaje DevOps: API de pedidos/e-commerce orientada a eventos, 100% serverless en AWS, Lambdas en Go y Terraform.

- **Explicaciones y documentación:** español.
- **Código, nombres de recursos, variables, logs y respuestas de la API:** inglés.
- **Diagramas:** siempre ASCII (nunca Mermaid).

## Antes de actuar: orden de lectura

1. `docs/STATE.md` — estado actual, fase en curso y próxima acción.
2. `docs/tasks/phase-NN-*.md` — tarea de la fase actual (o siguiente).
3. Secciones relevantes de `docs/spec/` y `docs/plan/`.
4. ADRs relacionados en `docs/adr/`.

No es necesario leer todos los docs completos; leer solo lo enlazado por la task actual.

## Reglas del proyecto

- **No avanzar ni mezclar fases.** Al terminar una fase, detenerse y pedir confirmación al usuario.
- **Una idea nueva por fase.** Cada fase debe ser un cambio pequeño, desplegable y verificable.
- **Ejecución de Terraform:** el agente **no ejecuta comandos de Terraform** (`init`, `fmt`, `validate`, `plan`, `apply`, `destroy`, etc.) ni cambios en AWS por defecto. Entrega los comandos bash y el resultado esperado para que el usuario los ejecute. Si necesita ejecutar alguno, debe preguntar antes y esperar autorización explícita.
- **Comandos bash** para WSL Ubuntu. `curl` siempre en sintaxis bash, nunca PowerShell.
- **Terraform:** explicar cada recurso nuevo, argumentos importantes y dependencias. No inventar nombres de recursos, argumentos ni versiones de providers; verificar documentación vigente.
- **IAM:** cada Lambda tiene su propio rol con mínimo privilegio desde la fase en que se crea. Explicar siempre con el esquema rol / trust policy / permissions policy.
- **Costos:** sin NAT Gateway, WAF, Aurora, OpenSearch ni DynamoDB Global Tables. Retención de logs: 7 días. Presupuesto con alertas desde Fase 0. Cifrado administrado por AWS por defecto; KMS propio es opcional (Fase 10).
- **Seguridad y datos sensibles:** no escribir ni commitear secretos, credenciales, access/secret keys, session tokens, contraseñas, llaves/certificados privados, cookies, `*.tfstate*`, planes Terraform, `terraform.tfvars` reales, `build/` ni artefactos. Para este proyecto también se consideran sensibles el AWS account ID, API IDs/URLs de API Gateway, ARNs y otros identificadores concretos de recursos; no incluirlos en Markdown, ejemplos, Postman exports, logs, capturas ni código versionado. Usar placeholders (`<AWS_ACCOUNT_ID>`, `<API_ID>`, `<API_BASE_URL>`) o configuración local ignorada por Git. La API es pública solo en `dev` durante F1–F5 y se protege con Cognito en F6.
- **Antes de stage/commit:** revisar `git status --short`, `git diff` y `git diff --cached`; escanear todos los archivos que se van a versionar por IDs de 12 dígitos, URLs `execute-api`, ARNs, prefijos de access keys (`AKIA`/`ASIA`), claves privadas y nombres de variables secretas. No mostrar el valor encontrado en logs o respuestas. Inspeccionar falsos positivos y reemplazar los valores concretos por placeholders antes de continuar; `.gitignore` no protege archivos que ya están trackeados.
- **Exposición accidental:** si se encuentra un secreto/credencial ya versionado, detener su uso y pedir rotación/revocación; quitarlo también del estado actual del repositorio. No reescribir ni eliminar historial Git sin autorización explícita, y explicar que borrar el archivo actual no borra copias en commits anteriores.
- **Idioma de recursos:** nombres con convención `<app>-<recurso>-<env>` (ej. `orders-api-dev`, `orders-bus-dev`); etiquetas comunes vía `default_tags`.
- **Planes y procesos complejos:** al presentar un plan o explicar procesos complejos (flujos de eventos, sagas, permisos IAM, despliegues, diagnóstico), incluir diagramas ASCII o flujos paso a paso que ayuden a entender mejor el plan. Los diagramas siempre en ASCII, nunca Mermaid.

## Formato de checklist

Toda checklist de fase o derivada de una task debe usar este formato, sin excepciones:

- **Encabezado fijo:** `## Checklist Fase NN — fuente: <archivo de la task> (ref. <commit o fecha>)`.
- **Una sola lista ordenada por la fuente**, sin agrupar en secciones “Hecho” / “Pendiente”.
- **Numeración de la task:** los ítems de `Tareas atómicas` son `1`, `2`, `3`... en su orden exacto. Los sub-bullets van anidados como `5.1`, `5.2`, `5.3` y nunca se presentan como puntos independientes.
- **Solo dos marcas:** `[x]` (completo y evidenciado) y `[ ]` (pendiente). Si está parcial: `[ ] *(parcial: qué falta)*`; si está bloqueado: `[ ] *(bloqueado: por qué)*`. No usar `[~]`, `[HECHO]`, `[PARCIAL]` ni estados con texto fuera del paréntesis.
- **Secciones fijas opcionales con prefijos propios**, para no chocar con la numeración de tareas:
  - `### Verificación`: ítems `V1`, `V2`...
  - `### Definition of Done`: ítems `D1`, `D2`...
- **La task file es la fuente de verdad:** si una tarea está `[x]` allí, la checklist la refleja igual salvo evidencia de lo contrario. Al cerrar un cambio, actualizar primero los checkboxes de la task y luego generar/actualizar la checklist.
- **Decisiones, observaciones o limpieza menor** van aparte, en texto o lista sin numerar; nunca mezcladas con la checklist ni convertidas en ítems nuevos.
- Si se pide una checklist que no es de fase, usar la misma estructura: una lista ordenada según la fuente, solo `[x]`/`[ ]`, sin agrupar por estado.

Plantilla:

```markdown
## Checklist Fase NN — fuente: `docs/tasks/phase-NN-*.md` (ref. `<commit>`)

### Tareas atómicas

1. [x] Tarea principal completada.
2. [ ] Tarea principal pendiente.
   1. [x] Sub-bullet completo de la task.
   2. [ ] *(parcial: qué falta)*

### Verificación

- [x] V1 ...
- [ ] V2 ...

### Definition of Done

- [x] D1 ...
- [ ] D2 ...
```

## Postman — sincronización con el repositorio

- Los exports versionados en `postman/collections/` y `postman/environments/` son la fuente de verdad del repositorio para la colección y el environment activos en Postman. Mantener ambos lados sincronizados; no dejar un cambio solo en la aplicación o solo en Git.
- Antes de modificar cualquiera de los dos, leer los archivos locales y obtener el estado más reciente de la colección/environment activos. No importar una copia local antigua encima de cambios remotos ni crear una colección duplicada.
- Flujo preferido: editar los exports del repositorio, importar/actualizar esos mismos recursos en Postman y volver a leerlos para comprobar que coinciden. Si se hace un cambio primero en Postman, exportar la colección y/o environment actualizados a los archivos correspondientes en el mismo cambio de trabajo y revisar el diff.
- Si existen cambios distintos en Postman y en Git, conciliarlos explícitamente antes de sobrescribir cualquiera de los lados; al terminar, ambos deben reflejar la versión acordada.
- Al cambiar requests, revisar también scripts, cuerpos, headers, orden de carpetas y variables relacionadas. Al cambiar variables, conservar sus nombres, scopes y descripciones, y actualizar el export del environment junto con la colección cuando corresponda.
- No versionar secretos, credenciales, AWS account IDs ni endpoints reales. Mantener vacío `baseUrl` en el environment exportado y configurarlo localmente en Postman; mantener vacías también las variables de runtime que se completan al enviar requests.
- Validar que los exports JSON parseen correctamente y verificar mediante lectura posterior que Postman conserva el cambio. La sincronización no requiere ejecutar requests; no correr POSTs de creación solo para comprobar exports, porque crean pedidos en `dev`.
- Archivos actuales: `postman/collections/Orders API - AWS Serverless (dev).postman_collection.json` y `postman/environments/Orders API - dev.postman_environment.json`. La guía de importación está en `postman/README.md`.

## Flujo de trabajo por fase

1. Leer `docs/STATE.md`, la task de la fase y las secciones de spec enlazadas.
2. **Spec-first:** si la fase agrega o cambia comportamiento, actualizar primero `docs/spec/` (contratos OpenAPI/JSON Schema, modelo de datos, etc.) y los criterios de aceptación.
3. Implementar código/IaC, compilar Lambdas, ejecutar `gofmt`/`go test` (código de aplicación). Para **Terraform**, entregar los comandos bash (`init`, `fmt`, `validate`, `plan`, `apply`, `destroy`) y esperar a que el usuario los ejecute y comparta la salida; solo ejecutar comandos de Terraform si el usuario lo autoriza explícitamente.
4. Verificar con el checklist de la task; marcar checkboxes y completar la sección **Resultado y evidencia**.
5. Actualizar `docs/STATE.md`, `docs/spec/iam-matrix.md` y `docs/plan/costs-and-risks.md` si cambiaron; crear/actualizar ADR si se tomó una decisión.
6. Commit + tag `phase-NN` (cuando el repo Git esté inicializado en Fase 0). Destruir recursos de práctica si corresponde.
7. Entregar el resumen de la fase y detenerse.

## Fuentes de verdad

| Pregunta | Archivo |
|---|---|
| ¿Dónde estamos y qué sigue? | `docs/STATE.md` |
| ¿Cómo está diseñado y por qué? | `docs/plan/architecture.md`, `docs/adr/` |
| ¿Cómo fluye y qué recursos se relacionan? | `docs/ARCHITECTURE.md`, `docs/diagrams/` |
| ¿En qué orden y a qué costo? | `docs/plan/phases.md`, `docs/plan/costs-and-risks.md` |
| ¿Qué debe hacer el sistema? | `docs/spec/requirements.md`, `docs/spec/domain-model.md` |
| ¿Cuál es el contrato HTTP? | `docs/spec/api/openapi.yaml` |
| ¿Cuáles son los eventos? | `docs/spec/events/envelope.schema.json`, `docs/spec/events/events.md` |
| ¿Cómo se modelan los datos? | `docs/spec/data-model.md` |
| ¿Cómo funciona la saga? | `docs/spec/saga.md` |
| ¿Qué permisos tiene cada rol? | `docs/spec/iam-matrix.md` |
| ¿Qué tareas tiene la fase? | `docs/tasks/phase-NN-*.md` |
| ¿Cómo destruir o diagnosticar? | `docs/runbooks/` |

## Entorno de referencia

- Región detectada en `~/.aws/config`: `us-east-2` (confirmar en AWS Settings si aplica; parametrizar por variable).
- Cuenta en plan `FREE` con créditos de aprendizaje (consultado 2026-12-17: ~USD 177.83 restantes, vencimiento 2027-05-27). El consumo descuenta créditos; no hay cobro de bolsillo mientras el plan siga activo.
- Herramientas detectadas en el entorno Linux: Terraform 1.17.3, Go 1.27.3, AWS CLI 2.42.5, jq 1.8.1. El usuario trabaja en Windows 11 + WSL Ubuntu. Las versiones exactas de providers se fijan en Fase 0.
