package reservas

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/cola"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

func (r SQLRepositorio) PedirCobro(
	ctx context.Context,
	id uint,
	actor Actor,
	clave string,
	tarjeta string,
	cupon string,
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
	var monto int64
	var ofertaID uint

	err = tx.QueryRowContext(ctx, `
		SELECT r.estado,
		       c.usuario_id,
		       (r.monto_acordado * 100)::bigint,
		       r.oferta_id
		FROM reservas r
		JOIN ofertas o
		    ON o.oferta_id = r.oferta_id
		JOIN solicitudes s
		    ON s.solicitud_id = o.solicitud_id
		JOIN clientes c
		    ON c.cliente_id = s.cliente_id
		WHERE r.reserva_id = $1
		FOR UPDATE OF r
	`, id).Scan(
		&estado,
		&propietario,
		&monto,
		&ofertaID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return sol, ErrNotFound
	}

	if err != nil {
		return sol, err
	}

	if actor.Rol != modelos.RolCliente ||
		actor.UsuarioID != propietario {
		return sol, ErrNoEsSuya
	}

	var existente bool

	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
		    SELECT 1
		    FROM solicitudes_pago
		    WHERE reserva_id = $1
		      AND estado IN ('pendiente', 'aprobado')
		)
	`, id).Scan(&existente)

	if err != nil {
		return sol, err
	}

	if existente {
		return sol, ErrPagoEnCurso
	}

	if estado != modelos.ReservaConfirmada ||
		monto <= 0 {
		return sol, ErrNoPagable
	}

	// Evitar cobrar nuevamente pagos del Hito 2.
	var pagoAnterior bool

	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
		    SELECT 1 FROM pagos
		    WHERE oferta_id = $1
		      AND estado = 'verificado'
		)
	`, ofertaID).Scan(&pagoAnterior)

	if err != nil {
		return sol, err
	}

	if pagoAnterior {
		return sol, ErrNoPagable
	}

	sol = SolicitudPago{
		Metodo:    MetodoTarjeta,
		Clave:     clave,
		ReservaID: id,
		Monto:     monto,
		Cupon:     cupon,
		Estado:    PagoPendiente,
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO solicitudes_pago (
		    clave,
		    reserva_id,
		    monto,
		    cupon,
		    estado
		)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING creado_en, actualizado_en
	`,
		sol.Clave,
		sol.ReservaID,
		sol.Monto,
		sol.Cupon,
		sol.Estado,
	).Scan(
		&sol.CreadoEn,
		&sol.ActualizadoEn,
	)

	if err != nil {
		return sol, err
	}

	mensaje := PedidoCobro{
		Clave:     sol.Clave,
		ReservaID: sol.ReservaID,
		Monto:     sol.Monto,
		Cupon:     sol.Cupon,
		Tarjeta:   tarjeta,
	}

	err = cola.Publicar(
		ctx,
		tx,
		cola.TemaCobroPedido,
		mensaje,
	)

	if err != nil {
		return sol, err
	}

	if err := tx.Commit(); err != nil {
		return sol, err
	}

	return sol, nil
}

func (r SQLRepositorio) UltimoPago(
	ctx context.Context,
	id uint,
	actor Actor,
) (SolicitudPago, error) {

	var sol SolicitudPago

	if err := r.VencerPagos(ctx); err != nil {
		return sol, err
	}
	var propietario uint

	err := r.DB.QueryRowContext(ctx, `
		SELECT c.usuario_id
		FROM reservas r
		JOIN ofertas o
		    ON o.oferta_id = r.oferta_id
		JOIN solicitudes s
		    ON s.solicitud_id = o.solicitud_id
		JOIN clientes c
		    ON c.cliente_id = s.cliente_id
		WHERE r.reserva_id = $1
	`, id).Scan(&propietario)

	if errors.Is(err, sql.ErrNoRows) {
		return sol, ErrNotFound
	}

	if err != nil {
		return sol, err
	}

	if actor.UsuarioID == 0 || (actor.Rol != modelos.RolAdmin && (actor.Rol != modelos.RolCliente || actor.UsuarioID != propietario)) {
		return sol, ErrNoEsSuya
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT clave,
		       reserva_id,
		       monto,
		       cupon,
		       monto_cobrado,
		       estado,
		       motivo,
creado_en,
actualizado_en,
metodo, vence_en, comprobante
FROM solicitudes_pago
		WHERE reserva_id = $1
		ORDER BY creado_en DESC, clave DESC
		LIMIT 1
	`, id).Scan(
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
		&sol.Comprobante,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return sol, ErrPagoNoEncontrado
	}

	if sol.Metodo == MetodoDeUna {
		sol.Referencia = sol.Clave
	}
	return sol, err
}

func (r SQLRepositorio) ResolverSolicitud(
	ctx context.Context,
	m CobroResuelto,
) (bool, error) {

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}

	defer tx.Rollback()

	var reservaBloqueada uint

	err = tx.QueryRowContext(ctx, `
        SELECT reserva_id
        FROM reservas
        WHERE reserva_id = $1
        FOR UPDATE
    `, m.ReservaID).Scan(&reservaBloqueada)

	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrPagoNoEncontrado
	}

	if err != nil {
		return false, err
	}

	var reservaID uint
	var estado string
	var monto int64

	err = tx.QueryRowContext(ctx, `
		SELECT reserva_id, estado, monto
		FROM solicitudes_pago
		WHERE clave = $1 AND metodo = 'tarjeta'
FOR UPDATE
	`, m.Clave).Scan(
		&reservaID,
		&estado,
		&monto,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrPagoNoEncontrado
	}

	if err != nil {
		return false, err
	}

	if reservaID != m.ReservaID {
		return false, ErrResultadoInvalido
	}

	// Un resultado repetido no modifica nada.
	if estado != PagoPendiente {
		return false, nil
	}

	if m.Estado != PagoAprobado &&
		m.Estado != PagoRechazado {
		return false, ErrResultadoInvalido
	}

	if m.MontoCobrado < 0 ||
		m.MontoCobrado > monto {
		return false, ErrResultadoInvalido
	}

	if m.Estado == PagoAprobado &&
		m.MontoCobrado == 0 {
		return false, ErrResultadoInvalido
	}

	resultado, err := tx.ExecContext(ctx, `
		UPDATE solicitudes_pago
		SET estado = $2,
		    monto_cobrado = $3,
		    motivo = $4,
		    actualizado_en = NOW()
		WHERE clave = $1
		  AND estado = 'pendiente'
	`,
		m.Clave,
		m.Estado,
		m.MontoCobrado,
		m.Motivo,
	)

	if err != nil {
		return false, err
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return false, err
	}

	if filas == 0 {
		return false, nil
	}

	if m.Estado == PagoAprobado {

		resultado, err = tx.ExecContext(ctx, `
			UPDATE reservas
			SET estado = 'pagada'
			WHERE reserva_id = $1
			  AND estado = 'confirmada'
		`, m.ReservaID)

		if err != nil {
			return false, err
		}

		filas, err = resultado.RowsAffected()
		if err != nil {
			return false, err
		}

		if filas != 1 {
			return false, ErrNoPagable
		}
	}

	if m.Estado == PagoAprobado {
		_, err = tx.ExecContext(ctx, `
                    UPDATE eventos_conversion e
                    SET completado_en = COALESCE(e.completado_en, NOW()),
                        cupon = COALESCE(e.cupon, NULLIF(p.cupon, ''))
                    FROM reservas r
                    JOIN ofertas o ON o.oferta_id = r.oferta_id
                    JOIN solicitudes s ON s.solicitud_id = o.solicitud_id
                    JOIN clientes c ON c.cliente_id = s.cliente_id
                    JOIN solicitudes_pago p ON p.reserva_id = r.reserva_id
                    WHERE r.reserva_id = $1
                      AND p.clave = $2
                      AND e.usuario_id = c.usuario_id
                `, m.ReservaID, m.Clave)
		if err != nil {
			return false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}

	return true, nil
}
