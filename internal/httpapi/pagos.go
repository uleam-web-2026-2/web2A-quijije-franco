package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
)

func (h *ReservasHandler) Pagar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id == 0 {
		respuesta.Error(w, 400, "id_invalido", "ID invalido")
		return
	}

	var in struct {
		Metodo  string `json:"metodo"`
		Tarjeta string `json:"tarjeta"`
		Cupon   string `json:"cupon"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respuesta.Error(w, 400, "datos_invalidos", "JSON invalido")
		return
	}

	c := auth.ClaimsFrom(r)

	actor := reservas.Actor{
		UsuarioID: c.UsuarioID,
		Rol:       c.Rol,
	}

	var sol reservas.SolicitudPago

	switch in.Metodo {
	case "", reservas.MetodoTarjeta:
		sol, err = h.Service.Pagar(
			r.Context(), uint(id), actor,
			in.Tarjeta, in.Cupon,
		)

	case reservas.MetodoDeUna:
		sol, err = h.Service.PagarDeUna(
			r.Context(), uint(id), actor,
		)

	case reservas.MetodoEfectivo:
		sol, err = h.Service.PagarEfectivo(
			r.Context(), uint(id), actor,
		)

	default:
		respuesta.Error(w, 422, "metodo_invalido",
			"Metodo de pago no disponible")
		return
	}

	if err != nil {
		errorPago(w, err)
		return
	}

	respuesta.Exito(w, http.StatusAccepted, sol)
}

func (h *ReservasHandler) VerPago(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id == 0 {
		respuesta.Error(w, 400, "id_invalido", "ID invalido")
		return
	}

	c := auth.ClaimsFrom(r)

	actor := reservas.Actor{
		UsuarioID: c.UsuarioID,
		Rol:       c.Rol,
	}

	sol, err := h.Service.VerPago(
		r.Context(),
		uint(id),
		actor,
	)

	if err != nil {
		errorPago(w, err)
		return
	}

	respuesta.Exito(w, http.StatusOK, sol)
}

func errorPago(w http.ResponseWriter, err error) {
	switch {

	case errors.Is(err, reservas.ErrNoEsSuya):
		respuesta.Error(w, 403, "acceso_denegado",
			"No tiene permiso sobre esta reserva")

	case errors.Is(err, reservas.ErrNotFound),
		errors.Is(err, reservas.ErrPagoNoEncontrado):
		respuesta.Error(w, 404, "no_encontrado",
			"Reserva o pago no encontrado")

	case errors.Is(err, reservas.ErrPagoNoConfirmable):
		respuesta.Error(w, 409, "pago_no_confirmable",
			"El pago esta vencido, anulado o no puede confirmarse")

	case errors.Is(err, reservas.ErrPagoEnCurso):
		respuesta.Error(w, 409, "pago_en_curso",
			"Ya existe un pago pendiente o aprobado")

	case errors.Is(err, reservas.ErrNoPagable):
		respuesta.Error(w, 422, "reserva_no_pagable",
			"La reserva no se puede pagar")

	case errors.Is(err, reservas.ErrComprobanteInvalido):
		respuesta.Error(w, 422, "comprobante_invalido",
			"Ingrese un numero de comprobante valido")

	case errors.Is(err, reservas.ErrTarjetaInvalida):
		respuesta.Error(w, 422, "tarjeta_invalida",
			"Utilice una tarjeta de prueba")

	case errors.Is(err, reservas.ErrPagosNoDisponible):
		respuesta.Error(w, 503, "pagos_no_disponible",
			"Servicio de pagos no disponible")

	default:
		slog.Error("error interno de pagos")
		respuesta.Error(w, 500, "error_interno",
			"No se pudo procesar la solicitud")
	}
}

func (h *ReservasHandler) AtenderCobros(
	ctx context.Context,
	cuerpo []byte,
) error {

	var m reservas.CobroResuelto

	if err := json.Unmarshal(cuerpo, &m); err != nil {
		slog.Warn("mensaje de cobro invalido descartado")
		return nil
	}

	err := h.Service.ResolverPago(
		ctx,
		m,
		h.Notificar,
	)

	if errors.Is(err, reservas.ErrPagoNoEncontrado) ||
		errors.Is(err, reservas.ErrResultadoInvalido) {

		slog.Warn("resultado de cobro descartado",
			"clave", m.Clave)

		return nil
	}

	return err
}

func (h *ReservasHandler) ConfirmarEfectivo(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id == 0 {
		respuesta.Error(w, 400, "id_invalido", "ID invalido")
		return
	}

	c := auth.ClaimsFrom(r)

	if c == nil {
		respuesta.Error(w, 401, "no_autorizado", "Sesion requerida")
		return
	}

	if c.Rol != "admin" {
		respuesta.Error(w, 403, "acceso_denegado",
			"Solo el administrador puede confirmar pagos")
		return
	}

	actor := reservas.Actor{
		UsuarioID: c.UsuarioID,
		Rol:       c.Rol,
	}

	sol, err := h.Service.ConfirmarEfectivo(
		r.Context(),
		uint(id),
		chi.URLParam(r, "clave"),
		actor,
		h.Notificar,
	)

	if err != nil {
		errorPago(w, err)
		return
	}

	respuesta.Exito(w, http.StatusOK, sol)
}

func (h *ReservasHandler) ConfirmarDeUna(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)

	if err != nil || id == 0 {
		respuesta.Error(w, 400, "id_invalido", "ID invalido")
		return
	}

	c := auth.ClaimsFrom(r)

	if c == nil {
		respuesta.Error(w, 401, "no_autorizado", "Sesion requerida")
		return
	}

	if c.Rol != "admin" {
		respuesta.Error(w, 403, "acceso_denegado", "Solo el administrador puede confirmar pagos")
		return
	}

	var in struct {
		Comprobante string `json:"comprobante"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		respuesta.Error(w, 400, "datos_invalidos", "JSON invalido")
		return
	}

	actor := reservas.Actor{
		UsuarioID: c.UsuarioID,
		Rol:       c.Rol,
	}

	sol, err := h.Service.ConfirmarDeUna(
		r.Context(),
		uint(id),
		chi.URLParam(r, "clave"),
		in.Comprobante,
		actor,
		h.Notificar,
	)

	if err != nil {
		errorPago(w, err)
		return
	}

	respuesta.Exito(w, http.StatusOK, sol)
}
