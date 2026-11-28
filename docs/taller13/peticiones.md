# Seis peticiones · antes y después de WebSocket

Los códigos deben mantenerse iguales. La columna de Hito 2 refleja la hoja de demostración; la columna actual se verifica en `TestFlujoDemostracionReservas` y en las pruebas HTTP del servicio.

| Petición | Hito 2 | Con WebSocket |
|---|---:|---:|
| `GET /reservas` sin token | 401 | 401 |
| `POST /login` como administrador | 200 | 200 |
| `GET /reservas` con token | 200 | 200 |
| `PATCH /reservas/{id}/estado` como cliente | 403 | 403 |
| `PATCH /reservas/{id}/estado` como administrador, `confirmada` | 200 | 200 |
| Repetir la transición a `confirmada` | 422 | 422 |

La petición 0 de preparación crea la reserva y no forma parte de estas seis. Para la evidencia de navegador se creó una reserva separada como Ana (cliente, pago pendiente) y el administrador la canceló; el `PATCH` respondió HTTP 200 y solo Ana recibió `estado_cambiado`. No se reutilizó la petición 0, que prepara una reserva como administrador para poder probar la transición a `confirmada`.

La ejecución de la colección `.bru` con Bruno CLI queda pendiente porque la sintaxis de esa colección no la puede analizar la versión CLI disponible; el detalle está en [pendientes.md](./pendientes.md).
