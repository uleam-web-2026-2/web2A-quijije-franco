# Seguridad - Hito 3

## Autenticacion

- JWT firmado mediante HS256.
- Fecha de expiracion obligatoria.
- Autorizacion mediante roles.
- Verificacion de propiedad de reservas.

## Proteccion contra abuso

- Login limitado por direccion IP.
- Cinco solicitudes iniciales permitidas.
- Recuperacion de un intento cada 12 segundos.
- HTTP 429 cuando se supera el limite.
- IA limitada a 20 solicitudes por usuario por hora.

## Base de datos

La API utiliza el usuario reservas_app.

Este usuario no tiene permisos de superusuario,
creacion de roles ni creacion de bases de datos.

Las migraciones se ejecutan durante la inicializacion
de PostgreSQL con el usuario administrador.

La API tiene permisos de lectura, insercion y
actualizacion segun las operaciones autorizadas.

No tiene permiso DELETE sobre reservas.

## Secretos

Las claves privadas se almacenan en variables de entorno.
El archivo .env se encuentra excluido de Git.

## Evidencias

- capturas/17-seguridad-postgresql.txt
- capturas/18-seguridad-pruebas.txt
