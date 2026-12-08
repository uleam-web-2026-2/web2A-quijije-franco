package reservas

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

var (
	ErrNoEsSuya = ErrForbidden

	ErrPagoEnCurso = errors.New(
		"ya existe un pago pendiente o aprobado",
	)

	ErrNoPagable = errors.New(
		"la reserva no se puede pagar",
	)

	ErrPagoNoEncontrado = errors.New(
		"solicitud de pago no encontrada",
	)

	ErrTarjetaInvalida = errors.New(
		"utilice una tarjeta de prueba",
	)

	ErrPagosNoDisponible = errors.New(
		"repositorio de cobros no disponible",
	)

	ErrResultadoInvalido = errors.New(
		"resultado de cobro invalido",
	)
)

type RepositorioPagos interface {
	PedirCobro(
		context.Context,
		uint,
		Actor,
		string,
		string,
		string,
	) (SolicitudPago, error)

	UltimoPago(
		context.Context,
		uint,
		Actor,
	) (SolicitudPago, error)

	ResolverSolicitud(
		context.Context,
		CobroResuelto,
	) (bool, error)
}

func (s Servicio) Pagar(
	ctx context.Context,
	id uint,
	actor Actor,
	tarjeta string,
	cupon string,
) (SolicitudPago, error) {

	var sol SolicitudPago

	if actor.Rol != modelos.RolCliente ||
		actor.UsuarioID == 0 {
		return sol, ErrNoEsSuya
	}

	tarjeta = strings.ReplaceAll(
		strings.TrimSpace(tarjeta),
		" ",
		"",
	)

	if tarjeta != "4242424242424242" &&
		tarjeta != "4000000000000002" {
		return sol, ErrTarjetaInvalida
	}

	cupon = strings.ToUpper(
		strings.TrimSpace(cupon),
	)

	repo, ok := s.Repo.(RepositorioPagos)
	if !ok {
		return sol, ErrPagosNoDisponible
	}

	return repo.PedirCobro(
		ctx,
		id,
		actor,
		rand.Text(),
		tarjeta,
		cupon,
	)
}

func (s Servicio) VerPago(
	ctx context.Context,
	id uint,
	actor Actor,
) (SolicitudPago, error) {

	repo, ok := s.Repo.(RepositorioPagos)

	if !ok {
		return SolicitudPago{}, ErrPagosNoDisponible
	}

	return repo.UltimoPago(ctx, id, actor)
}

func (s Servicio) ResolverPago(
	ctx context.Context,
	m CobroResuelto,
	notificar func(uint, string),
) error {

	if m.Clave == "" || m.ReservaID == 0 {
		return ErrResultadoInvalido
	}

	if m.Estado != PagoAprobado &&
		m.Estado != PagoRechazado {
		return ErrResultadoInvalido
	}

	repo, ok := s.Repo.(RepositorioPagos)
	if !ok {
		return ErrPagosNoDisponible
	}

	cambio, err := repo.ResolverSolicitud(ctx, m)
	if err != nil {
		return err
	}

	if cambio && notificar != nil {
		if m.Estado == PagoAprobado {
			notificar(m.ReservaID, "pago_aprobado")
		} else {
			notificar(m.ReservaID, "pago_rechazado")
		}
	}

	return nil
}

var ErrPagoNoConfirmable = errors.New("el pago no puede confirmarse")

type RepositorioPagosManuales interface {
	CrearEfectivo(context.Context, uint, Actor, string) (SolicitudPago, error)
	ConfirmarEfectivo(context.Context, uint, string) (SolicitudPago, error)
	VencerPagos(context.Context) error
}

func (s Servicio) PagarEfectivo(
	ctx context.Context,
	id uint,
	actor Actor,
) (SolicitudPago, error) {
	if actor.Rol != modelos.RolCliente || actor.UsuarioID == 0 {
		return SolicitudPago{}, ErrNoEsSuya
	}

	repo, ok := s.Repo.(RepositorioPagosManuales)
	if !ok {
		return SolicitudPago{}, ErrPagosNoDisponible
	}

	return repo.CrearEfectivo(ctx, id, actor, rand.Text())
}

func (s Servicio) ConfirmarEfectivo(
	ctx context.Context,
	id uint,
	clave string,
	actor Actor,
	notificar func(uint, string),
) (SolicitudPago, error) {
	if actor.Rol != modelos.RolAdmin || actor.UsuarioID == 0 {
		return SolicitudPago{}, ErrNoEsSuya
	}

	if strings.TrimSpace(clave) == "" {
		return SolicitudPago{}, ErrPagoNoEncontrado
	}

	repo, ok := s.Repo.(RepositorioPagosManuales)
	if !ok {
		return SolicitudPago{}, ErrPagosNoDisponible
	}

	sol, err := repo.ConfirmarEfectivo(ctx, id, clave)
	if err == nil && notificar != nil {
		notificar(id, "pago_aprobado")
	}

	return sol, err
}

var ErrComprobanteInvalido = errors.New("numero de comprobante requerido o invalido")

type RepositorioDeUna interface {
	CrearDeUna(context.Context, uint, Actor, string) (SolicitudPago, error)
	ConfirmarDeUna(context.Context, uint, string, string) (SolicitudPago, error)
}

func (s Servicio) PagarDeUna(ctx context.Context, id uint, actor Actor) (SolicitudPago, error) {
	if actor.Rol != modelos.RolCliente || actor.UsuarioID == 0 {
		return SolicitudPago{}, ErrNoEsSuya
	}

	repo, ok := s.Repo.(RepositorioDeUna)

	if !ok {
		return SolicitudPago{}, ErrPagosNoDisponible
	}

	return repo.CrearDeUna(ctx, id, actor, rand.Text())
}

func (s Servicio) ConfirmarDeUna(
	ctx context.Context,
	id uint,
	clave string,
	comprobante string,
	actor Actor,
	notificar func(uint, string),
) (SolicitudPago, error) {
	if actor.Rol != modelos.RolAdmin || actor.UsuarioID == 0 {
		return SolicitudPago{}, ErrNoEsSuya
	}

	comprobante = strings.TrimSpace(comprobante)

	if comprobante == "" || len(comprobante) > 100 {
		return SolicitudPago{}, ErrComprobanteInvalido
	}

	if strings.TrimSpace(clave) == "" {
		return SolicitudPago{}, ErrPagoNoEncontrado
	}

	repo, ok := s.Repo.(RepositorioDeUna)

	if !ok {
		return SolicitudPago{}, ErrPagosNoDisponible
	}

	sol, err := repo.ConfirmarDeUna(ctx, id, clave, comprobante)

	if err == nil && notificar != nil {
		notificar(id, "pago_aprobado")
	}

	return sol, err
}
