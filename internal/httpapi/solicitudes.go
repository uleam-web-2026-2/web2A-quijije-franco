package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
)

type entradaSolicitud struct {
	Fecha       time.Time `json:"fecha_evento"`
	Duracion    int       `json:"duracion_minutos"`
	Personas    int       `json:"cantidad_personas"`
	Presupuesto float64   `json:"presupuesto_maximo"`
}

func leerSolicitud(w http.ResponseWriter, r *http.Request) (entradaSolicitud, bool) {
	var e entradaSolicitud
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if dec.Decode(&e) != nil ||
		!e.Fecha.After(time.Now()) ||
		e.Duracion < 30 || e.Duracion > 480 ||
		e.Personas < 1 || e.Personas > 1000 ||
		e.Presupuesto <= 0 || e.Presupuesto > 100000 {
		respuesta.Error(w, 422, "datos_invalidos", "Revise los datos de la solicitud")
		return e, false
	}
	return e, true
}

func idSolicitud(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		respuesta.Error(w, 400, "id_invalido", "Identificador invalido")
		return 0, false
	}
	return id, true
}

func (h CatalogosHandler) RutasSolicitudes(p chi.Router) {

	p.With(auth.RequireRole("cliente")).Post("/solicitudes",
		func(w http.ResponseWriter, r *http.Request) {
			e, ok := leerSolicitud(w, r)
			if !ok {
				return
			}

			c := auth.ClaimsFrom(r)
			var id int64

			err := h.DB.QueryRowContext(r.Context(), `
                INSERT INTO solicitudes(
                    cliente_id,fecha_evento,duracion_minutos,
                    cantidad_personas,presupuesto_maximo,estado
                )
                SELECT cliente_id,$2,$3,$4,$5,'abierta'
                FROM clientes WHERE usuario_id=$1
                RETURNING solicitud_id
            `, c.UsuarioID, e.Fecha, e.Duracion, e.Personas, e.Presupuesto).Scan(&id)

			if err == sql.ErrNoRows {
				respuesta.Error(w, 403, "sin_perfil", "Perfil no disponible")
				return
			}
			if err != nil {
				respuesta.Error(w, 500, "error_interno", "No se pudo crear la solicitud")
				return
			}

			respuesta.Exito(w, 201, map[string]any{
				"solicitud_id": id, "estado": "abierta",
			})
		})

	p.With(auth.RequireRole("admin", "cliente", "proveedor")).
		Get("/solicitudes/{id}", func(w http.ResponseWriter, r *http.Request) {
			id, ok := idSolicitud(w, r)
			if !ok {
				return
			}

			c := auth.ClaimsFrom(r)
			var datos []byte

			err := h.DB.QueryRowContext(r.Context(), `
                SELECT row_to_json(s)
                FROM solicitudes s
                JOIN clientes c ON c.cliente_id=s.cliente_id
                WHERE s.solicitud_id=$1
                AND ($2='admin'
                  OR ($2='cliente' AND c.usuario_id=$3)
                  OR ($2='proveedor' AND s.estado='abierta'))
            `, id, c.Rol, c.UsuarioID).Scan(&datos)

			if err == sql.ErrNoRows {
				respuesta.Error(w, 404, "no_encontrada", "Solicitud no disponible")
				return
			}
			if err != nil {
				respuesta.Error(w, 500, "error_interno", "No se pudo consultar")
				return
			}

			respuesta.Exito(w, 200, json.RawMessage(datos))
		})

	p.With(auth.RequireRole("cliente")).
		Put("/solicitudes/{id}", func(w http.ResponseWriter, r *http.Request) {
			id, ok := idSolicitud(w, r)
			if !ok {
				return
			}
			e, ok := leerSolicitud(w, r)
			if !ok {
				return
			}

			c := auth.ClaimsFrom(r)

			resultado, err := h.DB.ExecContext(r.Context(), `
                UPDATE solicitudes s
                SET fecha_evento=$3,duracion_minutos=$4,
                    cantidad_personas=$5,presupuesto_maximo=$6
                FROM clientes c
                WHERE s.cliente_id=c.cliente_id
                  AND s.solicitud_id=$1
                  AND c.usuario_id=$2
                  AND s.estado='abierta'
                  AND NOT EXISTS(
                    SELECT 1 FROM ofertas o
                    WHERE o.solicitud_id=s.solicitud_id
                  )
            `, id, c.UsuarioID, e.Fecha, e.Duracion, e.Personas, e.Presupuesto)

			if err != nil {
				respuesta.Error(w, 500, "error_interno", "No se pudo editar")
				return
			}

			n, _ := resultado.RowsAffected()
			if n == 0 {
				respuesta.Error(w, 409, "conflicto", "Solicitud no editable o no disponible")
				return
			}

			respuesta.Exito(w, 200, map[string]any{
				"solicitud_id": id, "estado": "abierta",
			})
		})

	p.With(auth.RequireRole("cliente")).
		Delete("/solicitudes/{id}", func(w http.ResponseWriter, r *http.Request) {
			id, ok := idSolicitud(w, r)
			if !ok {
				return
			}

			c := auth.ClaimsFrom(r)

			resultado, err := h.DB.ExecContext(r.Context(), `
                UPDATE solicitudes s
                SET estado='cancelada'
                FROM clientes c
                WHERE s.cliente_id=c.cliente_id
                  AND s.solicitud_id=$1
                  AND c.usuario_id=$2
                  AND s.estado='abierta'
            `, id, c.UsuarioID)

			if err != nil {
				respuesta.Error(w, 500, "error_interno", "No se pudo cancelar")
				return
			}

			n, _ := resultado.RowsAffected()
			if n == 0 {
				respuesta.Error(w, 409, "conflicto", "Solicitud no cancelable o no disponible")
				return
			}

			w.WriteHeader(204)
		})

	p.With(auth.RequireRole("proveedor")).
		Post("/solicitudes/{id}/ofertas", func(w http.ResponseWriter, r *http.Request) {
			id, ok := idSolicitud(w, r)
			if !ok {
				return
			}

			var e struct {
				CanchaID int64     `json:"cancha_id"`
				Monto    float64   `json:"monto_total"`
				Detalle  string    `json:"detalle"`
				Vence    time.Time `json:"vence_en"`
			}

			r.Body = http.MaxBytesReader(w, r.Body, 4096)
			dec := json.NewDecoder(r.Body)
			dec.DisallowUnknownFields()

			if dec.Decode(&e) != nil ||
				e.CanchaID <= 0 ||
				e.Monto <= 0 || e.Monto > 100000 ||
				len(e.Detalle) > 1000 ||
				!e.Vence.After(time.Now()) {
				respuesta.Error(w, 422, "datos_invalidos", "Revise los datos de la oferta")
				return
			}

			c := auth.ClaimsFrom(r)
			var ofertaID int64

			err := h.DB.QueryRowContext(r.Context(), `
                INSERT INTO ofertas(
                    solicitud_id,complejo_id,cancha_id,
                    monto_total,detalle,vence_en,estado
                )
                SELECT s.solicitud_id,co.complejo_id,
                       ca.cancha_id,$4,$5,$6,'pendiente'
                FROM solicitudes s
                JOIN canchas ca ON ca.cancha_id=$2
                JOIN complejos co ON co.complejo_id=ca.complejo_id
                JOIN proveedores p ON p.proveedor_id=co.proveedor_id
                WHERE s.solicitud_id=$1
                  AND s.estado='abierta'
                  AND s.fecha_evento>NOW()
                  AND p.usuario_id=$3
                  AND ca.capacidad>=s.cantidad_personas
                  AND $4<=s.presupuesto_maximo
                  AND $6<=s.fecha_evento
                RETURNING oferta_id
            `, id, e.CanchaID, c.UsuarioID, e.Monto, e.Detalle, e.Vence).Scan(&ofertaID)

			if err == sql.ErrNoRows {
				respuesta.Error(w, 422, "oferta_invalida", "Solicitud o cancha no disponible")
				return
			}
			if err != nil {
				respuesta.Error(w, 500, "error_interno", "No se pudo crear la oferta")
				return
			}

			respuesta.Exito(w, 201, map[string]any{
				"oferta_id": ofertaID, "estado": "pendiente",
			})
		})
}
