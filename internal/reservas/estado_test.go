package reservas

import (
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
	"testing"
	"time"
)

type avisadorRegistro struct {
	repo           Repositorio
	destinos       []uint
	avisos         []Aviso
	estadoGuardado bool
}

func (a *avisadorRegistro) Enviar(usuarioID uint, aviso Aviso) {
	a.destinos = append(a.destinos, usuarioID)
	a.avisos = append(a.avisos, aviso)
	reserva, ok := a.repo.Obtener(aviso.ID)
	a.estadoGuardado = ok && reserva.Estado == aviso.Estado
}

func TestTransicionProhibidaCompletadaACancelada(t *testing.T) {
	r := modelos.Reserva{Estado: modelos.ReservaCompletada, Inicio: time.Now().Add(-time.Hour)}
	if Transicionar(r, modelos.ReservaCancelada, time.Now()) != ErrTransicion {
		t.Fatal("una reserva completada no puede cancelarse")
	}
}

func TestCambiarEstadoAvisaAlPropietarioDespuesDeGuardar(t *testing.T) {
	repo := NuevaMemoria()
	aviso := &avisadorRegistro{repo: repo}
	servicio := Servicio{Repo: repo, Pagos: repo, Avisos: aviso}
	reserva := repo.Guardar(modelos.Reserva{
		OfertaID: 30,
		Estado:   modelos.ReservaPendiente,
		Inicio:   time.Now().Add(time.Hour),
		Fin:      time.Now().Add(2 * time.Hour),
	})
	repo.RegistrarPropietario(reserva.ID, 7)
	repo.GuardarPago(modelos.Pago{OfertaID: reserva.OfertaID, Estado: "verificado"})

	_, err := servicio.CambiarEstado(reserva.ID, modelos.ReservaConfirmada, time.Now(), Actor{UsuarioID: 1, Rol: modelos.RolAdmin})
	if err != nil {
		t.Fatalf("no se pudo cambiar el estado: %v", err)
	}
	if len(aviso.avisos) != 1 || aviso.destinos[0] != 7 {
		t.Fatalf("se esperaba un aviso dirigido al propietario 7; destinos=%v avisos=%v", aviso.destinos, aviso.avisos)
	}
	if aviso.avisos[0] != (Aviso{Tipo: "estado_cambiado", ID: reserva.ID, Estado: modelos.ReservaConfirmada}) {
		t.Fatalf("contenido del aviso inesperado: %+v", aviso.avisos[0])
	}
	if !aviso.estadoGuardado {
		t.Fatal("el aviso se envió antes de guardar el nuevo estado")
	}
}

func TestTransicionFallidaNoEnviaAviso(t *testing.T) {
	repo := NuevaMemoria()
	aviso := &avisadorRegistro{repo: repo}
	servicio := Servicio{Repo: repo, Avisos: aviso}
	reserva := repo.Guardar(modelos.Reserva{Estado: modelos.ReservaPendiente})
	repo.RegistrarPropietario(reserva.ID, 7)

	if _, err := servicio.CambiarEstado(reserva.ID, modelos.ReservaCompletada, time.Now(), Actor{Rol: "system"}); err != ErrTransicion {
		t.Fatalf("se esperaba transición prohibida, obtuvo %v", err)
	}
	if len(aviso.avisos) != 0 {
		t.Fatalf("no se debe avisar cuando falla la transición: %+v", aviso.avisos)
	}
}
func TestTransicionConfirmadaACompletada(t *testing.T) {
	r := modelos.Reserva{Estado: modelos.ReservaConfirmada, Fin: time.Now().Add(-time.Minute)}
	if Transicionar(r, modelos.ReservaCompletada, time.Now()) != nil {
		t.Fatal("el evento terminado debe completarse")
	}
}

func TestConfirmacionRequierePagoVerificado(t *testing.T) {
	casos := []struct {
		nombre, estado string
		existe         bool
		debeFallar     bool
	}{
		{"inexistente", "", false, true}, {"pendiente", "pendiente", true, true}, {"rechazado", "rechazado", true, true}, {"verificado", "verificado", true, false},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			m := NuevaMemoria()
			s := Servicio{Repo: m, Pagos: m}
			r := m.Guardar(modelos.Reserva{OfertaID: 10, Estado: modelos.ReservaPendiente, Inicio: time.Now().Add(time.Hour), Fin: time.Now().Add(2 * time.Hour)})
			if tc.existe {
				m.GuardarPago(modelos.Pago{OfertaID: r.OfertaID, Estado: tc.estado})
			}
			_, err := s.CambiarEstado(r.ID, modelos.ReservaConfirmada, time.Now(), Actor{UsuarioID: 1, Rol: modelos.RolAdmin})
			if tc.debeFallar && err != ErrPagoNoVerificado {
				t.Fatalf("esperaba pago no verificado, obtuvo %v", err)
			}
			if !tc.debeFallar && err != nil {
				t.Fatalf("el pago verificado debe permitir confirmar: %v", err)
			}
		})
	}
}

func TestCancelacionClientePropietarioYRestriccionTemporal(t *testing.T) {
	m := NuevaMemoria()
	s := Servicio{Repo: m, Pagos: m}
	r := m.Guardar(modelos.Reserva{OfertaID: 20, Estado: modelos.ReservaPendiente, Inicio: time.Now().Add(time.Hour), Fin: time.Now().Add(2 * time.Hour)})
	m.RegistrarPropietario(r.ID, 7)
	if _, err := s.CambiarEstado(r.ID, modelos.ReservaCancelada, time.Now(), Actor{UsuarioID: 7, Rol: modelos.RolCliente}); err != nil {
		t.Fatalf("el cliente propietario debe cancelar: %v", err)
	}
	r = m.Guardar(modelos.Reserva{OfertaID: 21, Estado: modelos.ReservaConfirmada, Inicio: time.Now().Add(-time.Minute), Fin: time.Now().Add(time.Hour)})
	m.RegistrarPropietario(r.ID, 7)
	if _, err := s.CambiarEstado(r.ID, modelos.ReservaCancelada, time.Now(), Actor{UsuarioID: 7, Rol: modelos.RolCliente}); err != ErrTransicion {
		t.Fatalf("no debe cancelar después del inicio: %v", err)
	}
}
