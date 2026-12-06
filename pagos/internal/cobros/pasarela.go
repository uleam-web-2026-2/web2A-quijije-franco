package cobros

import (
	"context"
	"time"
)

const (
	TarjetaAprobada  = "4242424242424242"
	TarjetaRechazada = "4000000000000002"
)

type Pasarela interface {
	Cobrar(
		ctx context.Context,
		clave string,
		tarjeta string,
		monto int64,
	) (bool, string, error)
}

type PasarelaDePrueba struct{}

func (PasarelaDePrueba) Cobrar(
	ctx context.Context,
	clave string,
	tarjeta string,
	monto int64,
) (bool, string, error) {

	select {
	case <-ctx.Done():
		return false, "", ctx.Err()
	case <-time.After(time.Second):
	}

	switch tarjeta {
	case TarjetaAprobada:
		return true, "", nil

	case TarjetaRechazada:
		return false, "la tarjeta fue rechazada", nil

	default:
		return false, "esa no es una tarjeta de prueba", nil
	}
}
