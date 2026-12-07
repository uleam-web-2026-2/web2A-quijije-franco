package reservas

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

func (r SQLRepositorio) VencerPagos(ctx context.Context) error {
	_, err := r.DB.ExecContext(ctx, `
        UPDATE solicitudes_pago
        SET estado = 'vencido',
            motivo = 'Tiempo de pago agotado',
            actualizado_en = NOW()
        WHERE estado = 'pendiente'
          AND metodo = 'efectivo'
          AND vence_en <= clock_timestamp()
    `)
	return err
}

func (r SQLRepositorio) CrearEfectivo(
	ctx context.Context,
	id uint,
	actor Actor,
	clave string,
) (SolicitudPago, error) {
	var sol SolicitudPago

	if err := r.VencerPagos(ctx); err != nil {
		return sol, err
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return sol, err
	}
	defer tx.Rollback()

	var estado string
	var propietario uint
	var ofertaID uint
	var monto int64

	err = tx.QueryRowContext(ctx, `
        SELECT r.estado, c.usuario_id,
               (r.monto_acordado * 100)::bigint,
               r.oferta_id
        FROM reservas r
        JOIN ofertas o ON o.oferta_id = r.oferta_id
        JOIN solicitudes s ON s.solicitud_id = o.solicitud_id
        JOIN clientes c ON c.cliente_id = s.cliente_id
        WHERE r.reserva_id = $1
        FOR UPDATE OF r
    `, id).Scan(&estado, &propietario, &monto, &ofertaID)

	if errors.Is(err, sql.ErrNoRows) {
		return sol, ErrNotFound
	}
	if err != nil {
		return sol, err
	}

	if actor.Rol != modelos.RolCliente || actor.UsuarioID != propietario {
		return sol, ErrNoEsSuya
	}

	var activo bool

	err = tx.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1 FROM solicitudes_pago
            WHERE reserva_id = $1
              AND estado IN ('pendiente','aprobado')
        )
    `, id).Scan(&activo)

	if err != nil {
		return sol, err
	}
	if activo {
		return sol, ErrPagoEnCurso
	}

	if estado != modelos.ReservaConfirmada || monto <= 0 {
		return sol, ErrNoPagable
	}

	var anterior bool

	err = tx.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1 FROM pagos
            WHERE oferta_id = $1
              AND estado = 'verificado'
        )
    `, ofertaID).Scan(&anterior)

	if err != nil {
		return sol, err
	}
	if anterior {
		return sol, ErrNoPagable
	}

	sol = SolicitudPago{
		Clave:     clave,
		ReservaID: id,
		Metodo:    MetodoEfectivo,
		Estado:    PagoPendiente,
		Monto:     monto,
	}

	err = tx.QueryRowContext(ctx, `
        INSERT INTO solicitudes_pago (
            clave, reserva_id, monto, metodo,
            estado, vence_en
        )
        VALUES (
            $1, $2, $3, 'efectivo',
            'pendiente', NOW() + INTERVAL '2 hours'
        )
        RETURNING creado_en, actualizado_en, vence_en
    `, clave, id, monto).Scan(
		&sol.CreadoEn,
		&sol.ActualizadoEn,
		&sol.VenceEn,
	)

	if err != nil {
		return sol, err
	}

	return sol, tx.Commit()
}

func (r SQLRepositorio) ConfirmarEfectivo(
	ctx context.Context,
	id uint,
	clave string,
) (SolicitudPago, error) {
	var sol SolicitudPago

	if err := r.VencerPagos(ctx); err != nil {
		return sol, err
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return sol, err
	}
	defer tx.Rollback()

	var estadoReserva string

	err = tx.QueryRowContext(ctx, `
        SELECT estado FROM reservas
        WHERE reserva_id = $1
        FOR UPDATE
    `, id).Scan(&estadoReserva)

	if errors.Is(err, sql.ErrNoRows) {
		return sol, ErrNotFound
	}
	if err != nil {
		return sol, err
	}

	var vigente bool

	err = tx.QueryRowContext(ctx, `
        SELECT clave, reserva_id, monto, cupon,
               monto_cobrado, estado, motivo,
               creado_en, actualizado_en,
               metodo, vence_en,
               COALESCE(vence_en > clock_timestamp(), false)
        FROM solicitudes_pago
        WHERE clave = $1 AND reserva_id = $2
        FOR UPDATE
    `, clave, id).Scan(
		&sol.Clave,
		&sol.ReservaID,
		&sol.Monto,
		&sol.Cupon,
		&sol.MontoCobrado,
		&sol.Estado,
		&sol.Motivo,
		&sol.CreadoEn,
		&sol.ActualizadoEn,
		&sol.Metodo,
		&sol.VenceEn,
		&vigente,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return sol, ErrPagoNoEncontrado
	}
	if err != nil {
		return sol, err
	}

	if sol.Metodo != MetodoEfectivo ||
		sol.Estado != PagoPendiente ||
		estadoReserva != modelos.ReservaConfirmada ||
		!vigente {
		return sol, ErrPagoNoConfirmable
	}

	err = tx.QueryRowContext(ctx, `
        UPDATE solicitudes_pago
        SET estado = 'aprobado',
            monto_cobrado = monto,
            actualizado_en = NOW()
        WHERE clave = $1
          AND estado = 'pendiente'
          AND vence_en > clock_timestamp()
        RETURNING estado, monto_cobrado, actualizado_en
    `, clave).Scan(
		&sol.Estado,
		&sol.MontoCobrado,
		&sol.ActualizadoEn,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return sol, ErrPagoNoConfirmable
	}
	if err != nil {
		return sol, err
	}

	_, err = tx.ExecContext(ctx, `
        UPDATE reservas
        SET estado = 'pagada'
        WHERE reserva_id = $1
    `, id)

	if err != nil {
		return sol, err
	}

	_, err = tx.ExecContext(ctx, `
        UPDATE eventos_conversion e
        SET completado_en = COALESCE(e.completado_en, NOW())
        FROM reservas r
        JOIN ofertas o ON o.oferta_id = r.oferta_id
        JOIN solicitudes s ON s.solicitud_id = o.solicitud_id
        JOIN clientes c ON c.cliente_id = s.cliente_id
        WHERE r.reserva_id = $1
          AND e.usuario_id = c.usuario_id
    `, id)

	if err != nil {
		return sol, err
	}

	return sol, tx.Commit()
}
