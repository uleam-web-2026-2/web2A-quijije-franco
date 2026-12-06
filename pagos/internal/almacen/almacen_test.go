package almacen

import (
	"context"
	"crypto/rand"
	"os"
	"testing"
	"time"

	"pagos/db"
	"pagos/internal/cobros"
)

func TestPostgresClaveUnica(t *testing.T) {

	url := os.Getenv("PRUEBA_PAGOS_URL")

	if url == "" {
		t.Skip("PRUEBA_PAGOS_URL no configurada")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	conexion, err := db.Abrir(ctx, url)

	if err != nil {
		t.Fatal(err)
	}

	defer conexion.Close()

	almacen := Postgres{DB: conexion}

	clave := "prueba-" + rand.Text()

	defer conexion.ExecContext(
		context.Background(),
		"DELETE FROM cobros WHERE clave = $1",
		clave,
	)

	pedido := cobros.Cobro{
		Clave:        clave,
		ReservaID:    999,
		Monto:        4000,
		MontoCobrado: 3600,
		Cupon:        "BIENVENIDA10",
		TarjetaFinal: "4242",
		Estado:       cobros.Procesando,
	}

	_, nuevo, err := almacen.Registrar(ctx, pedido)

	if err != nil {
		t.Fatal(err)
	}

	if !nuevo {
		t.Fatal("el primer cobro debe ser nuevo")
	}

	_, nuevo, err = almacen.Registrar(ctx, pedido)

	if err != nil {
		t.Fatal(err)
	}

	if nuevo {
		t.Fatal("el segundo cobro no debe ser nuevo")
	}

	var cantidad int

	err = conexion.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM cobros WHERE clave = $1",
		clave,
	).Scan(&cantidad)

	if err != nil {
		t.Fatal(err)
	}

	if cantidad != 1 {
		t.Fatalf("se esperaba una fila, hay %d", cantidad)
	}
}
