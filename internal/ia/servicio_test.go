package ia

import (
	"context"
	"errors"
	"testing"
	"time"
)

type modeloPrueba struct {
	texto string
	err   error
}

func (m modeloPrueba) Generar(
	ctx context.Context,
	mensaje string,
) (string, error) {
	return m.texto, m.err
}

func TestRecomendacionExitosa(t *testing.T) {
	servicio := Servicio{
		Proveedor: "gemini",
		Modelo: modeloPrueba{
			texto: "Organiza dos equipos de cinco jugadores.",
		},
	}

	resultado, err := servicio.Recomendar(
		context.Background(),
		Solicitud{
			Deporte:       "futbol",
			Presupuesto:   60,
			Participantes: 10,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !resultado.Disponible {
		t.Fatal("Se esperaba una recomendacion disponible")
	}

	if resultado.Recomendacion == "" {
		t.Fatal("La recomendacion esta vacia")
	}

	t.Log(resultado)
}

func TestProveedorNoDisponible(t *testing.T) {
	servicio := Servicio{
		Proveedor: "groq",
		Modelo: modeloPrueba{
			err: errors.New("proveedor no disponible"),
		},
	}

	inicio := time.Now()

	resultado, err := servicio.Recomendar(
		context.Background(),
		Solicitud{
			Deporte:       "futbol",
			Presupuesto:   60,
			Participantes: 10,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if resultado.Disponible {
		t.Fatal("El proveedor deberia estar no disponible")
	}

	if resultado.Recomendacion == "" {
		t.Fatal("No se genero una respuesta alternativa")
	}

	if time.Since(inicio) >= 15*time.Second {
		t.Fatal("Se supero el tiempo permitido")
	}

	t.Log(resultado)
}

func TestSolicitudInvalida(t *testing.T) {
	servicio := Servicio{}

	casos := []Solicitud{
		{Deporte: "invalido", Presupuesto: 60, Participantes: 10},
		{Deporte: "futbol", Presupuesto: -1, Participantes: 10},
		{Deporte: "futbol", Presupuesto: 60, Participantes: 0},
	}

	for _, solicitud := range casos {
		_, err := servicio.Recomendar(
			context.Background(),
			solicitud,
		)

		if !errors.Is(err, ErrSolicitudInvalida) {
			t.Fatal("Se esperaba solicitud invalida")
		}
	}
}

func TestLimitePorUsuario(t *testing.T) {
	limitador := NuevoLimitador()

	for i := 1; i <= 20; i++ {
		if !limitador.Permitir(1) {
			t.Fatalf("Peticion %d bloqueada incorrectamente", i)
		}
	}

	if limitador.Permitir(1) {
		t.Fatal("La peticion 21 debia ser bloqueada")
	}

	if !limitador.Permitir(2) {
		t.Fatal("Otro usuario no deberia estar bloqueado")
	}

	t.Log("20 peticiones permitidas; peticion 21 bloqueada")
}

func TestCambioProveedor(t *testing.T) {
	for _, nombre := range []string{"gemini", "groq"} {
		t.Run(nombre, func(t *testing.T) {
			t.Setenv("IA_PROVEEDOR", nombre)

			servicio := DesdeEntorno()

			if servicio.Proveedor != nombre {
				t.Fatal("Proveedor incorrecto")
			}

			if servicio.Modelo == nil {
				t.Fatal("Modelo no configurado")
			}
		})
	}
}

type modeloLento struct{}

func (modeloLento) Generar(ctx context.Context, mensaje string) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}

func TestTiempoEsperaProveedor(t *testing.T) {
	servicio := Servicio{
		Proveedor: "gemini",
		Modelo:    modeloLento{},
	}

	inicio := time.Now()

	resultado, err := servicio.Recomendar(
		context.Background(),
		Solicitud{
			Deporte:       "futbol",
			Presupuesto:   60,
			Participantes: 10,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if resultado.Disponible || resultado.Recomendacion == "" {
		t.Fatal("Respuesta alternativa incorrecta")
	}

	if time.Since(inicio) >= 15*time.Second {
		t.Fatal("Tiempo maximo superado")
	}

	t.Logf("Respuesta alternativa en %v", time.Since(inicio))
}
