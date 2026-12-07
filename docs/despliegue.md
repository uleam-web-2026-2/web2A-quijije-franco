# Despliegue publico - SportMatch

## Servicios

- Cliente: https://sportmatch-cliente.onrender.com/
- API: https://sportmatch-api-95ip.onrender.com/
- Salud API: https://sportmatch-api-95ip.onrender.com/salud
- Pagos: https://sportmatch-pagos.onrender.com/salud
- MCP: https://sportmatch-api-95ip.onrender.com/mcp
- Privacidad: https://sportmatch-cliente.onrender.com/privacidad.html

## Infraestructura

Render aloja el cliente, la API y el microservicio de pagos.
Neon proporciona PostgreSQL.
Los servicios publicos utilizan HTTPS.

## Configuracion

API:
PORT, DATABASE_URL, DB_MIGRAR, JWT_SECRET,
ORIGENES_PERMITIDOS y variables del proveedor de IA.

Pagos:
PORT, DATABASE_URL y COLA_URL.

Cliente:
VITE_API_URL.

Las credenciales se configuran como variables de entorno
y no deben publicarse en GitHub.

## Limitaciones

Los servicios gratuitos pueden presentar arranque en frio.
Los pagos utilizan una pasarela de prueba.
Las evidencias se encuentran en docs/hito3/capturas.
