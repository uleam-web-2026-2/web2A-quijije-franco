package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
)

func TestSeguridadIA(t *testing.T) {
	secreto := "secreto-de-pruebas-ia-12345678901234567890"

	t.Setenv("JWT_SECRET", secreto)
	t.Setenv("IA_PROVEEDOR", "no_configurado")

	router := NewRouter()
	autenticador := auth.New(secreto)

	cliente, err := autenticador.Token(2, "cliente")
	if err != nil {
		t.Fatal(err)
	}

	admin, err := autenticador.Token(1, "admin")
	if err != nil {
		t.Fatal(err)
	}

	valido := `{"deporte":"futbol","presupuesto":60,"participantes":10}`
	invalido := `{"deporte":"invalido","presupuesto":-1,"participantes":0}`

	consultar := func(token, cuerpo string) int {
		req := httptest.NewRequest(
			http.MethodPost,
			"/ia/recomendar",
			strings.NewReader(cuerpo),
		)

		req.Header.Set("Content-Type", "application/json")

		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		respuesta := httptest.NewRecorder()
		router.ServeHTTP(respuesta, req)

		return respuesta.Code
	}

	casos := []struct {
		nombre   string
		token    string
		cuerpo   string
		esperado int
	}{
		{"Sin token", "", valido, 401},
		{"Token invalido", "invalido", valido, 401},
		{"Rol incorrecto", admin, valido, 403},
		{"Solicitud invalida", cliente, invalido, 422},
	}

	for _, caso := range casos {
		obtenido := consultar(caso.token, caso.cuerpo)

		if obtenido != caso.esperado {
			t.Fatalf("%s: esperado %d, obtenido %d",
				caso.nombre, caso.esperado, obtenido)
		}

		t.Logf("%s: HTTP %d", caso.nombre, obtenido)
	}

	router = NewRouter()

	for i := 1; i <= 20; i++ {
		if codigo := consultar(cliente, valido); codigo != 200 {
			t.Fatalf("Peticion %d: HTTP %d", i, codigo)
		}
	}

	if codigo := consultar(cliente, valido); codigo != 429 {
		t.Fatalf("Peticion 21: esperado 429, obtenido %d", codigo)
	}

	t.Log("20 peticiones permitidas; peticion 21: HTTP 429")
}
