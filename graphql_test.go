package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
)

func TestGraphQL(t *testing.T) {
	secreto := "clave-exclusiva-pruebas-graphql-2026"

	t.Setenv("JWT_SECRET", secreto)

	router := NewRouter()
	autenticacion := auth.New(secreto)

	admin, err := autenticacion.Token(1, "admin")
	if err != nil {
		t.Fatal(err)
	}

	cliente, err := autenticacion.Token(2, "cliente")
	if err != nil {
		t.Fatal(err)
	}

	consulta := `{
        resumenReservas {
            total
            pendientes
            confirmadas
            pagadas
        }
    }`

	casos := []struct {
		nombre  string
		token   string
		query   string
		codigo  int
		mensaje string
	}{
		{
			"SinToken",
			"",
			consulta,
			401,
			"",
		},
		{
			"TokenInvalido",
			"token-invalido",
			consulta,
			401,
			"",
		},
		{
			"RolClienteProhibido",
			cliente,
			consulta,
			403,
			"",
		},
		{
			"ReporteReservas",
			admin,
			consulta,
			200,
			"",
		},
		{
			"ReporteFinanciero",
			admin,
			`{ resumenFinanciero {
                reservasPagadas
                montoAcordado
                comisionAcordada
                montoProveedorAcordado
            } }`,
			200,
			"",
		},
		{
			"ProfundidadExcesiva",
			admin,
			strings.Repeat("{ __schema ", 9) +
				"{ queryType { name } }" +
				strings.Repeat("}", 9),
			400,
			"limite de profundidad",
		},
		{
			"ComplejidadExcesiva",
			admin,
			"{ " + strings.Repeat("__typename ", 101) + " }",
			400,
			"limite de profundidad o complejidad",
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			cuerpo, err := json.Marshal(
				map[string]string{"query": caso.query},
			)

			if err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest(
				http.MethodPost,
				"/graphql",
				bytes.NewReader(cuerpo),
			)

			req.Header.Set(
				"Content-Type",
				"application/json",
			)

			if caso.token != "" {
				req.Header.Set(
					"Authorization",
					"Bearer "+caso.token,
				)
			}

			respuesta := httptest.NewRecorder()
			router.ServeHTTP(respuesta, req)

			if respuesta.Code != caso.codigo {
				t.Fatalf(
					"esperado %d, recibido %d: %s",
					caso.codigo,
					respuesta.Code,
					respuesta.Body.String(),
				)
			}

			if caso.codigo == 200 {
				var resultado map[string]interface{}

				if err := json.Unmarshal(
					respuesta.Body.Bytes(),
					&resultado,
				); err != nil {
					t.Fatal(err)
				}

				if resultado["errors"] != nil {
					t.Fatal(respuesta.Body.String())
				}

				if resultado["data"] == nil {
					t.Fatal("no se recibieron datos")
				}
			}

			if caso.mensaje != "" &&
				!strings.Contains(
					respuesta.Body.String(),
					caso.mensaje,
				) {
				t.Fatal(respuesta.Body.String())
			}

			t.Log(respuesta.Body.String())
		})
	}
}
