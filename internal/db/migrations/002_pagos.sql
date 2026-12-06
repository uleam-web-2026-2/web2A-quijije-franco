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