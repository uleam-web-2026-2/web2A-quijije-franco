# Decisiones del Hito 2

## Correcciones respecto al Hito 1

| Archivo | Cambio | Justificación |
|---|---|---|
| `internal/modelos/modelos.go` | Se añadieron los diez structs y `Usuario.Rol`. | La ficha no incluía rol en el struct, pero la rúbrica exige permisos; el rol pertenece a la cuenta y no agrega una entidad de negocio. |
| `internal/db/migrations/001_init.sql` | Se crearon las diez tablas con FK, unicidad y checks. | La ficha exige relaciones y estados persistidos; `IF NOT EXISTS` evita borrar datos. |
| `internal/reservas/estado.go` | Se centralizó la máquina de estados de Reserva. | La regla no depende de HTTP y una transición prohibida devuelve 422 en el handler. |
| `main.go` | Se reemplazó la demostración de tickets por Reserva y se dejaron de registrar `/tickets` y `/explotar`. | El negocio oficial es la subasta inversa deportiva, no mesa de ayuda. El código heredado queda sin rutas activas. |
| `docs/openapi.yaml` | Las entidades sin endpoint llevan `(plan)`. | La rúbrica pide contrato completo sin programar CRUD prematuro. |

## Semana 8 · estructura

La entidad principal es Reserva y está dividida en:

- `internal/httpapi/`: decodifica HTTP, valida forma, traduce errores y responde JSON.
- `internal/reservas/servicio.go`: caso de uso y coordinación del repositorio.
- `internal/reservas/estado.go`: regla pura de transiciones, sin `net/http` ni base de datos.
- `internal/reservas/repositorio.go`: interfaz y repositorio en memoria para pruebas/demostración.
- `internal/db/`: conexión opcional a PostgreSQL y migración idempotente.

Así el handler no consulta la base y la regla de negocio puede probarse sin servidor. Cambiar el repositorio no obliga a cambiar HTTP ni la máquina de estados.

## Decisiones de negocio

La comisión se calcula al crear la reserva como 10% del monto acordado y el proveedor recibe el 90%, conforme a la ficha. La reserva inicia `pendiente`, pasa a `confirmada` solo mediante el rol administrador y un Pago asociado en estado `verificado`. Pago inexistente, pendiente o rechazado produce HTTP 422. La cancelación se permite al administrador o al cliente propietario, respetando la hora de inicio; el completado se expone como operación interna del sistema cuando ya pasó `fin`.

`CompletarVencidas` contiene la operación de sistema para completar reservas confirmadas cuyo `fin` ya pasó. El planificador periódico que la invoque queda fuera del alcance del Hito 2; no se permite que un usuario fuerce manualmente la transición con un token normal.

## Actualización de la ficha para Hito 2

La ficha conserva las diez entidades y sus relaciones. Se documenta aquí, y debe mantenerse también en la sección 7 de la ficha, que Reserva es la entidad principal demostrada porque es la entidad con máquina de estados; Solicitud y Oferta permanecen como flujo de negocio y sus endpoints no implementados están marcados `(plan)`. Esta elección no elimina Solicitud, Oferta ni Pago.

El cambio de Reserva a `confirmada` no es solo una autorización de rol: el servicio consulta Pago por `oferta_id` y exige `estado = verificado`. Las rutas heredadas `/tickets` y `/explotar` se retiraron de la API de reservas para no mezclar el ejemplo de mesa de ayuda con el negocio deportivo.

# Decisiones del Hito 3

## Arquitectura de pagos

Se implemento un microservicio independiente en Go,
ubicado en el directorio pagos/.

La API principal administra las reservas y las
solicitudes de pago. El microservicio procesa los
cobros mediante una pasarela simulada.

## Comunicacion asincrona

Se utiliza PostgreSQL como cola persistente de mensajes.

Los eventos utilizados son:

- cobro_pedido
- cobro_resuelto

La API responde HTTP 202 sin esperar el resultado
del microservicio.

Los consumidores utilizan FOR UPDATE SKIP LOCKED
para coordinar el procesamiento de mensajes.

## Idempotencia

Cada solicitud posee una clave unica.

La tabla cobros utiliza esta clave como llave primaria
para evitar registros duplicados.

Los resultados terminales pueden publicarse nuevamente
sin repetir el cobro en el flujo normal.

## Estados

Una solicitud de pago puede estar pendiente,
aprobada o rechazada.

Un pago aprobado cambia la reserva a pagada.

Un pago rechazado permite realizar otro intento
mientras la reserva siga siendo pagable.

## WebSocket

Se implementaron los eventos:

- reserva_estado_actualizado
- pago_aprobado
- pago_rechazado

Las notificaciones se restringen al administrador
y al propietario autorizado de la reserva.

## Seguridad

Se utilizan JWT, consultas parametrizadas,
control de propietarios y limitacion de solicitudes.

El microservicio dispone de los roles pagos_app
y pagos_cola con permisos restringidos.

No se almacenan tarjetas completas en la tabla cobros.
La pasarela utiliza exclusivamente tarjetas de prueba.

## Docker

Docker Compose administra tres servicios:

- db: PostgreSQL
- api: API principal
- pagos: microservicio de cobros

El script docker/init/01-inicializar.sh automatiza
la creacion inicial de bases, tablas y permisos.

Se verifico una instalacion con un volumen independiente
sin eliminar la base de datos original.

## Resiliencia

Se comprobo que la API permanece disponible cuando
el microservicio de pagos se detiene.

Los mensajes pendientes se procesan cuando
el microservicio vuelve a estar disponible.

## Limitaciones pendientes

La pasarela es simulada y no realiza cargos reales.

Se debe verificar el analisis de vulnerabilidades
en GitHub Actions y los eventos WebSocket en ejecucion.

La API principal todavia requiere separar los permisos
de migracion y los permisos de ejecucion.

Se debe revisar la recuperacion concurrente de cobros
interrumpidos y la distribucion de descuentos.

## Uso de inteligencia artificial

Se utilizo ChatGPT como apoyo para implementar,
revisar, documentar y probar los componentes del Hito 3.


## Hito 3 - Decisiones complementarias

### Cliente web

Se eligio React y Vite para proporcionar acceso desde
computadoras y dispositivos moviles mediante el navegador.

El cliente consume la API REST y los reportes GraphQL.
La logica de negocio y los permisos permanecen en el servidor.

### Despliegue

Se utiliza Render para alojar los servicios y Neon para
la persistencia de datos mediante PostgreSQL.

La comunicacion publica utiliza HTTPS.

Los servicios gratuitos pueden presentar arranques en frio.

### GraphQL

Se utiliza GraphQL para reportes administrativos que
requieren consultar diferentes indicadores.

Se limita la profundidad a ocho niveles y se restringe
el acceso al rol administrador.

### MCP

Se utiliza el SDK oficial de Go con transporte Streamable HTTP.

Las herramientas reutilizan los servicios de negocio.
La identidad y los permisos se validan en el servidor.

### Inteligencia artificial

Se implementaron adaptadores para Gemini y Groq.

El proveedor se selecciona mediante variables de entorno.
Las claves permanecen exclusivamente en el servidor.

Se aplican limites de solicitudes y tiempo de espera.
No se envian datos personales al modelo.

### Privacidad y conversiones

El registro no solicita cedula ni telefono.

La referencia de origen se conserva para medir conversiones.
Google Analytics requiere consentimiento del visitante.

Los pagos son exclusivamente simulados.

### Contrato publico

OpenAPI describe las operaciones implementadas.
Redocly permite validar y generar la documentacion HTML.

### Limitaciones actuales

El WebSocket fue probado mediante un cliente autenticado.
La integracion automatica con el navegador sigue pendiente.

Las conversiones tecnicas no equivalen a conversiones
organicas de usuarios externos.

La recuperacion concurrente de cobros y la distribucion
de descuentos requieren revision adicional.

