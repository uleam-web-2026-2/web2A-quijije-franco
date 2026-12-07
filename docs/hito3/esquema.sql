-- HITO 3 - ESQUEMA DE BASES DE DATOS
-- BASE DE DATOS: reservas_deportivas

CREATE TABLE IF NOT EXISTS usuarios (usuario_id BIGSERIAL PRIMARY KEY,nombre TEXT NOT NULL,correo TEXT NOT NULL UNIQUE,password TEXT NOT NULL,rol TEXT NOT NULL CHECK (rol IN ('cliente','proveedor','admin')));
CREATE TABLE IF NOT EXISTS clientes (cliente_id BIGSERIAL PRIMARY KEY,usuario_id BIGINT NOT NULL UNIQUE REFERENCES usuarios(usuario_id),cedula TEXT NOT NULL UNIQUE,telefono TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS proveedores (proveedor_id BIGSERIAL PRIMARY KEY,usuario_id BIGINT NOT NULL UNIQUE REFERENCES usuarios(usuario_id),ruc TEXT NOT NULL UNIQUE,telefono TEXT NOT NULL,banco TEXT NOT NULL,numero_cuenta TEXT NOT NULL,titular_cuenta TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS complejos (complejo_id BIGSERIAL PRIMARY KEY,proveedor_id BIGINT NOT NULL REFERENCES proveedores(proveedor_id),nombre TEXT NOT NULL,direccion TEXT NOT NULL,ciudad TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS canchas (cancha_id BIGSERIAL PRIMARY KEY,complejo_id BIGINT NOT NULL REFERENCES complejos(complejo_id),tipo TEXT NOT NULL,capacidad INTEGER NOT NULL CHECK(capacidad>0),precio_referencia NUMERIC(10,2) NOT NULL CHECK(precio_referencia>0));
CREATE TABLE IF NOT EXISTS solicitudes (solicitud_id BIGSERIAL PRIMARY KEY,cliente_id BIGINT NOT NULL REFERENCES clientes(cliente_id),fecha_evento TIMESTAMPTZ NOT NULL,duracion_minutos INTEGER NOT NULL,cantidad_personas INTEGER NOT NULL,presupuesto_maximo NUMERIC(10,2) NOT NULL,estado TEXT NOT NULL DEFAULT 'abierta' CHECK(estado IN('abierta','adjudicada','cancelada')));
CREATE TABLE IF NOT EXISTS item_solicitudes (item_id BIGSERIAL PRIMARY KEY,solicitud_id BIGINT NOT NULL REFERENCES solicitudes(solicitud_id),tipo TEXT NOT NULL,cantidad INTEGER NOT NULL,detalle TEXT);
CREATE TABLE IF NOT EXISTS ofertas (oferta_id BIGSERIAL PRIMARY KEY,solicitud_id BIGINT NOT NULL REFERENCES solicitudes(solicitud_id),complejo_id BIGINT NOT NULL REFERENCES complejos(complejo_id),cancha_id BIGINT NOT NULL REFERENCES canchas(cancha_id),monto_total NUMERIC(10,2) NOT NULL,detalle TEXT,vence_en TIMESTAMPTZ NOT NULL,estado TEXT NOT NULL DEFAULT 'pendiente' CHECK(estado IN('pendiente','aceptada','rechazada','vencida')));
CREATE TABLE IF NOT EXISTS reservas (reserva_id BIGSERIAL PRIMARY KEY,oferta_id BIGINT UNIQUE NOT NULL REFERENCES ofertas(oferta_id),inicio TIMESTAMPTZ NOT NULL,fin TIMESTAMPTZ NOT NULL,monto_acordado NUMERIC(10,2) NOT NULL,comision_app NUMERIC(10,2) NOT NULL,monto_proveedor NUMERIC(10,2) NOT NULL,estado TEXT NOT NULL DEFAULT 'pendiente' CHECK(estado IN('pendiente','confirmada','completada','cancelada')),estado_liquidacion TEXT NOT NULL DEFAULT 'pendiente',comprobante_liquidacion TEXT);
CREATE TABLE IF NOT EXISTS pagos (pago_id BIGSERIAL PRIMARY KEY,oferta_id BIGINT UNIQUE NOT NULL REFERENCES ofertas(oferta_id),monto NUMERIC(10,2) NOT NULL,url_comprobante TEXT NOT NULL,estado TEXT NOT NULL DEFAULT 'pendiente' CHECK(estado IN('pendiente','verificado','rechazado')),fecha_pago TIMESTAMPTZ NOT NULL);
CREATE UNIQUE INDEX IF NOT EXISTS uq_canchas_complejo_cancha ON canchas(complejo_id,cancha_id);
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='fk_oferta_cancha_complejo') THEN
  ALTER TABLE ofertas ADD CONSTRAINT fk_oferta_cancha_complejo FOREIGN KEY (complejo_id,cancha_id) REFERENCES canchas(complejo_id,cancha_id);
 END IF;
END $$;


-- MIGRACION DE PAGOS Y COLA

BEGIN;

ALTER TABLE reservas
DROP CONSTRAINT IF EXISTS reservas_estado_check;

ALTER TABLE reservas
ADD CONSTRAINT reservas_estado_check
CHECK (
    estado IN (
        'pendiente',
        'confirmada',
        'pagada',
        'completada',
        'cancelada'
    )
);

CREATE TABLE IF NOT EXISTS solicitudes_pago (
    clave TEXT PRIMARY KEY,
    reserva_id BIGINT NOT NULL
        REFERENCES reservas(reserva_id),
    monto BIGINT NOT NULL CHECK (monto > 0),
    cupon TEXT NOT NULL DEFAULT '',
    monto_cobrado BIGINT NOT NULL DEFAULT 0,
    estado TEXT NOT NULL DEFAULT 'pendiente'
        CHECK (
            estado IN (
                'pendiente',
                'aprobado',
                'rechazado'
            )
        ),
    motivo TEXT NOT NULL DEFAULT '',
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS
uq_solicitudes_pago_activas
ON solicitudes_pago(reserva_id)
WHERE estado IN ('pendiente', 'aprobado');

CREATE SCHEMA IF NOT EXISTS cola;

CREATE TABLE IF NOT EXISTS cola.mensajes (
    id BIGSERIAL PRIMARY KEY,
    tema TEXT NOT NULL
        CHECK (
            tema IN (
                'cobro_pedido',
                'cobro_resuelto'
            )
        ),
    cuerpo JSONB NOT NULL,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    procesado_en TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_cola_pendientes
ON cola.mensajes(tema, id)
WHERE procesado_en IS NULL;

COMMIT;

-- BASE DE DATOS INDEPENDIENTE: pagos
-- Ejecutar la siguiente seccion en la base pagos.

CREATE TABLE IF NOT EXISTS cobros (
    clave TEXT PRIMARY KEY,
    reserva_id BIGINT NOT NULL,
    monto INT NOT NULL CHECK (monto > 0),
    cupon TEXT NOT NULL DEFAULT '',
    monto_cobrado INT NOT NULL DEFAULT 0,
    tarjeta_final TEXT NOT NULL,
    estado TEXT NOT NULL CHECK (
        estado IN ('procesando', 'aprobado', 'rechazado')
    ),
    motivo TEXT NOT NULL DEFAULT '',
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cupones (
    codigo TEXT PRIMARY KEY,
    descuento INT NOT NULL CHECK (
        descuento BETWEEN 0 AND 100
    ),
    activo BOOLEAN NOT NULL DEFAULT TRUE
);

INSERT INTO cupones (codigo, descuento, activo)
VALUES ('BIENVENIDA10', 10, TRUE)
ON CONFLICT (codigo) DO NOTHING;


-- PERMISOS EN reservas_deportivas

GRANT USAGE ON SCHEMA cola TO pagos_cola;

GRANT SELECT, INSERT, UPDATE
ON cola.mensajes TO pagos_cola;

GRANT USAGE, SELECT
ON ALL SEQUENCES IN SCHEMA cola TO pagos_cola;

-- PERMISOS EN LA BASE pagos

GRANT USAGE ON SCHEMA public TO pagos_app;

GRANT SELECT, INSERT, UPDATE
ON public.cobros TO pagos_app;

GRANT SELECT
ON public.cupones TO pagos_app;


-- Migracion 003: conversiones
ALTER TABLE public.clientes
ALTER COLUMN cedula DROP NOT NULL;

ALTER TABLE public.clientes
ALTER COLUMN telefono DROP NOT NULL;

CREATE TABLE IF NOT EXISTS public.eventos_conversion (
    usuario_id BIGINT PRIMARY KEY REFERENCES public.usuarios(usuario_id),
    origen TEXT NOT NULL,
    llegada_en TIMESTAMPTZ NOT NULL,
    registro_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completado_en TIMESTAMPTZ,
    cupon TEXT
);
