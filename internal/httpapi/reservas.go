package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
)

type ReservasHandler struct {
	Service   reservas.Servicio
	Notificar func(uint, string)
}

func NewReservasHandler(s reservas.Servicio) *ReservasHandler {
	return &ReservasHandler{Service: s}
}

func (h *ReservasHandler) Listar(w http.ResponseWriter, r *http.Request) {
	c := auth.ClaimsFrom(r)

	actor := reservas.Actor{
		UsuarioID: c.UsuarioID,
		Rol:       c.Rol,
	}

	respuesta.Exito(w, 200, h.Service.ListarPorActor(actor))
}

func (h *ReservasHandler) Obtener(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)

	if e != nil || id == 0 {
		respuesta.Error(w, 400, "id_invalido", "el id debe ser positivo")
		return
	}

	c := auth.ClaimsFrom(r)

	x, e := h.Service.ObtenerPorActor(
		uint(id),
		reservas.Actor{
			UsuarioID: c.UsuarioID,
			Rol:       c.Rol,
		},
	)

	if e == reservas.ErrForbidden {
		respuesta.Error(w, 403, "acceso_denegado", "No tiene permiso para consultar esta reserva")
		return
	}

	if e != nil {
		respuesta.Error(w, 404, "no_encontrado", "Reserva no encontrada")
		return
	}

	respuesta.Exito(w, 200, x)
}

func (h *ReservasHandler) Crear(w http.ResponseWriter, r *http.Request) {
	var in struct {
		modelos.Reserva
		PagoEstado string `json:"pago_estado"`
		PagoURL    string `json:"pago_url"`
	}

	if json.NewDecoder(r.Body).Decode(&in) != nil ||
		in.OfertaID == 0 ||
		in.Inicio.IsZero() ||
		in.Fin.IsZero() ||
		!in.Fin.After(in.Inicio) ||
		in.MontoAcordado <= 0 {

		respuesta.Error(w, 422, "datos_invalidos", "inicio, fin y monto deben ser válidos")
		return
	}

	c := auth.ClaimsFrom(r)

	estadoPago := in.PagoEstado

	if estadoPago == "" {
		estadoPago = "pendiente"
	}

	if estadoPago != "pendiente" &&
		estadoPago != "verificado" &&
		estadoPago != "rechazado" {

		respuesta.Error(w, 422, "datos_invalidos", "pago_estado inválido")
		return
	}

	if estadoPago == "verificado" && c.Rol != modelos.RolAdmin {
		respuesta.Error(w, 403, "rol_no_autorizado", "solo el administrador puede verificar un pago")
		return
	}

	x := in.Reserva
	x.Estado = modelos.ReservaPendiente
	x.EstadoLiquidacion = "pendiente"
	x.ComisionApp = x.MontoAcordado * 0.10
	x.MontoProveedor = x.MontoAcordado - x.ComisionApp

	pago := modelos.Pago{
		OfertaID:       x.OfertaID,
		Monto:          x.MontoAcordado,
		URLComprobante: in.PagoURL,
		Estado:         estadoPago,
		FechaPago:      time.Now(),
	}

	x, err := h.Service.Crear(
		x,
		pago,
		reservas.Actor{
			UsuarioID: c.UsuarioID,
			Rol:       c.Rol,
		},
	)

	if err != nil {

		// Validar permisos del usuario.
		if err == reservas.ErrForbidden {
			respuesta.Error(
				w,
				403,
				"acceso_denegado",
				"No tiene permiso para reservar esta oferta",
			)
			return
		}

		// Validar existencia, estado y vigencia de la oferta.
		if err == reservas.ErrOfertaInvalida {
			respuesta.Error(
				w,
				422,
				"oferta_invalida",
				"La oferta no existe, no esta aceptada o ha vencido",
			)
			return
		}

		// Validar que el monto coincida con PostgreSQL.
		if err == reservas.ErrMontoInvalido {
			respuesta.Error(
				w,
				422,
				"monto_invalido",
				"El monto no coincide con el precio de la oferta",
			)
			return
		}

		// Manejar errores internos de persistencia.
		log.Printf("Error al crear reserva y pago: %v", err)

		respuesta.Error(
			w,
			500,
			"error_persistencia",
			"No se pudo registrar la reserva y el pago",
		)
		return
	}

	respuesta.Exito(w, 201, x)
}

func (h *ReservasHandler) CambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)

	if e != nil {
		respuesta.Error(w, 400, "id_invalido", "id inválido")
		return
	}

	var in struct {
		Estado string `json:"estado"`
	}

	if json.NewDecoder(r.Body).Decode(&in) != nil || in.Estado == "" {
		respuesta.Error(w, 422, "datos_invalidos", "se requiere estado")
		return
	}

	c := auth.ClaimsFrom(r)

	x, e := h.Service.CambiarEstado(
		uint(id),
		in.Estado,
		time.Now(),
		reservas.Actor{
			UsuarioID: c.UsuarioID,
			Rol:       c.Rol,
		},
	)

	if e == reservas.ErrNotFound {
		respuesta.Error(w, 404, "no_encontrado", e.Error())
		return
	}

	if e == reservas.ErrTransicion {
		respuesta.Error(w, 422, "transicion_prohibida", e.Error())
		return
	}

	if e == reservas.ErrPagoNoVerificado {
		respuesta.Error(w, 422, "pago_no_verificado", e.Error())
		return
	}

	if e == reservas.ErrForbidden {
		respuesta.Error(w, 403, "rol_no_autorizado", e.Error())
		return
	}

	if e != nil {
		respuesta.Error(w, 500, "error_interno", "no se pudo cambiar el estado")
		return
	}

	if h.Notificar != nil {
		h.Notificar(x.ID, x.Estado)
	}

	respuesta.Exito(w, 200, x)
}
