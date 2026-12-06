package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
)

func TestMCPSeguridad(t *testing.T) {
	secreto := "clave-exclusiva-para-pruebas-mcp-2026"
	t.Setenv("JWT_SECRET", secreto)

	router := NewRouter()
	autenticacion := auth.New(secreto)

	proveedor, err := autenticacion.Token(3, "proveedor")
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre   string
		token    string
		esperado int
	}{
		{"SinToken", "", http.StatusUnauthorized},
		{"TokenInvalido", "token-invalido", http.StatusUnauthorized},
		{"Proveedor", proveedor, http.StatusForbidden},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			cuerpo := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`

			req := httptest.NewRequest(
				http.MethodPost,
				"/mcp",
				strings.NewReader(cuerpo),
			)

			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")

			if caso.token != "" {
				req.Header.Set("Authorization", "Bearer "+caso.token)
			}

			respuesta := httptest.NewRecorder()
			router.ServeHTTP(respuesta, req)

			if respuesta.Code != caso.esperado {
				t.Fatalf(
					"Esperado %d, recibido %d: %s",
					caso.esperado,
					respuesta.Code,
					respuesta.Body.String(),
				)
			}
		})
	}
}
