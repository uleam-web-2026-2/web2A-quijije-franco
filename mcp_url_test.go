package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
)

func TestMCPTokenURL(t *testing.T) {
	secreto := "clave-exclusiva-pruebas-url-mcp-2026"
	t.Setenv("JWT_SECRET", secreto)

	router := NewRouter()
	a := auth.New(secreto)

	cliente, err := a.Token(2, "cliente")
	if err != nil {
		t.Fatal(err)
	}

	proveedor, err := a.Token(3, "proveedor")
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre   string
		ruta     string
		metodo   string
		esperado int
	}{
		{"ClienteMCP", "/mcp?token=" + cliente, "POST", 200},
		{"TokenInvalido", "/mcp?token=invalido", "POST", 401},
		{"ProveedorMCP", "/mcp?token=" + proveedor, "POST", 403},
		{"URLNoPermitida", "/reservas?token=" + cliente, "GET", 401},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			cuerpo := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"prueba","version":"1.0"}}}`

			req := nuevaPeticionMCP(
				caso.metodo,
				caso.ruta,
				strings.NewReader(cuerpo),
			)

			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != caso.esperado {
				t.Fatalf("Esperado %d, recibido %d: %s",
					caso.esperado, w.Code, w.Body.String())
			}

			t.Logf("%s: HTTP %d", caso.nombre, w.Code)
		})
	}
}

func nuevaPeticionMCP(method, target string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, target, body)
	req.Host = "sportmatch-api-95ip.onrender.com"
	return req
}
