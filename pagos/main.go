package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"pagos/db"
	"pagos/internal/almacen"
	"pagos/internal/cobros"
	"pagos/internal/cola"
)

type PublicadorCola struct {
	DB *sql.DB
}

func (p PublicadorCola) Publicar(
	ctx context.Context,
	r cobros.Resultado,
) error {

	return cola.Publicar(
		ctx,
		p.DB,
		cola.TemaCobroResuelto,
		r,
	)
}

func main() {

	slog.SetDefault(
		slog.New(
			slog.NewJSONHandler(os.Stdout, nil),
		),
	)

	databaseURL := os.Getenv("DATABASE_URL")
	colaURL := os.Getenv("COLA_URL")

	if databaseURL == "" || colaURL == "" {
		slog.Error("faltan variables de conexion")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	conexion, err := db.Abrir(ctx, databaseURL)
	if err != nil {
		slog.Error("no se pudo conectar a la base de pagos")
		os.Exit(1)
	}
	defer conexion.Close()

	conexionCola, err := db.Abrir(ctx, colaURL)
	if err != nil {
		slog.Error("no se pudo conectar a la cola")
		os.Exit(1)
	}
	defer conexionCola.Close()

	cancel()

	servicio := cobros.Servicio{
		Almacen: almacen.Postgres{
			DB: conexion,
		},
		Pasarela: cobros.PasarelaDePrueba{},
		Salida: PublicadorCola{
			DB: conexionCola,
		},
	}

	atender := func(ctx context.Context, cuerpo []byte) error {

		var pedido cobros.Pedido

		if err := json.Unmarshal(cuerpo, &pedido); err != nil {
			slog.Warn("mensaje de cobro invalido")
			return nil
		}

		if pedido.Clave == "" || pedido.ReservaID == 0 ||
			pedido.Monto <= 0 || pedido.Monto > 2147483647 ||
			len(pedido.Tarjeta) < 4 {
			slog.Warn("pedido de cobro invalido")
			return nil
		}

		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()

		if err := servicio.Procesar(ctx, pedido); err != nil {
			return err
		}

		slog.Info(
			"cobro procesado",
			"clave", pedido.Clave,
			"reserva_id", pedido.ReservaID,
		)

		return nil
	}

	go cola.Escuchar(
		context.Background(),
		conexionCola,
		cola.TemaCobroPedido,
		2*time.Second,
		atender,
	)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /salud", func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		ctx, cancel := context.WithTimeout(
			r.Context(),
			2*time.Second,
		)
		defer cancel()

		w.Header().Set("Content-Type", "application/json")

		if conexion.PingContext(ctx) != nil ||
			conexionCola.PingContext(ctx) != nil {

			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"estado":"error","servicio":"pagos"}`))
			return
		}

		w.Write([]byte(`{"estado":"ok","servicio":"pagos"}`))
	})

	port := os.Getenv("PORT")

	if port == "" {
		port = "8091"
	}

	slog.Info("microservicio de pagos iniciado", "puerto", port)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		slog.Error("servidor detenido", "error", err)
		os.Exit(1)
	}
}
