package cobros

import (
	"context"
	"errors"
)

const (
	Procesando = "procesando"
	Aprobado   = "aprobado"
	Rechazado  = "rechazado"
)

var ErrEnCurso = errors.New("cobro en curso")

type Pedido struct {
	Clave     string `json:"clave"`
	ReservaID uint   `json:"reserva_id"`
	Monto     int64  `json:"monto"`
	Cupon     string `json:"cupon"`
	Tarjeta   string `json:"tarjeta"`
}

type Resultado struct {
	Clave        string `json:"clave"`
	ReservaID    uint   `json:"reserva_id"`
	Estado       string `json:"estado"`
	MontoCobrado int64  `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

type Cobro struct {
	Clave        string
	ReservaID    uint
	Monto        int64
	Cupon        string
	MontoCobrado int64
	TarjetaFinal string
	Estado       string
	Motivo       string
	Reciente     bool
}

type Almacen interface {
	Registrar(context.Context, Cobro) (Cobro, bool, error)
	Descuento(context.Context, string) (int64, error)
	Finalizar(context.Context, Cobro) error
}

type Publicador interface {
	Publicar(context.Context, Resultado) error
}

type Servicio struct {
	Almacen  Almacen
	Pasarela Pasarela
	Salida   Publicador
}

func resultadoDe(c Cobro) Resultado {
	return Resultado{
		Clave:        c.Clave,
		ReservaID:    c.ReservaID,
		Estado:       c.Estado,
		MontoCobrado: c.MontoCobrado,
		Motivo:       c.Motivo,
	}
}

func (s Servicio) Procesar(
	ctx context.Context,
	p Pedido,
) error {

	if p.Clave == "" || p.ReservaID == 0 ||
		p.Monto <= 0 || p.Monto > 2147483647 ||
		len(p.Tarjeta) < 4 {
		return errors.New("pedido invalido")
	}

	descuento, err := s.Almacen.Descuento(ctx, p.Cupon)
	if err != nil {
		return err
	}

	montoFinal := p.Monto - (p.Monto * descuento / 100)

	c, nuevo, err := s.Almacen.Registrar(ctx, Cobro{
		Clave:        p.Clave,
		ReservaID:    p.ReservaID,
		Monto:        p.Monto,
		Cupon:        p.Cupon,
		MontoCobrado: montoFinal,
		TarjetaFinal: p.Tarjeta[len(p.Tarjeta)-4:],
		Estado:       Procesando,
	})

	if err != nil {
		return err
	}

	if !nuevo && c.Estado != Procesando {
		return s.Salida.Publicar(ctx, resultadoDe(c))
	}

	if !nuevo && c.Reciente {
		return ErrEnCurso
	}

	aprobado, motivo, err := s.Pasarela.Cobrar(
		ctx,
		c.Clave,
		p.Tarjeta,
		c.MontoCobrado,
	)

	if err != nil {
		return err
	}

	if aprobado {
		c.Estado = Aprobado
		c.Motivo = ""
	} else {
		c.Estado = Rechazado
		c.MontoCobrado = 0
		c.Motivo = motivo
	}

	if err := s.Almacen.Finalizar(ctx, c); err != nil {
		return err
	}

	return s.Salida.Publicar(ctx, resultadoDe(c))
}
