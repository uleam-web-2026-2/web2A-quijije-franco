package reservas

import (
	"errors"
	"time"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

var (
	ErrNotFound         = errors.New("reserva no encontrada")
	ErrPagoNoVerificado = errors.New("el pago asociado no estÃƒÂ¡ verificado")
	ErrForbidden        = errors.New("el usuario no tiene permiso")
	ErrOfertaInvalida   = errors.New("la oferta no es valida")
	ErrMontoInvalido    = errors.New("el monto no coincide con la oferta")
)

type Actor struct {
	UsuarioID uint
	Rol       string
}
type Servicio struct {
	Repo  Repositorio
	Pagos PagoRepositorio
}

func (s Servicio) Listar() []modelos.Reserva { return s.Repo.Listar() }
func (s Servicio) Obtener(id uint) (modelos.Reserva, error) {
	r, ok := s.Repo.Obtener(id)
	if !ok {
		return r, ErrNotFound
	}
	return r, nil
}
func (s Servicio) CambiarEstado(id uint, destino string, ahora time.Time, actor Actor) (modelos.Reserva, error) {
	if destino == modelos.ReservaPagada {
		return modelos.Reserva{}, ErrTransicion
	}

	r, e := s.Obtener(id)
	if e != nil {
		return r, e
	}
	if destino == modelos.ReservaConfirmada {
		if actor.Rol != "admin" {
			return r, ErrForbidden
		}
		if _, usaCobros := s.Repo.(RepositorioPagos); !usaCobros {
			if s.Pagos == nil {
				return r, ErrPagoNoVerificado
			}

			p, ok := s.Pagos.PagoDeOferta(r.OfertaID)

			if !ok || p.Estado != "verificado" {
				return r, ErrPagoNoVerificado
			}
		}
	}
	if destino == modelos.ReservaCancelada {
		if actor.Rol != "admin" && !s.Repo.EsPropietario(id, actor.UsuarioID) {
			return r, ErrForbidden
		}
	}
	if destino == modelos.ReservaCompletada && actor.Rol != "system" {
		return r, ErrForbidden
	}
	if repo, ok := s.Repo.(SQLRepositorio); ok {
		return repo.CambiarEstadoSeguro(r, destino, ahora)
	}

	if e = Transicionar(r, destino, ahora); e != nil {
		return r, e
	}
	r.Estado = destino
	return s.Repo.Guardar(r)
}

func (s Servicio) CompletarVencidas(ahora time.Time) int {
	n := 0
	for _, r := range s.Repo.Listar() {
		if (r.Estado == modelos.ReservaConfirmada || r.Estado == modelos.ReservaPagada) && !ahora.Before(r.Fin) {
			if _, e := s.CambiarEstado(r.ID, modelos.ReservaCompletada, ahora, Actor{Rol: "system"}); e == nil {
				n++
			}
		}
	}
	return n
}

func (s Servicio) Crear(
	r modelos.Reserva,
	p modelos.Pago,
	actor Actor,
) (modelos.Reserva, error) {
	r.ID = 0
	p.ID = 0
	p.OfertaID = r.OfertaID

	if actor.UsuarioID == 0 {
		return r, ErrForbidden
	}

	if actor.Rol != modelos.RolAdmin &&
		actor.Rol != modelos.RolCliente {
		return r, ErrForbidden
	}

	if repo, ok := s.Repo.(RepositorioTransaccional); ok {
		return repo.GuardarConPago(r, p, actor)
	}

	// El repositorio en memoria no permite verificar ofertas.
	if actor.Rol != modelos.RolAdmin {
		return r, ErrForbidden
	}

	if s.Pagos == nil {
		return r, errors.New("repositorio de pagos no disponible")
	}

	r, err := s.Repo.Guardar(r)
	if err != nil {
		return r, err
	}

	_, err = s.Pagos.GuardarPago(p)
	if err != nil {
		return r, err
	}

	s.Repo.RegistrarPropietario(r.ID, actor.UsuarioID)

	return r, nil
}

func (s Servicio) PuedeConsultar(id uint, actor Actor) bool {
	if actor.Rol == modelos.RolAdmin {
		return true
	}

	if actor.Rol == modelos.RolCliente && actor.UsuarioID != 0 {
		return s.Repo.EsPropietario(id, actor.UsuarioID)
	}

	return false
}

func (s Servicio) ListarPorActor(actor Actor) []modelos.Reserva {
	resultado := make([]modelos.Reserva, 0)

	for _, r := range s.Repo.Listar() {
		if s.PuedeConsultar(r.ID, actor) {
			resultado = append(resultado, r)
		}
	}

	return resultado
}

func (s Servicio) ObtenerPorActor(
	id uint,
	actor Actor,
) (modelos.Reserva, error) {
	r, err := s.Obtener(id)
	if err != nil {
		return r, err
	}

	if !s.PuedeConsultar(id, actor) {
		return modelos.Reserva{}, ErrForbidden
	}

	return r, nil
}
