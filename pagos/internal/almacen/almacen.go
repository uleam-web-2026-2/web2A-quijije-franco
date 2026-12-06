package almacen

import (
	"context"
	"database/sql"
	"errors"

	"pagos/internal/cobros"
)

type Postgres struct {
	DB *sql.DB
}

func (a Postgres) Descuento(
	ctx context.Context,
	cupon string,
) (int64, error) {

	if cupon == "" {
		return 0, nil
	}

	var descuento int64

	err := a.DB.QueryRowContext(ctx, `
SELECT descuento
FROM cupones
WHERE codigo = $1 AND activo = TRUE
`, cupon).Scan(&descuento)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}

	return descuento, err
}

func (a Postgres) Registrar(
	ctx context.Context,
	c cobros.Cobro,
) (cobros.Cobro, bool, error) {

	var clave string

	err := a.DB.QueryRowContext(ctx, `
INSERT INTO cobros (
clave, reserva_id, monto, cupon,
monto_cobrado, tarjeta_final, estado
)
VALUES ($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT (clave) DO NOTHING
RETURNING clave
`,
		c.Clave,
		c.ReservaID,
		c.Monto,
		c.Cupon,
		c.MontoCobrado,
		c.TarjetaFinal,
		c.Estado,
	).Scan(&clave)

	if err == nil {
		return c, true, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return c, false, err
	}

	err = a.DB.QueryRowContext(ctx, `
SELECT clave, reserva_id, monto, cupon,
       monto_cobrado, tarjeta_final,
       estado, motivo,
       estado = 'procesando'
       AND creado_en > NOW() - INTERVAL '1 minute'
FROM cobros
WHERE clave = $1
`, c.Clave).Scan(
		&c.Clave,
		&c.ReservaID,
		&c.Monto,
		&c.Cupon,
		&c.MontoCobrado,
		&c.TarjetaFinal,
		&c.Estado,
		&c.Motivo,
		&c.Reciente,
	)

	return c, false, err
}

func (a Postgres) Finalizar(
	ctx context.Context,
	c cobros.Cobro,
) error {

	resultado, err := a.DB.ExecContext(ctx, `
UPDATE cobros
SET estado = $2,
    monto_cobrado = $3,
    motivo = $4
WHERE clave = $1
  AND estado = 'procesando'
`,
		c.Clave,
		c.Estado,
		c.MontoCobrado,
		c.Motivo,
	)

	if err != nil {
		return err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}

	if filas != 1 {
		return errors.New("el cobro ya fue finalizado o no existe")
	}

	return nil
}
