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

## Validacion de integracion

- Inicializacion HTTP autenticada: HTTP 200.
- Notificacion de inicializacion: HTTP 202.
- Descubrimiento de cuatro herramientas: correcto.
- Consultas y filtros con PostgreSQL: correcto.
- Segundo cliente sin acceso a reservas ajenas.
- Creacion de reserva 8 mediante MCP: correcto.
- Oferta utilizada: 9.
- Monto acordado: 60 USD.
- Comision: 6 USD.
- Monto del proveedor: 54 USD.
- Confirmacion mediante administrador: correcto.
- Notificacion WebSocket recibida por el cliente.
- Persistencia en PostgreSQL verificada.

## Evidencias adicionales

- capturas/08-mcp-http.txt
- capturas/09-mcp-propiedad.txt
- capturas/10-mcp-escritura-websocket.txt

## Pendientes de validacion

- Prueba mediante MCP Inspector.
- Despliegue HTTPS.

## Uso de inteligencia artificial

Se utilizo ChatGPT como apoyo en la implementacion,
documentacion y pruebas del servidor MCP.

