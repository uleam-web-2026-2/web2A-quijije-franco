package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
)

type CatalogosHandler struct {
	DB *sql.DB
}

func (h CatalogosHandler) consultar(
	w http.ResponseWriter,
	r *http.Request,
	consulta string,
	args ...any,
) {
	var datos []byte

	err := h.DB.QueryRowContext(
		r.Context(),
		consulta,
		args...,
	).Scan(&datos)

	if err != nil {
		respuesta.Error(w, 500, "consulta_fallida",
			"No se pudo consultar la informacion")
		return
	}

	respuesta.Exito(w, 200, json.RawMessage(datos))
}

func (h CatalogosHandler) Rutas(p chi.Router) {

	p.With(auth.RequireRole("admin")).Get("/usuarios",
		func(w http.ResponseWriter, r *http.Request) {
			h.consultar(w, r, `
                SELECT COALESCE(json_agg(t),'[]'::json)
                FROM (
                    SELECT usuario_id,nombre,correo,rol
                    FROM usuarios ORDER BY usuario_id
                ) t`)
		})

	p.With(auth.RequireRole("admin")).Get("/clientes",
		func(w http.ResponseWriter, r *http.Request) {
			h.consultar(w, r, `
                SELECT COALESCE(json_agg(t),'[]'::json)
                FROM (
                    SELECT cliente_id,usuario_id
                    FROM clientes ORDER BY cliente_id
                ) t`)
		})

	p.With(auth.RequireRole("admin")).Get("/proveedores",
		func(w http.ResponseWriter, r *http.Request) {
			h.consultar(w, r, `
                SELECT COALESCE(json_agg(t),'[]'::json)
                FROM (
                    SELECT p.proveedor_id,p.usuario_id,u.nombre
                    FROM proveedores p
                    JOIN usuarios u ON u.usuario_id=p.usuario_id
                    ORDER BY p.proveedor_id
                ) t`)
		})

	p.With(auth.RequireRole("admin", "cliente", "proveedor")).
		Get("/complejos",
			func(w http.ResponseWriter, r *http.Request) {
				h.consultar(w, r, `
                SELECT COALESCE(json_agg(t),'[]'::json)
                FROM (
                    SELECT complejo_id,proveedor_id,
                           nombre,direccion,ciudad
                    FROM complejos ORDER BY complejo_id
                ) t`)
			})

	p.With(auth.RequireRole("admin", "cliente", "proveedor")).
		Get("/solicitudes",
			func(w http.ResponseWriter, r *http.Request) {
				c := auth.ClaimsFrom(r)
				h.consultar(w, r, `
                SELECT COALESCE(json_agg(t),'[]'::json)
                FROM (
                    SELECT s.*
                    FROM solicitudes s
                    JOIN clientes c ON c.cliente_id=s.cliente_id
                    WHERE $1='admin'
                       OR ($1='cliente' AND c.usuario_id=$2)
                       OR ($1='proveedor' AND s.estado='abierta')
                    ORDER BY s.solicitud_id
                ) t`, c.Rol, c.UsuarioID)
			})

	p.With(auth.RequireRole("admin", "cliente", "proveedor")).
		Get("/ofertas",
			func(w http.ResponseWriter, r *http.Request) {
				c := auth.ClaimsFrom(r)
				h.consultar(w, r, `
                SELECT COALESCE(json_agg(t),'[]'::json)
                FROM (
                    SELECT o.*
                    FROM ofertas o
                    JOIN solicitudes s
                        ON s.solicitud_id=o.solicitud_id
                    JOIN clientes c
                        ON c.cliente_id=s.cliente_id
                    JOIN complejos co
                        ON co.complejo_id=o.complejo_id
                    JOIN proveedores p
                        ON p.proveedor_id=co.proveedor_id
                    WHERE $1='admin'
                       OR ($1='cliente' AND c.usuario_id=$2)
                       OR ($1='proveedor' AND p.usuario_id=$2)
                    ORDER BY o.oferta_id
                ) t`, c.Rol, c.UsuarioID)
			})

	p.With(auth.RequireRole("admin", "cliente")).
		Get("/pagos",
			func(w http.ResponseWriter, r *http.Request) {
				c := auth.ClaimsFrom(r)
				h.consultar(w, r, `
                SELECT COALESCE(json_agg(t),'[]'::json)
                FROM (
                    SELECT sp.reserva_id,sp.monto,
                           sp.monto_cobrado,sp.estado,sp.cupon
                    FROM solicitudes_pago sp
                    JOIN reservas r ON r.reserva_id=sp.reserva_id
                    JOIN ofertas o ON o.oferta_id=r.oferta_id
                    JOIN solicitudes s
                        ON s.solicitud_id=o.solicitud_id
                    JOIN clientes c ON c.cliente_id=s.cliente_id
                    WHERE $1='admin' OR c.usuario_id=$2
                    ORDER BY sp.reserva_id
                ) t`, c.Rol, c.UsuarioID)
			})
}
