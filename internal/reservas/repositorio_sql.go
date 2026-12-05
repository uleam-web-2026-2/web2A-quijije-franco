package reservas

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

// SQLRepositorio persiste Reserva en PostgreSQL. La máquina de estados no
// depende de esta capa: permanece en Servicio y estado.go.
type SQLRepositorio struct{ DB *sql.DB }

func (r SQLRepositorio) Listar() []modelos.Reserva {
	rows, err := r.DB.QueryContext(context.Background(), `SELECT reserva_id,oferta_id,inicio,fin,monto_acordado,comision_app,monto_proveedor,estado,estado_liquidacion,COALESCE(comprobante_liquidacion,'') FROM reservas ORDER BY reserva_id`)
	if err != nil {
		return []modelos.Reserva{}
	}
	defer rows.Close()
	var out []modelos.Reserva
	for rows.Next() {
		var x modelos.Reserva
		if rows.Scan(&x.ID, &x.OfertaID, &x.Inicio, &x.Fin, &x.MontoAcordado, &x.ComisionApp, &x.MontoProveedor, &x.Estado, &x.EstadoLiquidacion, &x.ComprobanteLiquidacion) == nil {
			out = append(out, x)
		}
	}
	return out
}

func (r SQLRepositorio) Obtener(id uint) (modelos.Reserva, bool) {
	var x modelos.Reserva
	err := r.DB.QueryRowContext(context.Background(), `SELECT reserva_id,oferta_id,inicio,fin,monto_acordado,comision_app,monto_proveedor,estado,estado_liquidacion,COALESCE(comprobante_liquidacion,'') FROM reservas WHERE reserva_id=$1`, id).Scan(&x.ID, &x.OfertaID, &x.Inicio, &x.Fin, &x.MontoAcordado, &x.ComisionApp, &x.MontoProveedor, &x.Estado, &x.EstadoLiquidacion, &x.ComprobanteLiquidacion)
	return x, err == nil
}

func (r SQLRepositorio) Guardar(x modelos.Reserva) (modelos.Reserva, error) {
	if x.ID == 0 {
		err := r.DB.QueryRowContext(
			context.Background(),
			`INSERT INTO reservas(
				oferta_id, inicio, fin, monto_acordado,
				comision_app, monto_proveedor, estado,
				estado_liquidacion, comprobante_liquidacion
			) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
			RETURNING reserva_id`,
			x.OfertaID,
			x.Inicio,
			x.Fin,
			x.MontoAcordado,
			x.ComisionApp,
			x.MontoProveedor,
			x.Estado,
			x.EstadoLiquidacion,
			x.ComprobanteLiquidacion,
		).Scan(&x.ID)
		if err != nil {
			return x, fmt.Errorf("error al crear reserva: %w", err)
		}
		return x, nil
	}

	resultado, err := r.DB.ExecContext(
		context.Background(),
		`UPDATE reservas
		 SET estado=$2, comprobante_liquidacion=$3
		 WHERE reserva_id=$1`,
		x.ID,
		x.Estado,
		x.ComprobanteLiquidacion,
	)
	if err != nil {
		return x, fmt.Errorf("error al actualizar reserva: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return x, err
	}

	if filas == 0 {
		return x, sql.ErrNoRows
	}

	return x, nil
}
func (r SQLRepositorio) RegistrarPropietario(_, _ uint) {}
func (r SQLRepositorio) EsPropietario(reservaID, usuarioID uint) bool {
	var ok bool
	_ = r.DB.QueryRowContext(context.Background(), `SELECT EXISTS(SELECT 1 FROM reservas r JOIN ofertas o ON o.oferta_id=r.oferta_id JOIN solicitudes s ON s.solicitud_id=o.solicitud_id JOIN clientes c ON c.cliente_id=s.cliente_id WHERE r.reserva_id=$1 AND c.usuario_id=$2)`, reservaID, usuarioID).Scan(&ok)
	return ok
}
func (r SQLRepositorio) PagoDeOferta(ofertaID uint) (modelos.Pago, bool) {
	var p modelos.Pago
	e := r.DB.QueryRowContext(context.Background(), `SELECT pago_id,oferta_id,monto,url_comprobante,estado,fecha_pago FROM pagos WHERE oferta_id=$1`, ofertaID).Scan(&p.ID, &p.OfertaID, &p.Monto, &p.URLComprobante, &p.Estado, &p.FechaPago)
	return p, e == nil
}
func (r SQLRepositorio) GuardarPago(p modelos.Pago) (modelos.Pago, error) {
	if p.ID == 0 {
		err := r.DB.QueryRowContext(
			context.Background(),
			`INSERT INTO pagos(
				oferta_id, monto, url_comprobante,
				estado, fecha_pago
			) VALUES($1,$2,$3,$4,$5)
			RETURNING pago_id`,
			p.OfertaID,
			p.Monto,
			p.URLComprobante,
			p.Estado,
			p.FechaPago,
		).Scan(&p.ID)
		if err != nil {
			return p, fmt.Errorf("error al guardar pago: %w", err)
		}
	}
	return p, nil
}

func (r SQLRepositorio) GuardarConPago(
	x modelos.Reserva,
	p modelos.Pago,
	actor Actor,
) (modelos.Reserva, error) {

	ctx := context.Background()

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return x, fmt.Errorf("iniciar transaccion: %w", err)
	}

	defer tx.Rollback()

	// 1. Validar usuario y permisos.
	if actor.UsuarioID == 0 {
		return x, ErrForbidden
	}

	switch actor.Rol {

	case modelos.RolAdmin:
		// El administrador puede gestionar reservas.

	case modelos.RolCliente:
		var propietario uint

		err := tx.QueryRowContext(ctx, `
            SELECT c.usuario_id
            FROM ofertas o
            JOIN solicitudes s
                ON s.solicitud_id = o.solicitud_id
            JOIN clientes c
                ON c.cliente_id = s.cliente_id
            WHERE o.oferta_id = $1
            FOR SHARE OF o, s, c
        `, x.OfertaID).Scan(&propietario)

		if err == sql.ErrNoRows {
			return x, ErrForbidden
		}

		if err != nil {
			return x, fmt.Errorf("validar propietario: %w", err)
		}

		if propietario != actor.UsuarioID {
			return x, ErrForbidden
		}

	default:
		return x, ErrForbidden
	}

	// 2. Validar estado, monto y vigencia de la oferta.
	var estadoOferta string
	var montoValido bool
	var vigente bool

	err = tx.QueryRowContext(ctx, `
        SELECT estado,
               monto_total = $2::numeric,
               vence_en > NOW()
        FROM ofertas
        WHERE oferta_id = $1
        FOR SHARE
    `, x.OfertaID, x.MontoAcordado).Scan(
		&estadoOferta,
		&montoValido,
		&vigente,
	)

	if err == sql.ErrNoRows {
		return x, ErrOfertaInvalida
	}

	if err != nil {
		return x, fmt.Errorf("validar oferta: %w", err)
	}

	if estadoOferta != "aceptada" || !vigente {
		return x, ErrOfertaInvalida
	}

	if !montoValido {
		return x, ErrMontoInvalido
	}

	// El pago debe utilizar el monto validado.
	p.Monto = x.MontoAcordado

	// 3. Guardar la reserva.
	err = tx.QueryRowContext(ctx, `
        INSERT INTO reservas(
            oferta_id,
            inicio,
            fin,
            monto_acordado,
            comision_app,
            monto_proveedor,
            estado,
            estado_liquidacion,
            comprobante_liquidacion
        )
        VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
        RETURNING reserva_id`,
		x.OfertaID,
		x.Inicio,
		x.Fin,
		x.MontoAcordado,
		x.ComisionApp,
		x.MontoProveedor,
		x.Estado,
		x.EstadoLiquidacion,
		x.ComprobanteLiquidacion,
	).Scan(&x.ID)

	if err != nil {
		return x, fmt.Errorf("guardar reserva: %w", err)
	}

	// 4. Guardar el pago asociado.
	err = tx.QueryRowContext(ctx, `
        INSERT INTO pagos(
            oferta_id,
            monto,
            url_comprobante,
            estado,
            fecha_pago
        )
        VALUES($1,$2,$3,$4,$5)
        RETURNING pago_id`,
		x.OfertaID,
		p.Monto,
		p.URLComprobante,
		p.Estado,
		p.FechaPago,
	).Scan(&p.ID)

	if err != nil {
		return x, fmt.Errorf("guardar pago: %w", err)
	}

	// 5. Confirmar la transaccion.
	if err := tx.Commit(); err != nil {
		return x, fmt.Errorf("confirmar transaccion: %w", err)
	}

	return x, nil
}
