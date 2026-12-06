package cobros

import (
	"context"
	"testing"
)

type almacenFalso struct {
	datos map[string]Cobro
}

func (a *almacenFalso) Registrar(
	ctx context.Context,
	c Cobro,
) (Cobro, bool, error) {

	if anterior, ok := a.datos[c.Clave]; ok {
		return anterior, false, nil
	}

	a.datos[c.Clave] = c

	return c, true, nil
}

func (a *almacenFalso) Descuento(
	ctx context.Context,
	cupon string,
) (int64, error) {

	if cupon == "BIENVENIDA10" {
		return 10, nil
	}

	return 0, nil
}

func (a *almacenFalso) Finalizar(
	ctx context.Context,
	c Cobro,
) error {

	a.datos[c.Clave] = c
	return nil
}

type pasarelaFalsa struct {
	veces int
}

func (p *pasarelaFalsa) Cobrar(
	ctx context.Context,
	clave string,
	tarjeta string,
	monto int64,
) (bool, string, error) {

	p.veces++

	if tarjeta == TarjetaRechazada {
		return false, "la tarjeta fue rechazada", nil
	}

	return true, "", nil
}

type salidaFalsa struct {
	resultados []Resultado
}

func (s *salidaFalsa) Publicar(
	ctx context.Context,
	r Resultado,
) error {

	s.resultados = append(s.resultados, r)
	return nil
}

func preparar() (Servicio, *almacenFalso, *pasarelaFalsa, *salidaFalsa) {
	a := &almacenFalso{datos: make(map[string]Cobro)}
	p := &pasarelaFalsa{}
	s := &salidaFalsa{}

	return Servicio{
		Almacen:  a,
		Pasarela: p,
		Salida:   s,
	}, a, p, s
}

func TestMismoPagoDosVecesSeCobraUnaVez(t *testing.T) {

	srv, alm, pasarela, salida := preparar()

	pedido := Pedido{
		Clave:     "clave-42",
		ReservaID: 42,
		Monto:     4000,
		Cupon:     "BIENVENIDA10",
		Tarjeta:   TarjetaAprobada,
	}

	for i := 0; i < 2; i++ {
		if err := srv.Procesar(context.Background(), pedido); err != nil {
			t.Fatal(err)
		}
	}

	if pasarela.veces != 1 {
		t.Fatalf("se cobro %d veces; tenia que ser una", pasarela.veces)
	}

	if len(alm.datos) != 1 {
		t.Fatal("debe existir un solo cobro")
	}

	if len(salida.resultados) != 2 {
		t.Fatal("debe republicarse el resultado")
	}

	if salida.resultados[0] != salida.resultados[1] {
		t.Fatal("los resultados deben ser iguales")
	}

	if salida.resultados[0].MontoCobrado != 3600 {
		t.Fatal("el descuento no fue aplicado")
	}
}

func TestTarjetaRechazada(t *testing.T) {

	srv, _, _, salida := preparar()

	err := srv.Procesar(context.Background(), Pedido{
		Clave:     "clave-rechazada",
		ReservaID: 43,
		Monto:     4000,
		Tarjeta:   TarjetaRechazada,
	})

	if err != nil {
		t.Fatal(err)
	}

	r := salida.resultados[0]

	if r.Estado != Rechazado || r.MontoCobrado != 0 {
		t.Fatal("el cobro debe ser rechazado")
	}
}
