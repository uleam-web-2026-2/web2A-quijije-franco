package transporte

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
)

const colaAvisos = 16

type Avisos struct {
	mu      sync.RWMutex
	canales map[uint]map[chan reservas.Aviso]string
	tokens  *auth.Service
	origen  string
}

func NuevosAvisos(tokens *auth.Service, origen string) *Avisos {
	return &Avisos{
		canales: make(map[uint]map[chan reservas.Aviso]string),
		tokens:  tokens,
		origen:  origen,
	}
}

func (a *Avisos) Enviar(usuarioID uint, aviso reservas.Aviso) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for canal := range a.canales[usuarioID] {
		select {
		case canal <- aviso:
		default:
			log.Printf("cola de avisos llena para el usuario %d; se descarta un aviso", usuarioID)
		}
	}
}

func (a *Avisos) Publicar(aviso reservas.Aviso, excluirUsuarioID uint) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for usuarioID, conexiones := range a.canales {
		if usuarioID == excluirUsuarioID {
			continue
		}
		for canal, rol := range conexiones {
			if rol != modelos.RolAdmin {
				continue
			}
			select {
			case canal <- aviso:
			default:
				log.Printf("cola de avisos llena para el usuario %d; se descarta un aviso", usuarioID)
			}
		}
	}
}

func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	claims, err := a.tokens.Parse(r.URL.Query().Get("token"))
	if err != nil {
		respuesta.Error(w, http.StatusUnauthorized, "no_autenticado", "se requiere un token válido")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{a.origen}})
	if err != nil {
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	canal := make(chan reservas.Aviso, colaAvisos)
	a.suscribir(claims.UsuarioID, claims.Rol, canal)
	defer a.desuscribir(claims.UsuarioID, canal)

	ctx := conn.CloseRead(context.Background())
	for {
		select {
		case <-ctx.Done():
			return
		case aviso := <-canal:
			payload, err := json.Marshal(aviso)
			if err != nil {
				log.Printf("no se pudo serializar un aviso WebSocket: %v", err)
				return
			}
			writeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err = conn.Write(writeCtx, websocket.MessageText, payload)
			cancel()
			if err != nil {
				log.Printf("no se pudo enviar un aviso WebSocket al usuario %d: %v", claims.UsuarioID, err)
				return
			}
		}
	}
}

func (a *Avisos) suscribir(usuarioID uint, rol string, canal chan reservas.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.canales[usuarioID] == nil {
		a.canales[usuarioID] = make(map[chan reservas.Aviso]string)
	}
	a.canales[usuarioID][canal] = rol
}

func (a *Avisos) desuscribir(usuarioID uint, canal chan reservas.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.canales[usuarioID], canal)
	if len(a.canales[usuarioID]) == 0 {
		delete(a.canales, usuarioID)
	}
}
