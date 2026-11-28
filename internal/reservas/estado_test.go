package reservas

import (
	"errors"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

type avisadorRegistro struct {
	repo                Repositorio
	destinos            []uint
	avisos              []Aviso
	publicados          []Aviso
	excluidos           []uint
	estadoGuardado      bool
	publicacionGuardada bool
}

type repoConErrorGuardar struct {
	Repositorio
	err error
}

func (r repoConErrorGuardar) Guardar(modelos.Reserva) (modelos.Reserva, error) {
	return modelos.Reserva{}, r.err
}

func (a *avisadorRegistro) Enviar(usuarioID uint, aviso Aviso) {
	a.destinos = append(a.destinos, usuarioID)
	a.avisos = append(a.avisos, aviso)
	reserva, ok := a.repo.Obtener(aviso.ID)
	a.estadoGuardado = ok && reserva.Estado == aviso.Estado
}

func (a *avisadorRegistro) Publicar(aviso Aviso, excluirUsuarioID uint) {
	a.publicados = append(a.publicados, aviso)
	a.excluidos = append(a.excluidos, excluirUsuarioID)
	reserva, ok := a.repo.Obtener(aviso.ID)
	propietario, tienePropietario, _ := a.repo.PropietarioID(aviso.ID)
	a.publicacionGuardada = ok && reserva.Estado == aviso.Estado && tienePropietario && propietario == excluirUsuarioID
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
	reserva, err := repo.Guardar(modelos.Reserva{
		OfertaID: 30,
		Estado:   modelos.ReservaPendiente,
		Inicio:   time.Now().Add(time.Hour),
		Fin:      time.Now().Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	repo.RegistrarPropietario(reserva.ID, 7)
	repo.GuardarPago(modelos.Pago{OfertaID: reserva.OfertaID, Estado: "verificado"})

	_, err = servicio.CambiarEstado(reserva.ID, modelos.ReservaConfirmada, time.Now(), Actor{UsuarioID: 1, Rol: modelos.RolAdmin})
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

func TestCrearPublicaEventoDespuesDeGuardarYExcluyeAlCreador(t *testing.T) {
	repo := NuevaMemoria()
	aviso := &avisadorRegistro{repo: repo}
	servicio := Servicio{Repo: repo, Pagos: repo, Avisos: aviso}
	creadorID := uint(7)
	reserva, err := servicio.Crear(modelos.Reserva{
		OfertaID: 30,
		Estado:   modelos.ReservaPendiente,
		Inicio:   time.Now().Add(time.Hour),
		Fin:      time.Now().Add(2 * time.Hour),
	}, modelos.Pago{OfertaID: 30, Estado: "pendiente"}, creadorID)
	if err != nil {
		t.Fatalf("no se pudo crear la reserva: %v", err)
	}
	if len(aviso.publicados) != 1 || aviso.publicados[0] != (Aviso{Tipo: "reserva_nueva", ID: reserva.ID, Estado: modelos.ReservaPendiente}) {
		t.Fatalf("evento de creación inesperado: %+v", aviso.publicados)
	}
	if len(aviso.excluidos) != 1 || aviso.excluidos[0] != creadorID {
		t.Fatalf("se esperaba excluir al creador %d, exclusiones=%v", creadorID, aviso.excluidos)
	}
	if !aviso.publicacionGuardada {
		t.Fatal("el evento se publicó antes de guardar la reserva y registrar al propietario")
	}
}

func TestTransicionFallidaNoEnviaAviso(t *testing.T) {
	repo := NuevaMemoria()
	aviso := &avisadorRegistro{repo: repo}
	servicio := Servicio{Repo: repo, Avisos: aviso}
	reserva, err := repo.Guardar(modelos.Reserva{Estado: modelos.ReservaPendiente})
	if err != nil {
		t.Fatal(err)
	}
	repo.RegistrarPropietario(reserva.ID, 7)

	if _, err := servicio.CambiarEstado(reserva.ID, modelos.ReservaCompletada, time.Now(), Actor{Rol: "system"}); err != ErrTransicion {
		t.Fatalf("se esperaba transición prohibida, obtuvo %v", err)
	}
	if len(aviso.avisos) != 0 {
		t.Fatalf("no se debe avisar cuando falla la transición: %+v", aviso.avisos)
	}
}

func TestErrorAlGuardarNoPublicaReservaNueva(t *testing.T) {
	memoria := NuevaMemoria()
	errorGuardado := errors.New("fallo de persistencia")
	aviso := &avisadorRegistro{repo: memoria}
	servicio := Servicio{
		Repo:   repoConErrorGuardar{Repositorio: memoria, err: errorGuardado},
		Pagos:  memoria,
		Avisos: aviso,
	}

	_, err := servicio.Crear(modelos.Reserva{Estado: modelos.ReservaPendiente}, modelos.Pago{}, 7)
	if !errors.Is(err, errorGuardado) {
		t.Fatalf("se esperaba el error de persistencia, obtuvo %v", err)
	}
	if len(aviso.publicados) != 0 {
		t.Fatalf("no se debe publicar si falla el guardado: %+v", aviso.publicados)
	}
}

func TestErrorAlGuardarNoEnviaAviso(t *testing.T) {
	memoria := NuevaMemoria()
	reserva, err := memoria.Guardar(modelos.Reserva{
		Estado: modelos.ReservaPendiente,
		Inicio: time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	memoria.RegistrarPropietario(reserva.ID, 7)
	errorGuardado := errors.New("fallo de persistencia")
	aviso := &avisadorRegistro{repo: memoria}
	servicio := Servicio{
		Repo:   repoConErrorGuardar{Repositorio: memoria, err: errorGuardado},
		Avisos: aviso,
	}

	if _, err := servicio.CambiarEstado(reserva.ID, modelos.ReservaCancelada, time.Now(), Actor{UsuarioID: 7, Rol: modelos.RolCliente}); !errors.Is(err, errorGuardado) {
		t.Fatalf("se esperaba el error de persistencia, obtuvo %v", err)
	}
	if len(aviso.avisos) != 0 {
		t.Fatalf("no se debe avisar cuando falla el guardado: %+v", aviso.avisos)
	}
	guardada, ok := memoria.Obtener(reserva.ID)
	if !ok || guardada.Estado != modelos.ReservaPendiente {
		t.Fatalf("el repositorio original no debe cambiar tras el error: %+v", guardada)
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
			r, err := m.Guardar(modelos.Reserva{OfertaID: 10, Estado: modelos.ReservaPendiente, Inicio: time.Now().Add(time.Hour), Fin: time.Now().Add(2 * time.Hour)})
			if err != nil {
				t.Fatal(err)
			}
			if tc.existe {
				m.GuardarPago(modelos.Pago{OfertaID: r.OfertaID, Estado: tc.estado})
			}
			_, err = s.CambiarEstado(r.ID, modelos.ReservaConfirmada, time.Now(), Actor{UsuarioID: 1, Rol: modelos.RolAdmin})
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
	r, err := m.Guardar(modelos.Reserva{OfertaID: 20, Estado: modelos.ReservaPendiente, Inicio: time.Now().Add(time.Hour), Fin: time.Now().Add(2 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	m.RegistrarPropietario(r.ID, 7)
	if _, err := s.CambiarEstado(r.ID, modelos.ReservaCancelada, time.Now(), Actor{UsuarioID: 7, Rol: modelos.RolCliente}); err != nil {
		t.Fatalf("el cliente propietario debe cancelar: %v", err)
	}
	r, err = m.Guardar(modelos.Reserva{OfertaID: 21, Estado: modelos.ReservaConfirmada, Inicio: time.Now().Add(-time.Minute), Fin: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	m.RegistrarPropietario(r.ID, 7)
	if _, err := s.CambiarEstado(r.ID, modelos.ReservaCancelada, time.Now(), Actor{UsuarioID: 7, Rol: modelos.RolCliente}); err != ErrTransicion {
		t.Fatalf("no debe cancelar después del inicio: %v", err)
	}
}
