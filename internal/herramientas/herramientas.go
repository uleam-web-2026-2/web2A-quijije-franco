package herramientas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
)

type Filtro struct {
	Estado string `json:"estado,omitempty" jsonschema:"Filtrar reservas por estado"`
}

type Consulta struct {
	ID uint `json:"id" jsonschema:"Identificador de la reserva"`
}

type NuevaReserva struct {
	OfertaID uint    `json:"oferta_id" jsonschema:"Identificador de la oferta aceptada"`
	Inicio   string  `json:"inicio" jsonschema:"Fecha de inicio en formato RFC3339"`
	Fin      string  `json:"fin" jsonschema:"Fecha de fin en formato RFC3339"`
	Monto    float64 `json:"monto" jsonschema:"Monto acordado de la oferta"`
}

type CambioEstado struct {
	ID     uint   `json:"id" jsonschema:"Identificador de la reserva"`
	Estado string `json:"estado" jsonschema:"Nuevo estado: confirmada o cancelada"`
}

type ListaReservas struct {
	Reservas []modelos.Reserva `json:"reservas"`
}

func registrar(nombre string, actor reservas.Actor, err error) error {
	resultado := "ok"

	if err != nil {
		resultado = "error"
	}

	slog.Info("herramienta_mcp",
		"herramienta", nombre,
		"usuario_id", actor.UsuarioID,
		"rol", actor.Rol,
		"resultado", resultado,
	)

	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, reservas.ErrForbidden):
		return fmt.Errorf("403: acceso prohibido")
	case errors.Is(err, reservas.ErrNotFound):
		return fmt.Errorf("404: reserva no encontrada")
	case errors.Is(err, reservas.ErrTransicion),
		errors.Is(err, reservas.ErrPagoNoVerificado),
		errors.Is(err, reservas.ErrOfertaInvalida),
		errors.Is(err, reservas.ErrMontoInvalido):
		return fmt.Errorf("422: operacion no permitida")
	default:
		return fmt.Errorf("500: no se pudo realizar la operacion")
	}
}

func Nuevo(
	servicio reservas.Servicio,
	actor reservas.Actor,
	notificar func(uint, string),
) *mcp.Server {

	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "reservas-deportivas",
		Version: "1.0.0",
	}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "mis_reservas",
		Description: "Lista las reservas que el usuario tiene permiso de consultar.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in Filtro) (
		*mcp.CallToolResult, ListaReservas, error,
	) {
		salida := ListaReservas{
			Reservas: make([]modelos.Reserva, 0),
		}

		for _, r := range servicio.ListarPorActor(actor) {
			if in.Estado == "" || r.Estado == in.Estado {
				salida.Reservas = append(salida.Reservas, r)
			}
		}

		return nil, salida, registrar("mis_reservas", actor, nil)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "ver_reserva",
		Description: "Consulta una reserva respetando los permisos del usuario.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in Consulta) (
		*mcp.CallToolResult, modelos.Reserva, error,
	) {
		r, err := servicio.ObtenerPorActor(in.ID, actor)

		if err != nil {
			r = modelos.Reserva{}
		}

		return nil, r, registrar("ver_reserva", actor, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "reservar",
		Description: "Crea una reserva pendiente a partir de una oferta aceptada.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in NuevaReserva) (
		*mcp.CallToolResult, modelos.Reserva, error,
	) {
		inicio, e1 := time.Parse(time.RFC3339, in.Inicio)
		fin, e2 := time.Parse(time.RFC3339, in.Fin)

		if e1 != nil || e2 != nil ||
			!fin.After(inicio) ||
			in.OfertaID == 0 ||
			in.Monto <= 0 ||
			math.IsNaN(in.Monto) ||
			math.IsInf(in.Monto, 0) {

			return nil, modelos.Reserva{},
				registrar("reservar", actor, reservas.ErrMontoInvalido)
		}

		r := modelos.Reserva{
			OfertaID:          in.OfertaID,
			Inicio:            inicio,
			Fin:               fin,
			MontoAcordado:     in.Monto,
			ComisionApp:       in.Monto * 0.10,
			MontoProveedor:    in.Monto * 0.90,
			Estado:            modelos.ReservaPendiente,
			EstadoLiquidacion: "pendiente",
		}

		p := modelos.Pago{
			OfertaID:  in.OfertaID,
			Monto:     in.Monto,
			Estado:    "pendiente",
			FechaPago: time.Now(),
		}

		creada, err := servicio.Crear(r, p, actor)

		if err != nil {
			creada = modelos.Reserva{}
		}

		return nil, creada, registrar("reservar", actor, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "cambiar_estado",
		Description: "Confirma o cancela una reserva. Solo para administradores.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CambioEstado) (
		*mcp.CallToolResult, modelos.Reserva, error,
	) {
		if actor.Rol != modelos.RolAdmin {
			return nil, modelos.Reserva{},
				registrar("cambiar_estado", actor, reservas.ErrForbidden)
		}

		if in.Estado != modelos.ReservaConfirmada &&
			in.Estado != modelos.ReservaCancelada {

			return nil, modelos.Reserva{},
				registrar("cambiar_estado", actor, reservas.ErrTransicion)
		}

		r, err := servicio.CambiarEstado(
			in.ID, in.Estado, time.Now(), actor,
		)

		if err == nil && notificar != nil {
			notificar(r.ID, r.Estado)
		}

		if err != nil {
			r = modelos.Reserva{}
		}

		return nil, r, registrar("cambiar_estado", actor, err)
	})

	return srv
}

func Manejador(
	servicio reservas.Servicio,
	notificar func(uint, string),
) http.Handler {

	handler := mcp.NewStreamableHTTPHandler(
		func(r *http.Request) *mcp.Server {
			c := auth.ClaimsFrom(r)

			if c == nil || c.UsuarioID == 0 {
				return nil
			}

			actor := reservas.Actor{
				UsuarioID: c.UsuarioID,
				Rol:       c.Rol,
			}

			return Nuevo(servicio, actor, notificar)
		},
		&mcp.StreamableHTTPOptions{
			Stateless:                  true,
			DisableLocalhostProtection: true,
		},
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Host {
		case "sportmatch-api-95ip.onrender.com",
			"localhost:8080", "localhost:8081",
			"127.0.0.1:8080", "127.0.0.1:8081",
			"localhost", "127.0.0.1":
		default:
			http.Error(w, "Host no permitido", http.StatusForbidden)
			return
		}

		origin := r.Header.Get("Origin")
		switch origin {
		case "", "https://sportmatch-cliente.onrender.com",
			"https://sportmatch-api-95ip.onrender.com",
			"http://localhost:5173", "http://localhost:3000":
		default:
			http.Error(w, "Origen no permitido", http.StatusForbidden)
			return
		}

		handler.ServeHTTP(w, r)
	})
}
