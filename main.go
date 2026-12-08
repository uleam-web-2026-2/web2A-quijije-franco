package main

import (
	"context"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/cola"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/herramientas"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/ia"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reportes"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	database "github.com/uleam-web-2026-2/servA-quijije-franco/internal/db"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/httpapi"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/middleware"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/ws"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	var repo reservas.Repositorio = reservas.NuevaMemoria()
	if url := os.Getenv("DATABASE_URL"); url != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		databaseConn, err := database.OpenAndMigrate(ctx, url)
		cancel()
		if err != nil {
			log.Fatalf("no se pudo preparar PostgreSQL: %v", err)
		}
		defer databaseConn.Close()
		repo = reservas.SQLRepositorio{DB: databaseConn}
		log.Println("PostgreSQL conectado; migraciÃƒÆ’Ã†â€™Ãƒâ€ Ã¢â‚¬â„¢ÃƒÆ’Ã¢â‚¬Å¡Ãƒâ€šÃ‚Â³n idempotente aplicada")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("API de reservas deportivas en :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, NewRouterWithRepo(repo)))
}
func NewRouter() *chi.Mux {
	return NewRouterWithRepo(reservas.NuevaMemoria())
}
func NewRouterWithRepo(repo reservas.Repositorio) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Registro, middleware.Recuperacion)
	origenes := os.Getenv("ORIGENES_PERMITIDOS")
	if origenes == "" {
		origenes = "http://localhost:5173,http://localhost:3000"
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: strings.Split(origenes, ","),
		AllowedMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowedHeaders: []string{
			"Accept", "Authorization", "Content-Type",
		},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Get("/salud", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"estado":"ok","servicio":"reservas-deportivas"}`))
	})
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		respuesta.Error(w, 404, "ruta_inexistente", "la ruta no existe")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		respuesta.Error(w, 405, "metodo_no_permitido", "el mÃƒÆ’Ã†â€™Ãƒâ€ Ã¢â‚¬â„¢ÃƒÆ’Ã¢â‚¬Å¡Ãƒâ€šÃ‚Â©todo no estÃƒÆ’Ã†â€™Ãƒâ€ Ã¢â‚¬â„¢ÃƒÆ’Ã¢â‚¬Å¡Ãƒâ€šÃ‚Â¡ permitido")
	})
	a := auth.New(os.Getenv("JWT_SECRET"))
	hub := ws.NuevoHub()
	var pagos reservas.PagoRepositorio
	if p, ok := repo.(reservas.PagoRepositorio); ok {
		pagos = p
	}
	h := httpapi.NewReservasHandler(reservas.Servicio{Repo: repo, Pagos: pagos})
	h.Notificar = func(id uint, estado string) {

		evento := "reserva_estado_actualizado"

		switch estado {
		case "pago_aprobado":
			evento = "pago_aprobado"
			estado = "pagada"

		case "pago_rechazado":
			evento = "pago_rechazado"
			estado = "confirmada"
		}
		hub.Notificar(
			map[string]any{
				"evento":     evento,
				"reserva_id": id,
				"estado":     estado,
			},
			func(usuarioID uint, rol string) bool {
				return rol == "admin" ||
					repo.EsPropietario(id, usuarioID)
			},
		)
	}
	ad, _ := bcrypt.GenerateFromPassword([]byte("admin-2026"), bcrypt.MinCost)
	cl, _ := bcrypt.GenerateFromPassword([]byte("cliente-2026"), bcrypt.MinCost)
	login := httpapi.LoginHandler{Auth: a, Accounts: map[string]httpapi.Account{"admin@reservas.local": {ID: 1, Password: string(ad), Rol: "admin"}, "cliente@reservas.local": {ID: 2, Password: string(cl), Rol: "cliente"}}}
	if sqlRepo, ok := repo.(reservas.SQLRepositorio); ok {
		login.DB = sqlRepo.DB
		login.Accounts = nil
	}
	r.With(middleware.LimitarLogin).Post("/login", login.Login)
	r.With(middleware.LimitarLogin).Post("/registro", login.Registrar)
	if sqlRepo, ok := repo.(reservas.SQLRepositorio); ok {
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()

			for {
				ctx, cancel := context.WithTimeout(
					context.Background(), 10*time.Second,
				)

				err := sqlRepo.VencerPagos(ctx)
				cancel()

				if err != nil {
					slog.Error("error venciendo pagos", "error", err)
				}

				<-ticker.C
			}
		}()
		go cola.Escuchar(
			context.Background(),
			sqlRepo.DB,
			cola.TemaCobroResuelto,
			2*time.Second,
			h.AtenderCobros,
		)
	}

	r.Group(func(p chi.Router) {
		p.Use(a.Middleware)

		if sqlRepo, ok := repo.(reservas.SQLRepositorio); ok {
			directa := httpapi.ReservaDirectaHandler{DB: sqlRepo.DB}
			catalogos := httpapi.CatalogosHandler{DB: sqlRepo.DB}
			catalogos.Rutas(p)
			catalogos.RutasSolicitudes(p)

			p.With(auth.RequireRole("cliente")).Get("/canchas", directa.Canchas)

			p.With(auth.RequireRole("cliente")).Post("/reservas/directa", directa.Crear)
		}
		p.With(auth.RequireRole("cliente")).Post("/ia/recomendar", ia.Manejador(ia.DesdeEntorno()))
		p.With(auth.RequireRole("admin")).Post("/graphql", reportes.Manejador(h.Service))
		p.With(auth.RequireRole("admin", "cliente")).Handle("/mcp", herramientas.Manejador(h.Service, h.Notificar))

		p.Post("/reservas/{id}/pago", h.Pagar)
		p.Get("/reservas/{id}/pago", h.VerPago)
		p.With(auth.RequireRole("admin")).Post("/reservas/{id}/pago/{clave}/confirmar", h.ConfirmarEfectivo)
		p.With(auth.RequireRole("admin")).Post("/reservas/{id}/pago/{clave}/confirmar-deuna", h.ConfirmarDeUna)

		p.Get("/ws", hub.Conectar)

		p.With(auth.RequireRole("admin", "cliente")).
			Get("/reservas", h.Listar)

		p.With(auth.RequireRole("admin", "cliente")).
			Get("/reservas/{id}", h.Obtener)

		p.With(auth.RequireRole("admin", "cliente")).
			Post("/reservas", h.Crear)

		p.With(auth.RequireRole("admin", "cliente")).
			Patch("/reservas/{id}/estado", h.CambiarEstado)
	})
	return r
}
