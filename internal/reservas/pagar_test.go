package reservas

import (
	"context"
	"errors"
	"testing"
)

func TestPagarTarjetaInvalida(t *testing.T) {
	s := Servicio{}

	_, err := s.Pagar(
		context.Background(),
		1,
		Actor{
			UsuarioID: 1,
			Rol:       "cliente",
		},
		"123456",
		"",
	)

	if !errors.Is(err, ErrTarjetaInvalida) {
		t.Fatalf("error inesperado: %v", err)
	}
}

func TestPagarRolNoAutorizado(t *testing.T) {
	s := Servicio{}

	_, err := s.Pagar(
		context.Background(),
		1,
		Actor{
			UsuarioID: 1,
			Rol:       "proveedor",
		},
		"4242424242424242",
		"",
	)

	if !errors.Is(err, ErrNoEsSuya) {
		t.Fatalf("error inesperado: %v", err)
	}
}

func TestResolverPagoMensajeInvalido(t *testing.T) {
	s := Servicio{}

	err := s.ResolverPago(
		context.Background(),
		CobroResuelto{},
		nil,
	)

	if !errors.Is(err, ErrResultadoInvalido) {
		t.Fatalf("error inesperado: %v", err)
	}
}
