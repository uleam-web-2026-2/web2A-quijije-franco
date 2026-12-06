package ia

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/ia/proveedores"
)

const Limite = 20
const Periodo = time.Hour

type ventana struct {
	Cantidad int
	Vence    time.Time
}

type Limitador struct {
	mu       sync.Mutex
	usuarios map[uint]ventana
}

func NuevoLimitador() *Limitador {
	return &Limitador{
		usuarios: make(map[uint]ventana),
	}
}

func (l *Limitador) Permitir(id uint) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	ahora := time.Now()

	for usuario, v := range l.usuarios {
		if !ahora.Before(v.Vence) {
			delete(l.usuarios, usuario)
		}
	}

	v, existe := l.usuarios[id]

	if !existe {
		v = ventana{
			Vence: ahora.Add(Periodo),
		}
	}

	if v.Cantidad >= Limite {
		return false
	}

	v.Cantidad++
	l.usuarios[id] = v

	return true
}

func DesdeEntorno() Servicio {
	nombre := strings.ToLower(
		strings.TrimSpace(os.Getenv("IA_PROVEEDOR")),
	)

	switch nombre {
	case "gemini":
		return Servicio{
			Proveedor: "gemini",
			Modelo: proveedores.Gemini{
				Clave:  os.Getenv("GEMINI_API_KEY"),
				Modelo: os.Getenv("GEMINI_MODELO"),
			},
		}

	case "groq":
		return Servicio{
			Proveedor: "groq",
			Modelo: proveedores.Groq{
				Clave:  os.Getenv("GROQ_API_KEY"),
				Modelo: os.Getenv("GROQ_MODELO"),
			},
		}

	default:
		return Servicio{
			Proveedor: "no_configurado",
		}
	}
}

func responder(w http.ResponseWriter, estado int, datos interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	json.NewEncoder(w).Encode(datos)
}

func Manejador(servicio Servicio) http.HandlerFunc {
	limitador := NuevoLimitador()

	return func(w http.ResponseWriter, r *http.Request) {
		claims := auth.ClaimsFrom(r)

		if claims == nil || claims.UsuarioID == 0 {
			responder(w, 401, map[string]interface{}{
				"ok":      false,
				"mensaje": "Autenticacion requerida",
			})
			return
		}

		if claims.Rol != "cliente" {
			responder(w, 403, map[string]interface{}{
				"ok":      false,
				"mensaje": "Acceso prohibido",
			})
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		var solicitud Solicitud

		if err := json.NewDecoder(r.Body).Decode(&solicitud); err != nil {
			responder(w, 400, map[string]interface{}{
				"ok":      false,
				"mensaje": "Peticion invalida",
			})
			return
		}

		if !limitador.Permitir(claims.UsuarioID) {
			responder(w, 429, map[string]interface{}{
				"ok":      false,
				"mensaje": "Limite de 20 peticiones por hora alcanzado",
			})
			return
		}

		resultado, err := servicio.Recomendar(r.Context(), solicitud)

		if err != nil {
			responder(w, 422, map[string]interface{}{
				"ok":      false,
				"mensaje": "Verifica deporte, presupuesto y participantes",
			})
			return
		}

		responder(w, 200, map[string]interface{}{
			"ok":    true,
			"datos": resultado,
		})
	}
}
