package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/httpapi"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
)

func TestCriterio2(t *testing.T) {
	ctx, _, s, cliente, admin, id := prepararPagoPrueba(t)

	pago, err := s.PagarDeUna(ctx, id, cliente)
	if err != nil {
		t.Fatal(err)
	}

	if pago.Referencia == "" || pago.Estado != reservas.PagoPendiente {
		t.Fatalf("Pago DeUna incorrecto: %+v", pago)
	}

	a := auth.New(rand.Text() + rand.Text())
	h := httpapi.NewReservasHandler(s)

	notificado := false

	h.Notificar = func(rid uint, evento string) {
		if rid == id && evento == "pago_aprobado" {
			notificado = true
		}
	}

	router := chi.NewRouter()
	router.Use(a.Middleware)

	router.With(auth.RequireRole("admin")).Post(
		"/reservas/{id}/pago/{clave}/confirmar-deuna",
		h.ConfirmarDeUna,
	)

	llamar := func(actor reservas.Actor, cuerpo string, esperado int) {
		t.Helper()

		token, err := a.Token(actor.UsuarioID, actor.Rol)
		if err != nil {
			t.Fatal(err)
		}

		ruta := fmt.Sprintf(
			"/reservas/%d/pago/%s/confirmar-deuna",
			id, pago.Clave,
		)

		req := httptest.NewRequest(
			http.MethodPost, ruta, strings.NewReader(cuerpo),
		)

		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != esperado {
			t.Fatalf("HTTP esperado %d, obtenido %d: %s",
				esperado, w.Code, w.Body.String())
		}

		t.Logf("Rol %s: HTTP %d correcto", actor.Rol, w.Code)
	}

	llamar(cliente, `{"comprobante":"DEUNA-001"}`, 403)
	llamar(admin, `{"comprobante":""}`, 422)
	llamar(admin, `{"comprobante":"DEUNA-001"}`, 200)
	llamar(admin, `{"comprobante":"DEUNA-002"}`, 409)

	resultado, err := s.VerPago(ctx, id, cliente)

	if err != nil {
		t.Fatal(err)
	}

	if resultado.Estado != reservas.PagoAprobado ||
		resultado.Comprobante != "DEUNA-001" ||
		resultado.MontoCobrado != resultado.Monto {
		t.Fatalf("Confirmacion incorrecta: %+v", resultado)
	}

	r, ok := s.Repo.Obtener(id)

	if !ok || r.Estado != "pagada" {
		t.Fatal("La reserva no cambio a pagada")
	}

	if !notificado {
		t.Fatal("No se genero la notificacion de pago")
	}

	t.Log("DeUna aprobado, comprobante guardado y evento generado")
}

func TestCriterio4(t *testing.T) {
	metodos := []string{"tarjeta", "efectivo", "deuna"}

	for _, inicial := range metodos {
		t.Run(inicial, func(t *testing.T) {
			ctx, db, s, cliente, _, id := prepararPagoPrueba(t)

			crear := func(metodo string) (reservas.SolicitudPago, error) {
				switch metodo {
				case "tarjeta":
					return s.Pagar(ctx, id, cliente, "4242424242424242", "")
				case "efectivo":
					return s.PagarEfectivo(ctx, id, cliente)
				default:
					return s.PagarDeUna(ctx, id, cliente)
				}
			}

			if _, err := crear(inicial); err != nil {
				t.Fatal(err)
			}

			for _, intento := range metodos {
				_, err := crear(intento)

				if !errors.Is(err, reservas.ErrPagoEnCurso) {
					t.Fatalf("Inicial %s, intento %s: %v",
						inicial, intento, err)
				}

				t.Logf("%s bloquea duplicado %s", inicial, intento)
			}

			var cantidad int

			err := db.QueryRowContext(ctx, `
                SELECT COUNT(*) FROM solicitudes_pago
                WHERE reserva_id = $1
                  AND estado IN ('pendiente','aprobado')
            `, id).Scan(&cantidad)

			if err != nil || cantidad != 1 {
				t.Fatalf("Cantidad de pagos activos: %d, error: %v",
					cantidad, err)
			}
		})
	}
}

func TestCriterio5(t *testing.T) {
	for _, reintento := range []string{"tarjeta", "deuna"} {
		t.Run(reintento, func(t *testing.T) {
			ctx, db, s, cliente, admin, id := prepararPagoPrueba(t)

			pago, err := s.PagarDeUna(ctx, id, cliente)
			if err != nil {
				t.Fatal(err)
			}

			if pago.VenceEn == nil ||
				pago.VenceEn.Sub(pago.CreadoEn) != 24*time.Hour {
				t.Fatal("El vencimiento no corresponde a 24 horas")
			}

			_, err = db.ExecContext(ctx, `
                UPDATE solicitudes_pago
                SET vence_en = NOW() - INTERVAL '1 minute'
                WHERE clave = $1
            `, pago.Clave)

			if err != nil {
				t.Fatal(err)
			}

			vencido, err := s.VerPago(ctx, id, cliente)

			if err != nil || vencido.Estado != reservas.PagoVencido {
				t.Fatalf("Vencimiento incorrecto: %+v, %v", vencido, err)
			}

			_, err = s.ConfirmarDeUna(
				ctx, id, pago.Clave, "TARDIO", admin, nil,
			)

			if !errors.Is(err, reservas.ErrPagoNoConfirmable) {
				t.Fatalf("Confirmacion tardia no bloqueada: %v", err)
			}

			var nuevo reservas.SolicitudPago

			if reintento == "tarjeta" {
				nuevo, err = s.Pagar(
					ctx, id, cliente, "4242424242424242", "",
				)
			} else {
				nuevo, err = s.PagarDeUna(ctx, id, cliente)
			}

			if err != nil {
				t.Fatal(err)
			}

			if nuevo.Clave == pago.Clave ||
				nuevo.Estado != reservas.PagoPendiente {
				t.Fatal("Reintento incorrecto")
			}

			r, ok := s.Repo.Obtener(id)

			if !ok || r.Estado != "confirmada" {
				t.Fatal("El vencimiento altero la reserva")
			}

			t.Logf("Vencimiento de 24 horas y reintento %s correctos", reintento)
		})
	}
}

func TestCriterio4Concurrente(t *testing.T) {
	ctx, db, s, cliente, _, id := prepararPagoPrueba(t)

	resultados := make(chan error, 3)
	inicio := make(chan struct{})

	go func() {
		<-inicio
		_, err := s.PagarDeUna(ctx, id, cliente)
		resultados <- err
	}()

	go func() {
		<-inicio
		_, err := s.PagarEfectivo(ctx, id, cliente)
		resultados <- err
	}()

	go func() {
		<-inicio
		_, err := s.Pagar(ctx, id, cliente, "4242424242424242", "")
		resultados <- err
	}()

	close(inicio)

	exitos := 0
	bloqueados := 0

	for i := 0; i < 3; i++ {
		err := <-resultados

		if err == nil {
			exitos++
		} else if errors.Is(err, reservas.ErrPagoEnCurso) {
			bloqueados++
		} else {
			t.Fatal(err)
		}
	}

	if exitos != 1 || bloqueados != 2 {
		t.Fatalf("Exitos: %d, bloqueados: %d", exitos, bloqueados)
	}

	var cantidad int

	err := db.QueryRowContext(ctx, `
        SELECT COUNT(*) FROM solicitudes_pago
        WHERE reserva_id = $1
          AND estado IN ('pendiente','aprobado')
    `, id).Scan(&cantidad)

	if err != nil || cantidad != 1 {
		t.Fatalf("Pagos activos: %d, error: %v", cantidad, err)
	}

	t.Log("Tres solicitudes simultaneas: un pago creado y dos bloqueados")
}

func TestCriterio9DeUna(t *testing.T) {
	ctx, db, s, cliente, admin, id := prepararPagoPrueba(t)

	pago, err := s.PagarDeUna(ctx, id, cliente)
	if err != nil {
		t.Fatal(err)
	}

	repo := reservas.SQLRepositorio{DB: db}

	r, ok := repo.Obtener(id)
	if !ok {
		t.Fatal("Reserva no encontrada")
	}

	if _, err := repo.CambiarEstadoSeguro(r, "cancelada", time.Now()); err != nil {
		t.Fatal(err)
	}

	resultado, err := s.VerPago(ctx, id, cliente)

	if err != nil || resultado.Estado != reservas.PagoAnulado {
		t.Fatalf("Pago no anulado: %+v, %v", resultado, err)
	}

	_, err = s.ConfirmarDeUna(
		ctx, id, pago.Clave, "COMPROBANTE-TARDIO", admin, nil,
	)

	if !errors.Is(err, reservas.ErrPagoNoConfirmable) {
		t.Fatalf("Confirmacion tardia permitida: %v", err)
	}

	r, ok = repo.Obtener(id)

	if !ok || r.Estado != "cancelada" {
		t.Fatal("La reserva dejo de estar cancelada")
	}

	t.Log("DeUna anulado y confirmacion tardia bloqueada")
}

func TestCriterio4ReservaPagada(t *testing.T) {
	for _, metodo := range []string{"tarjeta", "efectivo", "deuna"} {
		t.Run(metodo, func(t *testing.T) {
			ctx, db, s, cliente, admin, id := prepararPagoPrueba(t)

			pago, err := s.PagarDeUna(ctx, id, cliente)
			if err != nil {
				t.Fatal(err)
			}

			_, err = s.ConfirmarDeUna(ctx, id, pago.Clave, "DEUNA-PRUEBA", admin, nil)
			if err != nil {
				t.Fatal(err)
			}

			switch metodo {
			case "tarjeta":
				_, err = s.Pagar(ctx, id, cliente, "4242424242424242", "")
			case "efectivo":
				_, err = s.PagarEfectivo(ctx, id, cliente)
			case "deuna":
				_, err = s.PagarDeUna(ctx, id, cliente)
			}

			if !errors.Is(err, reservas.ErrPagoEnCurso) &&
				!errors.Is(err, reservas.ErrNoPagable) {
				t.Fatalf("Pago duplicado no bloqueado: %v", err)
			}

			var cantidad int
			err = db.QueryRowContext(ctx,
				"SELECT COUNT(*) FROM solicitudes_pago WHERE reserva_id=$1",
				id).Scan(&cantidad)

			if err != nil || cantidad != 1 {
				t.Fatalf("Pagos registrados: %d, error: %v", cantidad, err)
			}

			r, ok := s.Repo.Obtener(id)
			if !ok || r.Estado != "pagada" {
				t.Fatal("La reserva debe permanecer pagada")
			}

			t.Logf("Reserva pagada: nuevo pago %s bloqueado", metodo)
		})
	}
}
