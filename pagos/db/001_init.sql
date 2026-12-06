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
