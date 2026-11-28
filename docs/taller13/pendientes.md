# Pendientes del taller 13

## Ejecutar la colección Bruno de Hito 2

- Se intentó ejecutar `docs/hito2_bruno` con Bruno CLI 4.4.0 y el entorno `local`.
- El CLI no pudo analizar los archivos `.bru`: esperaba la sintaxis de bloques actual y rechazó las declaraciones de solicitud de una línea (`get {{baseUrl}}/reservas`, `post ...`) y el bloque `vars` del entorno. No se ejecutó ninguna petición de la colección.
- Pendiente: actualizar o ejecutar la colección con una versión de Bruno compatible y guardar el resultado antes de dar por validada esta evidencia. Las pruebas Go y las pruebas propias de WebSocket se validan por separado.
