package ws

import (
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
)

type Cliente struct {
	Conn      *websocket.Conn
	UsuarioID uint
	Rol       string
	mu        sync.Mutex
}

type Hub struct {
	mu       sync.Mutex
	clientes map[*Cliente]bool
}

func NuevoHub() *Hub {
	return &Hub{
		clientes: make(map[*Cliente]bool),
	}
}

func (h *Hub) Conectar(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFrom(r)

	if claims == nil || claims.ExpiresAt == nil {
		http.Error(w, "No autorizado", http.StatusUnauthorized)
		return
	}

	upgrader := websocket.Upgrader{
		Subprotocols: []string{"sportmatch"},
		CheckOrigin: func(r *http.Request) bool {
			origen := r.Header.Get("Origin")
			if origen == "" {
				return true
			}
			permitidos := os.Getenv("ORIGENES_PERMITIDOS")
			if permitidos == "" {
				permitidos = "http://localhost:5173,http://localhost:3000"
			}
			for _, permitido := range strings.Split(permitidos, ",") {
				if origen == strings.TrimSpace(permitido) {
					return true
				}
			}
			return false
		},
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	cliente := &Cliente{
		Conn:      conn,
		UsuarioID: claims.UsuarioID,
		Rol:       claims.Rol,
	}

	conn.SetReadLimit(4096)
	conn.SetReadDeadline(claims.ExpiresAt.Time)

	h.mu.Lock()
	h.clientes[cliente] = true
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clientes, cliente)
		h.mu.Unlock()
		conn.Close()
	}()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (h *Hub) Notificar(
	evento any,
	autorizado func(uint, string) bool,
) {
	h.mu.Lock()

	clientes := make([]*Cliente, 0, len(h.clientes))
	for cliente := range h.clientes {
		clientes = append(clientes, cliente)
	}

	h.mu.Unlock()

	for _, cliente := range clientes {
		if !autorizado(cliente.UsuarioID, cliente.Rol) {
			continue
		}

		cliente.mu.Lock()
		cliente.Conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		err := cliente.Conn.WriteJSON(evento)
		cliente.mu.Unlock()

		if err != nil {
			cliente.Conn.Close()
		}
	}
}
