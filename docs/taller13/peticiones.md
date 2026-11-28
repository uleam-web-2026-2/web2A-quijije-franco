# Seis peticiones · antes y después de WebSocket

Los códigos deben mantenerse iguales. La columna de Hito 2 refleja la hoja de demostración; la columna actual se verifica en `TestFlujoDemostracionReservas` y en la colección Bruno ejecutada con CLI 4.4.0.

| Petición | Hito 2 | Con WebSocket |
|---|---:|---:|
| `GET /reservas` sin token | 401 | 401 |
| `POST /login` como administrador | 200 | 200 |
| `GET /reservas` con token | 200 | 200 |
| `PATCH /reservas/{id}/estado` como cliente | 403 | 403 |
| `PATCH /reservas/{id}/estado` como administrador, `confirmada` | 200 | 200 |
| Repetir la transición a `confirmada` | 422 | 422 |

La petición 0 de preparación crea una reserva y no forma parte de estas seis. La colección pasó sus siete pruebas: preparación HTTP 201 y las seis peticiones de la tabla. Para la evidencia del navegador se crearon dos reservas separadas como Ana (cliente, pago pendiente) y el administrador canceló ambas; los dos `PATCH` respondieron HTTP 200. Ana recibió ambos `estado_cambiado` y Eva, conectada en otra página, no recibió ninguno. Las capturas están en [avisos_ana_ventana.png](./avisos_ana_ventana.png) y [avisos_eva_ventana.png](./avisos_eva_ventana.png).

La salida sanitizada de Bruno está en [prueba_bruno.txt](./prueba_bruno.txt). La explicación de la validación del navegador está en [pendientes.md](./pendientes.md).
