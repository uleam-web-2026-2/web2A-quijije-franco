package herramientas

import (
	"context"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
)

func TestHerramientasMCP(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	repo := reservas.NuevaMemoria()

	propia, err := repo.Guardar(modelos.Reserva{
		OfertaID:      1,
		Estado:        modelos.ReservaPendiente,
		Inicio:        time.Now().Add(time.Hour),
		Fin:           time.Now().Add(2 * time.Hour),
		MontoAcordado: 40,
	})
	if err != nil {
		t.Fatal(err)
	}

	ajena, err := repo.Guardar(modelos.Reserva{
		OfertaID:      2,
		Estado:        modelos.ReservaPendiente,
		Inicio:        time.Now().Add(time.Hour),
		Fin:           time.Now().Add(2 * time.Hour),
		MontoAcordado: 50,
	})
	if err != nil {
		t.Fatal(err)
	}

	repo.RegistrarPropietario(propia.ID, 2)
	repo.RegistrarPropietario(ajena.ID, 3)

	servicio := reservas.Servicio{Repo: repo}

	servidor := Nuevo(
		servicio,
		reservas.Actor{UsuarioID: 2, Rol: "cliente"},
		nil,
	)

	transporteServidor, transporteCliente :=
		mcp.NewInMemoryTransports()

	sesionServidor, err := servidor.Connect(
		ctx, transporteServidor, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer sesionServidor.Close()

	cliente := mcp.NewClient(
		&mcp.Implementation{
			Name:    "pruebas-mcp",
			Version: "1.0.0",
		},
		nil,
	)

	sesion, err := cliente.Connect(
		ctx, transporteCliente, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer sesion.Close()

	t.Run("CuatroHerramientas", func(t *testing.T) {
		lista, err := sesion.ListTools(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}

		esperadas := map[string]bool{
			"mis_reservas":   false,
			"ver_reserva":    false,
			"reservar":       false,
			"cambiar_estado": false,
		}

		for _, herramienta := range lista.Tools {
			if _, existe := esperadas[herramienta.Name]; existe {
				esperadas[herramienta.Name] = true
			}
		}

		for nombre, encontrada := range esperadas {
			if !encontrada {
				t.Errorf("Falta herramienta: %s", nombre)
			}
		}

		if len(lista.Tools) != 4 {
			t.Fatalf("Se esperaban cuatro herramientas")
		}
	})

	t.Run("MisReservas", func(t *testing.T) {
		resultado, err := sesion.CallTool(
			ctx,
			&mcp.CallToolParams{
				Name:      "mis_reservas",
				Arguments: map[string]any{},
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if resultado.IsError {
			t.Fatal("No se pudieron listar las reservas")
		}

		t.Logf("Resultado: %+v", resultado.StructuredContent)
	})

	t.Run("ReservaPropia", func(t *testing.T) {
		resultado, err := sesion.CallTool(
			ctx,
			&mcp.CallToolParams{
				Name: "ver_reserva",
				Arguments: map[string]any{
					"id": propia.ID,
				},
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if resultado.IsError {
			t.Fatal("El propietario debe poder consultar")
		}
	})

	t.Run("ReservaAjena", func(t *testing.T) {
		resultado, err := sesion.CallTool(
			ctx,
			&mcp.CallToolParams{
				Name: "ver_reserva",
				Arguments: map[string]any{
					"id": ajena.ID,
				},
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if !resultado.IsError {
			t.Fatal("Fallo de seguridad: acceso a reserva ajena")
		}
	})

	t.Run("CambioEstadoProhibido", func(t *testing.T) {
		resultado, err := sesion.CallTool(
			ctx,
			&mcp.CallToolParams{
				Name: "cambiar_estado",
				Arguments: map[string]any{
					"id":     propia.ID,
					"estado": "confirmada",
				},
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if !resultado.IsError {
			t.Fatal("El cliente no debe confirmar reservas")
		}

		actual, ok := repo.Obtener(propia.ID)
		if !ok || actual.Estado != modelos.ReservaPendiente {
			t.Fatal("La reserva fue modificada sin permiso")
		}
	})
}
