# GraphQL - Hito 3

## Arquitectura

GraphQL se encuentra integrado en la API principal de
reservas deportivas, reutilizando el servicio de reservas,
la autenticacion JWT y PostgreSQL.

## Endpoint

POST /graphql

Content-Type: application/json

Authorization: Bearer TOKEN

## Tecnologia

- Go.
- graphql-go v0.8.1.
- PostgreSQL.
- Docker Compose.
- JWT.

## Reportes implementados

### resumenReservas

Permite consultar:

- Total de reservas.
- Reservas pendientes.
- Reservas confirmadas.
- Reservas pagadas.
- Reservas canceladas.
- Reservas completadas.

### resumenFinanciero

Permite consultar:

- Cantidad de reservas pagadas.
- Monto acordado.
- Comision acordada.
- Monto acordado para proveedores.

Los valores corresponden a los montos acordados de las
reservas pagadas, no al efectivo cobrado tras descuentos.

## Seguridad

- Autenticacion JWT obligatoria.
- Acceso exclusivo para administradores.
- Profundidad maxima de 8 niveles.
- Maximo de 100 campos por documento.
- Limite de lectura del cuerpo de 16 KB.
- Fragmentos nombrados no permitidos.
- Operaciones de consulta sin modificaciones de datos.

## Resultados de integracion

Ambos reportes fueron ejecutados correctamente mediante
HTTP y contrastados directamente con PostgreSQL.

- Total de reservas: 4.
- Reservas confirmadas: 2.
- Reservas pagadas: 2.
- Monto acordado de reservas pagadas: 90 USD.
- Comision acordada: 9 USD.
- Monto acordado para proveedores: 81 USD.

## Archivos

- internal/reportes/graphql.go
- graphql_test.go
- docs/esquema.graphql
- cliente/consultas/resumen-reservas.graphql
- cliente/consultas/resumen-financiero.graphql

## Evidencias

- capturas/11-graphql-pruebas.txt
- capturas/12-graphql-reportes.txt

## Pendientes

- Integracion visual de los reportes en el cliente web.
- Validacion mediante HTTPS en produccion.

## Uso de inteligencia artificial

Se utilizo ChatGPT como apoyo para la implementacion,
generacion de pruebas y documentacion de GraphQL.
