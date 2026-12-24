# Postman

Esta carpeta contiene una exportación importable de la colección y el environment de `dev`.

## Importar en Postman

1. Importa `collections/Orders API - AWS Serverless (dev).postman_collection.json`.
2. Importa `environments/Orders API - dev.postman_environment.json`.
3. Selecciona el environment **Orders API - dev** antes de enviar requests.

La carpeta **Prueba de idempotencia (orden 1-2-3)** se ejecuta manualmente en ese orden: crear, replay y conflicto. No vuelvas a ejecutar el paso 1 entre los pasos 2 y 3. **POST - Crear pedido normal** es independiente y utiliza un payload y variables separados.

Configura `baseUrl` localmente en el environment importado con el endpoint del stage `dev`; el export no incluye la URL real. Los valores de las claves y los IDs comienzan vacíos; los scripts de los requests los generan o guardan automáticamente. Los requests no se ejecutan al importar.
