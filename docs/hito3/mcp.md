# Servidor MCP - Hito 3

## Arquitectura

El servidor MCP se encuentra integrado en la API
principal de reservas deportivas.

Ruta: /mcp

SDK: github.com/modelcontextprotocol/go-sdk v1.8.0

Transporte: Streamable HTTP sin sesiones persistentes.

## Autenticacion

Authorization: Bearer TOKEN_JWT

Roles autorizados:

- Administrador
- Cliente

Los proveedores no pueden acceder al servidor MCP.

## Herramientas

| Herramienta | Funcion |
|---|---|
| mis_reservas | Listar reservas autorizadas |
| ver_reserva | Consultar una reserva |
| reservar | Crear una reserva pendiente |
| cambiar_estado | Confirmar o cancelar como administrador |

## Seguridad

Las herramientas reutilizan el servicio de reservas.

La identidad del usuario se obtiene del JWT.

No se acepta la identidad del usuario como argumento
de las herramientas.

Se registran las operaciones mediante slog.

## Pruebas realizadas

- Acceso sin token: HTTP 401.
- Token invalido: HTTP 401.
- Proveedor: HTTP 403.
- Descubrimiento de cuatro herramientas: correcto.
- Listado de reservas: correcto.
- Consulta de reserva propia: correcta.
- Consulta de reserva ajena: denegada.
- Cambio de estado no autorizado: denegado.
- Reserva sin modificaciones tras operacion prohibida.

## Evidencias

- capturas/06-seguridad-mcp.txt
- capturas/07-herramientas-mcp.txt

## Pendientes de validacion

- Creacion de reservas mediante MCP.
- Cambio de estado autorizado.
- Transporte HTTP con JWT valido.
- Notificaciones WebSocket originadas desde MCP.
- Prueba mediante MCP Inspector.
- Despliegue HTTPS.

## Uso de inteligencia artificial

Se utilizo ChatGPT como apoyo en la implementacion,
documentacion y pruebas del servidor MCP.
