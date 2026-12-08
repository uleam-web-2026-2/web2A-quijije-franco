#!/bin/sh
set -eu

psql -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname postgres \
    -v clave_pagos="$CLAVE_PAGOS" \
    -v clave_cola="$CLAVE_COLA" <<'SQL'

CREATE ROLE pagos_app LOGIN
PASSWORD :'clave_pagos'
NOSUPERUSER NOCREATEDB NOCREATEROLE;

CREATE ROLE pagos_cola LOGIN
PASSWORD :'clave_cola'
NOSUPERUSER NOCREATEDB NOCREATEROLE;

CREATE DATABASE pagos;

GRANT CONNECT ON DATABASE pagos TO pagos_app;

GRANT CONNECT ON DATABASE reservas_deportivas TO pagos_cola;

SQL

psql -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname reservas_deportivas \
    -f /migraciones/001_init.sql

psql -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname reservas_deportivas \
    -f /migraciones/002_pagos.sql

psql -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname reservas_deportivas <<'SQL'

GRANT USAGE ON SCHEMA cola TO pagos_cola;

GRANT SELECT, INSERT, UPDATE
ON cola.mensajes TO pagos_cola;

GRANT USAGE, SELECT
ON ALL SEQUENCES IN SCHEMA cola TO pagos_cola;

SQL

psql -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname pagos \
    -f /migraciones-pagos/001_init.sql

psql -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname pagos <<'SQL'

GRANT USAGE ON SCHEMA public TO pagos_app;

GRANT SELECT, INSERT, UPDATE
ON public.cobros TO pagos_app;

GRANT SELECT
ON public.cupones TO pagos_app;

SQL


psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname reservas_deportivas -v clave_api="$CLAVE_API" <<'SQL'

CREATE ROLE reservas_app LOGIN
PASSWORD :'clave_api'
NOSUPERUSER NOCREATEDB NOCREATEROLE;

GRANT CONNECT ON DATABASE reservas_deportivas TO reservas_app;

GRANT USAGE ON SCHEMA public, cola TO reservas_app;

GRANT SELECT ON ALL TABLES IN SCHEMA public TO reservas_app;

GRANT INSERT, UPDATE ON public.reservas, public.pagos, public.solicitudes_pago TO reservas_app;

GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO reservas_app;

GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public, cola TO reservas_app;

SQL

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname reservas_deportivas <<'SQL'
GRANT INSERT ON public.usuarios, public.clientes TO reservas_app;
GRANT USAGE, SELECT ON SEQUENCE public.usuarios_usuario_id_seq, public.clientes_cliente_id_seq TO reservas_app;
SQL


psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname reservas_deportivas <<'SQL'
GRANT INSERT ON public.solicitudes, public.ofertas TO reservas_app;
SQL

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname reservas_deportivas -f /migraciones/003_conversion.sql

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname reservas_deportivas <<'SQL'
GRANT SELECT, INSERT, UPDATE ON public.eventos_conversion TO reservas_app;
SQL


psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname reservas_deportivas <<'SQL'
GRANT UPDATE ON public.solicitudes TO reservas_app;
SQL


psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname reservas_deportivas -f /migraciones/004_pagos_manuales.sql
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname reservas_deportivas -f /migraciones/005_deuna.sql
