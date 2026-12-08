# Hito 3 - SportMatch

Aplicaciones Web II - ULEAM 2026-2

Proyecto: Sistema de reservas deportivas.

## 1. Direcciones y acceso

| Servicio | Direccion |
|---|---|
| API | https://sportmatch-api-95ip.onrender.com |
| Pagos | https://sportmatch-pagos.onrender.com |
| Cliente | https://sportmatch-cliente.onrender.com |
| MCP | https://sportmatch-api-95ip.onrender.com/mcp |
| Contrato | https://sportmatch-cliente.onrender.com/api.html |
| OpenAPI | https://sportmatch-cliente.onrender.com/openapi.yaml |
| Privacidad | https://sportmatch-cliente.onrender.com/privacidad.html |
| Registro | POST /registro |

Los siete recursos publicos comprobados respondieron HTTP 200.

### Usuarios de demostracion

| Rol | Usuario de ejemplo local |
|---|---|
| Administrador | admin@reservas.local |
| Cliente | cliente-demo@reservas.local |
| Segundo cliente | cliente2@reservas.local |

Las credenciales de produccion se proporcionan durante la demostracion. No se publican secretos.

Cambio de estado:

PATCH /reservas/{id}/estado

Cuerpo: {"estado":"confirmada"}

Rol autorizado: admin.

La misma operacion con rol cliente devuelve HTTP 403.

## 2. El cliente

Aplicacion web desarrollada con React y Vite.

Se eligio una aplicacion web por su facilidad de acceso desde computadoras y dispositivos moviles, sin instalar programas adicionales.

Instalacion local:

- cd cliente
- npm ci
- npm run dev

| Pantalla | Rol | API | Carga | Sin datos | Error |
|---|---|---|---|---|---|
| Inicio de sesion | Publico | POST /login | Ingresando... | No aplica | Correo o contrasena incorrectos. |
| Registro | Publico | POST /registro | Ver Registro.jsx | No aplica | Mensaje de validacion |
| Mis reservas | Cliente | GET /reservas | Cargando reservas... | No tienes reservas registradas. | Mensaje de API |
| Nueva reserva | Cliente | GET /canchas, POST /reservas/directa | Ver NuevaReserva.jsx | Segun disponibilidad | Mensaje de API |
| Pago | Cliente | GET y POST /reservas/{id}/pago | Ver Pago.jsx | Sin solicitud de pago | Mensaje de API |
| Recomendaciones | Cliente | POST /ia/recomendar | Ver Inteligencia.jsx | No aplica | Mensaje de API |
| Administracion | Admin | GET /reservas, PATCH /reservas/{id}/estado | Cargando reservas... | No tienes reservas registradas. | Mensaje de API |
| Reportes | Admin | POST /graphql | Ver Reportes.jsx | Segun resultado | Mensaje de API |

El cliente utiliza componentes dentro de una aplicacion de pagina unica.

## 3. Matriz rol x ruta

| Ruta | Sin sesion | Cliente | Admin |
|---|---|---|---|
| GET /salud | 200 | 200 | 200 |
| POST /login | Permitido | Permitido | Permitido |
| POST /registro | Permitido | Permitido | Permitido |
| GET /canchas | 401 | 200 | Ver contrato |
| GET /reservas | 401 | Propias | Todas |
| GET /reservas/{id} | 401 | Propia | Permitido |
| POST /reservas | 401 | 201 | 201 |
| POST /reservas/directa | 401 | 201 | 403 |
| PATCH /reservas/{id}/estado | 401 | 403 | 200/422 |
| POST /reservas/{id}/pago | 401 | Propia | 403 |
| GET /reservas/{id}/pago | 401 | Propia | Ver contrato |
| POST /graphql | 401 | 403 | 200 |
| POST /ia/recomendar | 401 | 200 | 403 |
| POST /mcp | 401 | Segun herramienta | Segun herramienta |
| GET /ws | 401 | Permitido | Permitido |

Los permisos de propiedad se comprueban en el servidor.

Contrato: docs/openapi.yaml.

## 4. Los mensajes de pagos

La API y el microservicio de pagos se comunican mediante una cola persistente en PostgreSQL.

Tabla: cola.mensajes.

| Mensaje | Publicador | Consumidor |
|---|---|---|
| cobro_pedido | API | Pagos |
| cobro_resuelto | Pagos | API |

Campos del pedido: clave, reserva_id, monto, cupon y tarjeta de prueba.

Campos del resultado: clave, reserva_id, estado, monto_cobrado y motivo.

La clave de idempotencia identifica cada solicitud de cobro.

Pruebas:

- TestMismoPagoDosVecesSeCobraUnaVez
- TestPostgresClaveUnica
- TestTarjetaRechazada

Se verifico la recuperacion de pagos pendientes al reiniciar el microservicio.

La pasarela es simulada y no realiza cobros reales.

## 5. Los avisos del WebSocket

Direccion: wss://sportmatch-api-95ip.onrender.com/ws

| Evento | Momento |
|---|---|
| reserva_estado_actualizado | Cambio de estado |
| pago_aprobado | Aprobacion del pago |
| pago_rechazado | Rechazo del pago |

Los avisos se filtran por identidad, propiedad y rol.

La conexion requiere autenticacion.

Se comprobo la recepcion de avisos mediante un cliente WebSocket de prueba.

Conexion WebSocket verificada desde el navegador en produccion. Pendiente comprobar la recepcion automatica de eventos sin recargar.

Evidencia: hito3/capturas/10-mcp-escritura-websocket.txt.

## 6. Los reportes de GraphQL

Endpoint: POST /graphql.

Rol autorizado: admin.

Consulta 1:

    { resumenReservas { total pendientes confirmadas pagadas canceladas completadas } }

Consulta 2:

    { resumenFinanciero { reservasPagadas montoAcordado comisionAcordada montoProveedorAcordado } }

Limites:

- Profundidad maxima: 8.
- Maximo de campos: 100.
- Cuerpo maximo: 16 KB.

Los reportes financieros utilizan montos acordados, no ingresos efectivos despues de descuentos.

Esquema: docs/esquema.graphql.

Consultas: cliente/consultas/.

Evidencias: hito3/capturas/11-graphql-pruebas.txt y 12-graphql-reportes.txt.

## 7. El servidor MCP

Endpoint: https://sportmatch-api-95ip.onrender.com/mcp

SDK oficial de Go, version 1.8.0.

Transporte Streamable HTTP.

| Herramienta | Operacion | Permisos |
|---|---|---|
| mis_reservas | Consultar reservas | Cliente y admin |
| ver_reserva | Consultar una reserva | Propietario o admin |
| reservar | Crear reserva | Segun permisos del servicio |
| cambiar_estado | Modificar estado | Admin |

Ejemplo de consulta: mis_reservas con argumentos {}.

Ejemplo de cambio: cambiar_estado con argumentos {"id":12,"estado":"confirmada"}.

Las herramientas reutilizan el servicio de negocio y la identidad autenticada.

No se exponen consultas SQL arbitrarias, credenciales ni operaciones administrativas de base de datos.

Evidencia publica: hito3/capturas/publico-mcp.txt.

### Inteligencia artificial

Funcion: recomendaciones deportivas.

Endpoint: POST /ia/recomendar.

Rol: cliente.

Proveedores:

- Gemini: gemini-flash-lite-latest.
- Groq: openai/gpt-oss-20b.

Variable de seleccion: IA_PROVEEDOR.

Limite: 20 solicitudes por usuario por hora.

Tiempo de espera: 10 segundos.

Respuesta alternativa si el proveedor falla.

## 8. El embudo

Red social: Facebook.

Fecha de publicacion: 6 de diciembre de 2026.

Enlace difundido:

https://sportmatch-cliente.onrender.com/?ref=facebook

Cupon: BIENVENIDA10.

Descuento: 10 por ciento.

Analitica externa: Google Analytics 4, con consentimiento.

| Indicador | Base de datos | Google Analytics | Facebook |
|---|---|---|---|
| Llegadas | Registro tecnico de prueba | Pendiente consolidar | Pendiente |
| Registros | 1 cuenta de prueba con referencia Facebook | Pendiente | No aplica |
| Conversiones | 1 cuenta de prueba | Pendiente | Pendiente |
| Usuarios externos confirmados | Pendiente verificar | Pendiente | Pendiente |

Se verificaron dos pagos simulados de 22.50 USD cada uno utilizando el cupon.

La prueba tecnica no se presenta como conversion de un usuario externo.

Evidencias: hito3/red_social/.

## 9. El cambio anunciado

Se implementaron los nueve criterios del cambio del cliente en una rama independiente, conservando la entrega original del domingo.

- Rama: cambio-del-cliente.
- Pull request: https://github.com/uleam-web-2026-2/web2A-quijije-franco/pull/1
- Estado: abierto, sin fusionar.
- Base del domingo a las 08:00: 47ac6b4.
- Entrega final del domingo: 1e67e61.
- Prediccion inicial: f07efde.
- Implementacion de criterios 8 y 9: 22f5846.
- Marcador independiente previo a DeUna: 14d999e.
- Implementacion final: 867499e.

### Comparacion de archivos predichos y modificados

| Predicho | Tocado de verdad |
|---|---|
| internal/reservas/pagos.go | Si |
| internal/reservas/pagar.go | Si |
| internal/reservas/pagos_sql.go | Si |
| internal/reservas/pagos_manual_sql.go | Si |
| internal/reservas/estado_sql.go | Si |
| internal/httpapi/pagos.go | Si |
| internal/db/migrations/004_pagos_manuales.sql | Si |
| internal/db/postgres.go | Si |
| docker/init/01-inicializar.sh | Si |
| main.go | Si |
| criterios_8_9_test.go | Si |
| .github/workflows/pruebas-hito3.yml | Si |
| docs/openapi.yaml | Si |

### Resultados de la prediccion

- Archivos predichos incluyendo documentacion: 13.
- Archivos predichos evaluables: 12.
- Archivos evaluables modificados hasta el marcador: 12.
- Precision de la prediccion: 100%.
- Archivos predichos utilizados: 100%.
- El microservicio pagos/ no fue modificado.

La medicion corresponde exclusivamente a los criterios 8 y 9, excluyendo documentacion y considerando los archivos afectados por dichos criterios.

Las modificaciones de ia_test.go y mcp_url_test.go pertenecen a la entrega del domingo y no a la implementacion posterior del cambio del cliente.

### Validacion funcional

| Criterio | Resultado |
|---|---|
| 1. Referencia unica DeUna | Verificado |
| 2. Confirmacion exclusiva del administrador | Prueba aprobada |
| 3. Reserva pagada y notificacion | Pago y evento probados; demostracion WebSocket en vivo pendiente |
| 4. Prevencion de pagos duplicados | Prueba aprobada |
| 5. Vencimiento DeUna de 24 horas | Prueba aprobada |
| 6. Reintento de pago vencido | Verificado |
| 7. Reporte GraphQL por metodo | Verificado |
| 8. Pago en efectivo | Prueba aprobada |
| 9. Anulacion de pagos pendientes | Prueba aprobada |

### Evidencias

- Pruebas automatizadas: PASS.
- Tiempo de ejecucion: 6,122 segundos.
- Codigo de salida: 0.
- GitHub Actions: exitoso para el commit 867499e.
- Evidencias disponibles en docs/hito3/cambio-cliente/.
- Reporte GraphQL: 5 pagos con tarjeta, 1 en efectivo y 3 con DeUna.
- Total de pagos aprobados en la demostracion: 9.

Los pagos son simulados y no representan transacciones monetarias reales.


## 10. Recuadro de cumplimiento

- [x] Servicios publicados con HTTPS.
- [x] Contrato validado con Redocly y sin rutas planificadas.
- [ ] Verificacion completa del cliente de los dos roles.
- [ ] Validacion final de las cinco pruebas y consentimientos.
- [ ] Embudo consolidado con analitica externa.
- [x] Pagos separado mediante cola.
- [x] Recuperacion de pagos pendientes y prueba de idempotencia.
- [x] WebSocket autenticado probado directamente.
- [x] Reportes GraphQL con limites.
- [x] Pruebas de 401, 403, CORS y 429.
- [x] IA desde el servidor con dos proveedores.
- [x] Servidor MCP con permisos del usuario.
- [x] Pull request del cambio anunciado.
- [x] Pruebas Hito 3 #51 y Seguridad Hito 3 #49 exitosas en commit 7d3edd6.

## Declaracion de uso de inteligencia artificial

Se utilizo ChatGPT como apoyo para el desarrollo del codigo, generacion de pruebas, correccion de errores, documentacion y preparacion de evidencias.

Los resultados de las pruebas y los datos de uso deben corresponder a ejecuciones reales.



## Actualizacion de metricas

Al cierre se registro un usuario activo, una primera
visita y una visualizacion en Google Analytics.

Facebook registro dos reacciones y cero comentarios.
No se dispone de clics ni atribucion confirmada.

Evidencias en hito3/red_social/ y hito3/capturas/.



## 11. Verificaciones finales del domingo

Fecha: 6 de diciembre de 2026.

### Contrato HTTP

Se incorporaron las doce operaciones pendientes:

| Metodo | Ruta |
|---|---|
| GET | /usuarios |
| GET | /clientes |
| GET | /proveedores |
| GET | /complejos |
| GET | /ofertas |
| GET | /pagos |
| GET | /solicitudes |
| POST | /solicitudes |
| GET | /solicitudes/{id} |
| PUT | /solicitudes/{id} |
| DELETE | /solicitudes/{id} |
| POST | /solicitudes/{id}/ofertas |

El contrato OpenAPI fue actualizado y validado con Redocly.

Las siete consultas administrativas respondieron HTTP 200
en produccion con autenticacion de administrador.

Las rutas protegidas rechazaron peticiones sin token con HTTP 401.

Las operaciones de escritura requieren pruebas funcionales adicionales.

### Seguridad

- Gitleaks: cero hallazgos en el codigo escaneado.
- Codigo de salida: 0.
- Claves de ejemplo de IA sin valores reales.
- Clave JWT de pruebas generada dinamicamente.
- Pruebas de Go aprobadas.
- Los hallazgos historicos requieren clasificacion independiente.

### WebSocket

Conexion autenticada comprobada en el navegador de produccion.

Evidencia: hito3/capturas/28-websocket-publico.png.

### Evidencias adicionales

- hito3/capturas/25-rutas-publicas.txt
- hito3/capturas/26-gitleaks-codigo.txt
- hito3/capturas/27-rutas-admin.txt
- hito3/capturas/28-websocket-publico.png

### Pendientes reconocidos

- Confirmacion final de permisos de Neon.
- Pruebas funcionales de escritura.
- Actualizacion automatica del navegador mediante eventos.
- Confirmacion del consentimiento pendiente.
- Conversiones externas verificadas.
- Confirmacion de CI del ultimo commit.
- Cambio del cliente en su rama independiente.
