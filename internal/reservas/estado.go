package reservas

import (
	"errors"
	"time"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

var ErrTransicion = errors.New(
	"transicion de estado no permitida",
)

func Transicionar(
	r modelos.Reserva,
	destino string,
	ahora time.Time,
) error {

	switch r.Estado {

	case modelos.ReservaPendiente:

		if destino == modelos.ReservaConfirmada ||
			destino == modelos.ReservaCancelada {
			return nil
		}

	case modelos.ReservaConfirmada:

		if destino == modelos.ReservaPagada {
			return nil
		}

		if destino == modelos.ReservaCancelada &&
			ahora.Before(r.Inicio) {
			return nil
		}

		if destino == modelos.ReservaCompletada &&
			!ahora.Before(r.Fin) {
			return nil
		}

	case modelos.ReservaPagada:

		if destino == modelos.ReservaCompletada &&
			!ahora.Before(r.Fin) {
			return nil
		}

		if destino == modelos.ReservaCancelada &&
			ahora.Before(r.Inicio) {
			return nil
		}
	}

	return ErrTransicion
}
