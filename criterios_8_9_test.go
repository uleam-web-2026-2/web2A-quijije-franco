package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/httpapi"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	database "github.com/uleam-web-2026-2/servA-quijije-franco/internal/db"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
)

func prepararPagoPrueba(t *testing.T) (
	context.Context,
	*sql.DB,
	reservas.Servicio,
	reservas.Actor,
	reservas.Actor,
	uint,
) {
	t.Helper()

	url := os.Getenv("PRUEBA_API_URL")
	if url == "" {
		t.Skip("PRUEBA_API_URL no configurada")
	}

	t.Setenv("DB_MIGRAR", "true")

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	t.Cleanup(cancel)

	db, err := database.OpenAndMigrate(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	var nombreDB string
	if err := db.QueryRowContext(ctx,
		"SELECT current_database()",
	).Scan(&nombreDB); err != nil {
		t.Fatal(err)
	}

	if nombreDB != "reservas_pruebas" {
		t.Fatal("Base de datos de pruebas incorrecta")
	}

	sufijo := rand.Text()

	insertar := func(q string, args ...any) uint {
		t.Helper()
		var id uint
		if err := db.QueryRowContext(ctx, q, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	clienteID := insertar(`
        INSERT INTO usuarios(nombre,correo,password,rol)
        VALUES ('Cliente prueba',$1,'sin-login','cliente')
        RETURNING usuario_id
    `, "cliente-"+sufijo+"@example.test")

	adminID := insertar(`
        INSERT INTO usuarios(nombre,correo,password,rol)
        VALUES ('Admin prueba',$1,'sin-login','admin')
        RETURNING usuario_id
    `, "admin-"+sufijo+"@example.test")

	proveedorID := insertar(`
        INSERT INTO usuarios(nombre,correo,password,rol)
        VALUES ('Proveedor prueba',$1,'sin-login','proveedor')
        RETURNING usuario_id
    `, "proveedor-"+sufijo+"@example.test")

	cliente := insertar(`
        INSERT INTO clientes(usuario_id)
        VALUES ($1) RETURNING cliente_id
    `, clienteID)

	proveedor := insertar(`
        INSERT INTO proveedores(
            usuario_id,ruc,telefono,banco,
            numero_cuenta,titular_cuenta
        )
        VALUES ($1,$2,'000','Prueba','000','Prueba')
        RETURNING proveedor_id
    `, proveedorID, sufijo)

	complejo := insertar(`
        INSERT INTO complejos(
            proveedor_id,nombre,direccion,ciudad
        )
        VALUES ($1,'Prueba','Prueba','Manta')
        RETURNING complejo_id
    `, proveedor)

	cancha := insertar(`
        INSERT INTO canchas(
            complejo_id,tipo,capacidad,precio_referencia
        )
        VALUES ($1,'Futbol',20,40)
        RETURNING cancha_id
    `, complejo)

	solicitud := insertar(`
        INSERT INTO solicitudes(
            cliente_id,fecha_evento,duracion_minutos,
            cantidad_personas,presupuesto_maximo,estado
        )
        VALUES (
            $1,NOW()+INTERVAL '2 days',
            60,10,40,'adjudicada'
        )
        RETURNING solicitud_id
    `, cliente)

	oferta := insertar(`
        INSERT INTO ofertas(
            solicitud_id,complejo_id,cancha_id,
            monto_total,vence_en,estado
        )
        VALUES (
            $1,$2,$3,40,
            NOW()+INTERVAL '1 day','aceptada'
        )
        RETURNING oferta_id
    `, solicitud, complejo, cancha)

	id := insertar(`
        INSERT INTO reservas(
            oferta_id,inicio,fin,monto_acordado,
            comision_app,monto_proveedor,estado
        )
        VALUES (
            $1,NOW()+INTERVAL '2 days',
            NOW()+INTERVAL '49 hours',
            40,4,36,'confirmada'
        )
        RETURNING reserva_id
    `, oferta)

	repo := reservas.SQLRepositorio{DB: db}

	return ctx, db,
		reservas.Servicio{Repo: repo, Pagos: repo},
		reservas.Actor{UsuarioID: clienteID, Rol: "cliente"},
		reservas.Actor{UsuarioID: adminID, Rol: "admin"},
		id
}

func TestCriterio8(t *testing.T) {
	ctx, db, s, cliente, admin, id := prepararPagoPrueba(t)

	p, err := s.PagarEfectivo(ctx, id, cliente)
	if err != nil {
		t.Fatal(err)
	}

	if p.Metodo != "efectivo" || p.Estado != "pendiente" {
		t.Fatalf("Pago incorrecto: %+v", p)
	}

	if p.VenceEn == nil ||
		p.VenceEn.Sub(p.CreadoEn) != 2*time.Hour {
		t.Fatal("El vencimiento debe ser de dos horas")
	}

	if _, err := s.PagarEfectivo(ctx, id, cliente); !errors.Is(err, reservas.ErrPagoEnCurso) {
		t.Fatalf("Duplicado efectivo: %v", err)
	}

	if _, err := s.Pagar(ctx, id, cliente, "4242424242424242", ""); !errors.Is(err, reservas.ErrPagoEnCurso) {
		t.Fatalf("Duplicado tarjeta: %v", err)
	}

	if _, err := s.ConfirmarEfectivo(
		ctx, id, p.Clave, cliente, nil,
	); !errors.Is(err, reservas.ErrNoEsSuya) {
		t.Fatalf("Cliente no debe confirmar: %v", err)
	}

	_, err = db.ExecContext(ctx, `
        UPDATE solicitudes_pago
        SET vence_en = NOW()-INTERVAL '1 minute'
        WHERE clave=$1
    `, p.Clave)

	if err != nil {
		t.Fatal(err)
	}

	vencido, err := s.VerPago(ctx, id, cliente)
	if err != nil || vencido.Estado != "vencido" {
		t.Fatalf("Vencimiento incorrecto: %+v %v", vencido, err)
	}

	if _, err := s.ConfirmarEfectivo(
		ctx, id, p.Clave, admin, nil,
	); !errors.Is(err, reservas.ErrPagoNoConfirmable) {
		t.Fatalf("Confirmacion vencida: %v", err)
	}

	nuevo, err := s.PagarEfectivo(ctx, id, cliente)
	if err != nil || nuevo.Clave == p.Clave {
		t.Fatalf("Reintento incorrecto: %+v %v", nuevo, err)
	}

	notificado := false

	aprobado, err := s.ConfirmarEfectivo(
		ctx, id, nuevo.Clave, admin,
		func(rid uint, evento string) {
			notificado = rid == id && evento == "pago_aprobado"
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if aprobado.Estado != "aprobado" ||
		aprobado.MontoCobrado != aprobado.Monto ||
		!notificado {
		t.Fatal("Confirmacion incorrecta")
	}

	var estado string
	if err := db.QueryRowContext(ctx,
		"SELECT estado FROM reservas WHERE reserva_id=$1", id,
	).Scan(&estado); err != nil || estado != "pagada" {
		t.Fatalf("Reserva no pagada: %s %v", estado, err)
	}
}

func TestCriterio9(t *testing.T) {
	for _, metodo := range []string{"efectivo", "tarjeta"} {
		t.Run(metodo, func(t *testing.T) {
			ctx, db, s, cliente, admin, id := prepararPagoPrueba(t)

			var p reservas.SolicitudPago
			var err error

			if metodo == "efectivo" {
				p, err = s.PagarEfectivo(ctx, id, cliente)
			} else {
				p, err = s.Pagar(
					ctx, id, cliente, "4242424242424242", "",
				)
			}

			if err != nil {
				t.Fatal(err)
			}

			repo := reservas.SQLRepositorio{DB: db}
			x, ok := repo.Obtener(id)
			if !ok {
				t.Fatal("Reserva no encontrada")
			}

			_, err = repo.CambiarEstadoSeguro(
				x, "cancelada", time.Now(),
			)
			if err != nil {
				t.Fatal(err)
			}

			pago, err := s.VerPago(ctx, id, cliente)
			if err != nil || pago.Estado != "anulado" {
				t.Fatalf("Pago no anulado: %+v %v", pago, err)
			}

			if metodo == "efectivo" {
				_, err = s.ConfirmarEfectivo(
					ctx, id, p.Clave, admin, nil,
				)
				if !errors.Is(err, reservas.ErrPagoNoConfirmable) {
					t.Fatalf("Confirmacion tardia: %v", err)
				}
			} else {
				cambio, err := repo.ResolverSolicitud(
					ctx, reservas.CobroResuelto{
						Clave:        p.Clave,
						ReservaID:    id,
						Estado:       "aprobado",
						MontoCobrado: p.Monto,
					},
				)
				if err != nil || cambio {
					t.Fatalf("Resultado tardio: %v %v", cambio, err)
				}
			}

			var estado string
			if err := db.QueryRowContext(ctx,
				"SELECT estado FROM reservas WHERE reserva_id=$1", id,
			).Scan(&estado); err != nil || estado != "cancelada" {
				t.Fatalf("Reserva reactivada: %s %v", estado, err)
			}
		})
	}
}

func TestCriterio9HTTP(t *testing.T) {
	ctx, db, s, cliente, admin, id := prepararPagoPrueba(t)

	p, err := s.PagarEfectivo(ctx, id, cliente)
	if err != nil {
		t.Fatal(err)
	}

	a := auth.New(rand.Text() + rand.Text())
	h := httpapi.NewReservasHandler(s)

	router := chi.NewRouter()
	router.Use(a.Middleware)
	router.With(auth.RequireRole("admin")).Post(
		"/reservas/{id}/pago/{clave}/confirmar",
		h.ConfirmarEfectivo,
	)

	confirmar := func(actor reservas.Actor, esperado int) {
		t.Helper()

		token, err := a.Token(actor.UsuarioID, actor.Rol)
		if err != nil {
			t.Fatal(err)
		}

		ruta := fmt.Sprintf(
			"/reservas/%d/pago/%s/confirmar",
			id, p.Clave,
		)

		req := httptest.NewRequest(http.MethodPost, ruta, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != esperado {
			t.Fatalf(
				"Esperado HTTP %d, recibido %d: %s",
				esperado, w.Code, w.Body.String(),
			)
		}

		t.Logf("Rol %s: HTTP %d correcto", actor.Rol, w.Code)
	}

	confirmar(cliente, http.StatusForbidden)

	repo := reservas.SQLRepositorio{DB: db}
	x, ok := repo.Obtener(id)
	if !ok {
		t.Fatal("Reserva no encontrada")
	}

	if _, err := repo.CambiarEstadoSeguro(
		x, "cancelada", time.Now(),
	); err != nil {
		t.Fatal(err)
	}

	confirmar(admin, http.StatusConflict)

	var estado string
	err = db.QueryRowContext(ctx,
		"SELECT estado FROM reservas WHERE reserva_id=$1", id,
	).Scan(&estado)

	if err != nil || estado != "cancelada" {
		t.Fatalf("Estado incorrecto: %s %v", estado, err)
	}
}

func TestCriterio8ReintentoTarjeta(t *testing.T) {
	ctx, db, s, cliente, _, id := prepararPagoPrueba(t)

	p, err := s.PagarEfectivo(ctx, id, cliente)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, `
        UPDATE solicitudes_pago
        SET vence_en = NOW()-INTERVAL '1 minute'
        WHERE clave=$1
    `, p.Clave)

	if err != nil {
		t.Fatal(err)
	}

	nuevo, err := s.Pagar(
		ctx, id, cliente, "4242424242424242", "",
	)

	if err != nil {
		t.Fatal(err)
	}

	if nuevo.Clave == p.Clave ||
		nuevo.Metodo != "tarjeta" ||
		nuevo.Estado != "pendiente" {
		t.Fatalf("Reintento incorrecto: %+v", nuevo)
	}

	t.Log("Reintento con tarjeta correcto")
}
