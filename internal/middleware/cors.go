package middleware

import (
	"net/http"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
)

func CORS(origenPermitido string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origen := r.Header.Get("Origin")
			if origen == origenPermitido {
				w.Header().Set("Access-Control-Allow-Origin", origenPermitido)
				w.Header().Add("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			}
			if r.Method == http.MethodOptions {
				if origen != "" && origen != origenPermitido {
					respuesta.Error(w, http.StatusForbidden, "origen_no_permitido", "el origen no está autorizado")
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
