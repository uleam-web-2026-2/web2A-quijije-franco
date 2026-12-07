package reservas

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

func (r SQLRepositorio) CambiarEstadoSeguro(
	x modelos.Reserva,
	destino string,
	ahora time.Time,
) (modelos.Reserva, error) {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return x, err
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
SELECT estado, inicio, fin
FROM reservas
WHERE reserva_id = $1
FOR UPDATE
`, x.ID).Scan(
		&x.Estado,
		&x.Inicio,
		&x.Fin,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return x, ErrNotFound
	}

	if err != nil {
		return x, err
	}

	if err := Transicionar(x, destino, ahora); err != nil {
		return x, err
	}

	if destino == modelos.ReservaCompletada {

		var pendiente bool

		err = tx.QueryRowContext(ctx, `
SELECT EXISTS (
SELECT 1 FROM solicitudes_pago
WHERE reserva_id = $1
AND estado = 'pendiente'
)
`, x.ID).Scan(&pendiente)

		if err != nil {
			return x, err
		}

		if pendiente {
			return x, ErrTransicion
		}
	}

	if destino == modelos.ReservaCancelada {

		var cobrado bool

		err = tx.QueryRowContext(ctx, `
SELECT EXISTS (
SELECT 1 FROM solicitudes_pago
WHERE reserva_id = $1
AND estado = 'aprobado'
) OR EXISTS (
SELECT 1 FROM pagos
WHERE oferta_id = $2
AND estado = 'verificado'
)
`, x.ID, x.OfertaID).Scan(&cobrado)

		if err != nil {
			return x, err
		}

		if cobrado || x.Estado == modelos.ReservaPagada {
			return x, ErrTransicion
		}
	}

	if destino == modelos.ReservaCompletada &&
		x.Estado == modelos.ReservaConfirmada {

		var verificado bool

		err = tx.QueryRowContext(ctx, `
SELECT EXISTS (
SELECT 1 FROM pagos
WHERE oferta_id = $1
AND estado = 'verificado'
)
`, x.OfertaID).Scan(&verificado)

		if err != nil {
			return x, err
		}

		if !verificado {
			return x, ErrTransicion
		}
	}

	if destino == modelos.ReservaCancelada {
		_, err = tx.ExecContext(ctx, `
        UPDATE solicitudes_pago
        SET estado = 'anulado',
            motivo = 'Reserva cancelada',
            actualizado_en = NOW()
        WHERE reserva_id = $1
          AND estado = 'pendiente'
    `, x.ID)

		if err != nil {
			return x, err
		}
	}

	_, err = tx.ExecContext(ctx, `
UPDATE reservas
SET estado = $2
WHERE reserva_id = $1
`, x.ID, destino)

	if err != nil {
		return x, err
	}

	if err := tx.Commit(); err != nil {
		return x, err
	}

	x.Estado = destino

	return x, nil
}
