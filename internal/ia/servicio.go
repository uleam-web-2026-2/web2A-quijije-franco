package ia

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"
)

var ErrSolicitudInvalida = errors.New("solicitud invalida")

type Servicio struct {
	Modelo    Modelo
	Proveedor string
}

func (s Servicio) Recomendar(
	ctx context.Context,
	solicitud Solicitud,
) (Recomendacion, error) {

	deporte := strings.ToLower(strings.TrimSpace(solicitud.Deporte))

	switch deporte {
	case "futbol", "fútbol", "baloncesto", "basket",
		"voleibol", "tenis", "padel", "pádel":
	default:
		return Recomendacion{}, ErrSolicitudInvalida
	}

	if solicitud.Presupuesto <= 0 ||
		solicitud.Presupuesto > 10000 ||
		math.IsNaN(solicitud.Presupuesto) ||
		math.IsInf(solicitud.Presupuesto, 0) ||
		solicitud.Participantes < 1 ||
		solicitud.Participantes > 100 {
		return Recomendacion{}, ErrSolicitudInvalida
	}

	alternativa := Recomendacion{
		Proveedor:  s.Proveedor,
		Disponible: false,
		Recomendacion: fmt.Sprintf(
			"El asistente no esta disponible temporalmente. "+
				"Busca una cancha de %s para %d participantes "+
				"dentro de tu presupuesto de %.2f USD. "+
				"Verifica el precio y la disponibilidad antes de reservar.",
			deporte,
			solicitud.Participantes,
			solicitud.Presupuesto,
		),
	}

	if s.Modelo == nil {
		return alternativa, nil
	}

	mensaje := fmt.Sprintf(
		"Eres un asistente de reservas deportivas. "+
			"Responde en espanol con un maximo de 150 palabras. "+
			"Deporte: %s. Presupuesto total: %.2f USD. "+
			"Participantes: %d. "+
			"Sugiere el tipo de cancha, organizacion de participantes "+
			"y consejos para aprovechar el presupuesto. "+
			"No inventes establecimientos, precios reales ni disponibilidad. "+
			"No afirmes que una reserva ha sido realizada.",
		deporte,
		solicitud.Presupuesto,
		solicitud.Participantes,
	)

	contexto, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()

	texto, err := s.Modelo.Generar(contexto, mensaje)

	if err != nil || strings.TrimSpace(texto) == "" {
		slog.Warn("ia_no_disponible", "proveedor", s.Proveedor)
		return alternativa, nil
	}

	slog.Info("ia_recomendacion", "proveedor", s.Proveedor)

	return Recomendacion{
		Proveedor:     s.Proveedor,
		Recomendacion: texto,
		Disponible:    true,
	}, nil
}
