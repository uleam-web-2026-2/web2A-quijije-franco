# Prueba de resiliencia e idempotencia

Fecha: 5 de diciembre de 2026.
Entorno: Docker Compose y PostgreSQL local.

Reserva 6:
- Monto original: 4000 centavos.
- Cupon BIENVENIDA10.
- Monto cobrado: 3600 centavos.
- Estado: pagada.

Reserva 7:
- Primer intento: tarjeta rechazada.
- Monto cobrado: 0 centavos.
- La reserva permanecio confirmada.

Resiliencia:
- Se detuvo el microservicio de pagos.
- La API continuo funcionando: HTTP 200 en /salud.
- La solicitud de pago respondio HTTP 202.
- El pago permanecio pendiente.
- Se reinicio el microservicio.
- Tiempo de recuperacion observado: 6.468 segundos.
- Pago aprobado automaticamente por 4500 centavos.
- No fue necesario reenviar la solicitud.

Idempotencia:
- Se duplico manualmente el ultimo cobro_pedido.
- PostgreSQL mantuvo una fila por clave.
- Los ocho mensajes quedaron procesados.
- No se registro un segundo cobro para la misma clave.

Las tarjetas y los cobros son simulados.
