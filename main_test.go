package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/modelos"
)

func TestFlujoDemostracionReservas(t *testing.T) {
	r := NewRouter()
	req := httptest.NewRequest(http.MethodGet, "/reservas", nil)
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != 401 {
		t.Fatalf("sin token: %d", res.Code)
	}
	login := func(correo, password string) string {
		b, _ := json.Marshal(map[string]string{"correo": correo, "password": password})
		q := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(b))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		if w.Code != 200 {
			t.Fatalf("login %s: %d", correo, w.Code)
		}
		var out struct {
			Datos struct {
				Token string `json:"token"`
			} `json:"datos"`
		}
		_ = json.NewDecoder(w.Body).Decode(&out)
		return out.Datos.Token
	}
	admin := login("admin@reservas.local", "admin-2026")
	cliente := login("cliente@reservas.local", "cliente-2026")
	listRequest := httptest.NewRequest(http.MethodGet, "/reservas", nil)
	listRequest.Header.Set("Authorization", "Bearer "+admin)
	listResponse := httptest.NewRecorder()
	r.ServeHTTP(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("listar con token: %d", listResponse.Code)
	}
	body := bytes.NewBufferString(`{"oferta_id":1,"inicio":"2030-10-15T19:00:00Z","fin":"2030-10-15T20:30:00Z","monto_acordado":35,"pago_estado":"verificado","pago_url":"demo://comprobante"}`)
	q := httptest.NewRequest(http.MethodPost, "/reservas", body)
	q.Header.Set("Authorization", "Bearer "+admin)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	if w.Code != 201 {
		t.Fatalf("crear: %d", w.Code)
	}
	var created struct {
		Datos struct {
			ID uint `json:"reserva_id"`
		} `json:"datos"`
	}
	_ = json.NewDecoder(w.Body).Decode(&created)
	change := func(token, state string) int {
		b := bytes.NewBufferString(`{"estado":"` + state + `"}`)
		q := httptest.NewRequest(http.MethodPatch, "/reservas/"+itoa(created.Datos.ID)+"/estado", b)
		q.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		return w.Code
	}
	if got := change(cliente, "confirmada"); got != 403 {
		t.Fatalf("rol: %d", got)
	}
	if got := change(admin, "confirmada"); got != 200 {
		t.Fatalf("admin: %d", got)
	}
	if got := change(admin, "confirmada"); got != 422 {
		t.Fatalf("prohibida: %d", got)
	}
}

func TestWebSocketValidaSesionOrigenYNotificaSoloAlPropietario(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	defer server.Close()
	client := server.Client()

	response, err := client.Get(server.URL + "/ws")
	if err != nil {
		t.Fatalf("GET /ws sin token: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("sin token: se esperaba 401, obtuvo %d", response.StatusCode)
	}
	t.Logf("sin token: HTTP %d", response.StatusCode)

	tokens := auth.New(os.Getenv("JWT_SECRET"))
	ana, err := tokens.Token(2, modelos.RolCliente)
	if err != nil {
		t.Fatal(err)
	}
	eva, err := tokens.Token(4, modelos.RolCliente)
	if err != nil {
		t.Fatal(err)
	}
	luis, err := tokens.Token(1, modelos.RolAdmin)
	if err != nil {
		t.Fatal(err)
	}
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	dial := func(token, origin string) (*websocket.Conn, *http.Response, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		header := make(http.Header)
		header.Set("Origin", origin)
		return websocket.Dial(ctx, wsURL+"?token="+url.QueryEscape(token), &websocket.DialOptions{HTTPHeader: header})
	}

	conn, badOriginResponse, err := dial(ana, "http://malicioso.example")
	if err == nil {
		conn.Close(websocket.StatusNormalClosure, "")
		t.Fatal("se aceptó una conexión desde un origen no autorizado")
	}
	if badOriginResponse == nil || badOriginResponse.StatusCode != http.StatusForbidden {
		t.Fatalf("origen inválido: se esperaba 403, respuesta=%v", badOriginResponse)
	}
	t.Logf("origen no permitido: HTTP %d", badOriginResponse.StatusCode)

	createRequest, err := http.NewRequest(http.MethodPost, server.URL+"/reservas", strings.NewReader(`{"oferta_id":1,"inicio":"2030-10-15T19:00:00Z","fin":"2030-10-15T20:30:00Z","monto_acordado":35}`))
	if err != nil {
		t.Fatal(err)
	}
	createRequest.Header.Set("Authorization", "Bearer "+ana)
	createResponse, err := client.Do(createRequest)
	if err != nil {
		t.Fatalf("crear reserva: %v", err)
	}
	defer createResponse.Body.Close()
	if createResponse.StatusCode != http.StatusCreated {
		t.Fatalf("crear reserva: se esperaba 201, obtuvo %d", createResponse.StatusCode)
	}
	var created struct {
		Datos struct {
			ID uint `json:"reserva_id"`
		} `json:"datos"`
	}
	if err := json.NewDecoder(createResponse.Body).Decode(&created); err != nil {
		t.Fatalf("leer reserva creada: %v", err)
	}
	if created.Datos.ID == 0 {
		t.Fatal("la respuesta no incluyó el ID de la reserva")
	}

	ownerConn, ownerResponse, err := dial(ana, originFront)
	if err != nil {
		t.Fatalf("conectar al WebSocket del propietario: %v", err)
	}
	defer ownerConn.Close(websocket.StatusNormalClosure, "")
	if ownerResponse.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("con propietario: se esperaba 101, obtuvo %d", ownerResponse.StatusCode)
	}
	t.Logf("origen permitido (propietario): HTTP %d", ownerResponse.StatusCode)

	otherConn, otherResponse, err := dial(eva, originFront)
	if err != nil {
		t.Fatalf("conectar al WebSocket de otra cliente: %v", err)
	}
	defer otherConn.Close(websocket.StatusNormalClosure, "")
	if otherResponse.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("con otra cliente: se esperaba 101, obtuvo %d", otherResponse.StatusCode)
	}

	changeRequest, err := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/reservas/%d/estado", server.URL, created.Datos.ID), strings.NewReader(`{"estado":"cancelada"}`))
	if err != nil {
		t.Fatal(err)
	}
	changeRequest.Header.Set("Authorization", "Bearer "+luis)
	changeResponse, err := client.Do(changeRequest)
	if err != nil {
		t.Fatalf("cambiar estado: %v", err)
	}
	changeResponse.Body.Close()
	if changeResponse.StatusCode != http.StatusOK {
		t.Fatalf("cambiar estado: se esperaba 200, obtuvo %d", changeResponse.StatusCode)
	}

	readCtx, cancelRead := context.WithTimeout(context.Background(), 2*time.Second)
	messageType, payload, err := ownerConn.Read(readCtx)
	cancelRead()
	if err != nil {
		t.Fatalf("el propietario no recibió el aviso: %v", err)
	}
	if messageType != websocket.MessageText {
		t.Fatalf("se esperaba un mensaje de texto, obtuvo %v", messageType)
	}
	var aviso struct {
		Tipo   string `json:"tipo"`
		ID     uint   `json:"id"`
		Estado string `json:"estado"`
	}
	if err := json.Unmarshal(payload, &aviso); err != nil {
		t.Fatalf("aviso inválido: %v", err)
	}
	if aviso.Tipo != "estado_cambiado" || aviso.ID != created.Datos.ID || aviso.Estado != modelos.ReservaCancelada {
		t.Fatalf("aviso inesperado: %+v", aviso)
	}
	t.Logf("aviso recibido solo por el propietario: %s", payload)

	start := time.Now()
	noNoticeCtx, cancelNoNotice := context.WithTimeout(context.Background(), 250*time.Millisecond)
	_, _, err = otherConn.Read(noNoticeCtx)
	cancelNoNotice()
	if err == nil {
		t.Fatal("la otra usuaria del mismo rol recibió un aviso ajeno")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("la conexión de la otra cliente terminó inesperadamente: %v", err)
	}
	if time.Since(start) < 150*time.Millisecond {
		t.Fatalf("la conexión de la otra cliente se cerró antes de comprobar que no recibió aviso: %v", err)
	}
	t.Log("otra cliente del mismo rol: sin aviso")
}

func TestWebSocketAvisaAAdministradoresAlCrearReservaYExcluyeAlCreador(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	defer server.Close()
	tokens := auth.New(os.Getenv("JWT_SECRET"))
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"

	connect := func(usuarioID uint, rol string) *websocket.Conn {
		t.Helper()
		token, err := tokens.Token(usuarioID, rol)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		header := make(http.Header)
		header.Set("Origin", originFront)
		conn, response, err := websocket.Dial(ctx, wsURL+"?token="+url.QueryEscape(token), &websocket.DialOptions{HTTPHeader: header})
		if err != nil {
			t.Fatalf("conectar usuario %d (%s): %v", usuarioID, rol, err)
		}
		if response.StatusCode != http.StatusSwitchingProtocols {
			conn.Close(websocket.StatusNormalClosure, "")
			t.Fatalf("usuario %d: se esperaba 101, obtuvo %d", usuarioID, response.StatusCode)
		}
		return conn
	}

	adminUno := connect(1, modelos.RolAdmin)
	defer adminUno.Close(websocket.StatusNormalClosure, "")
	adminDos := connect(6, modelos.RolAdmin)
	defer adminDos.Close(websocket.StatusNormalClosure, "")
	creador := connect(2, modelos.RolCliente)
	defer creador.Close(websocket.StatusNormalClosure, "")
	otroCliente := connect(4, modelos.RolCliente)
	defer otroCliente.Close(websocket.StatusNormalClosure, "")

	creatorToken, err := tokens.Token(2, modelos.RolCliente)
	if err != nil {
		t.Fatal(err)
	}
	createRequest, err := http.NewRequest(http.MethodPost, server.URL+"/reservas", strings.NewReader(`{"oferta_id":1,"inicio":"2030-10-15T19:00:00Z","fin":"2030-10-15T20:30:00Z","monto_acordado":35}`))
	if err != nil {
		t.Fatal(err)
	}
	createRequest.Header.Set("Authorization", "Bearer "+creatorToken)
	createResponse, err := server.Client().Do(createRequest)
	if err != nil {
		t.Fatalf("crear reserva: %v", err)
	}
	defer createResponse.Body.Close()
	if createResponse.StatusCode != http.StatusCreated {
		t.Fatalf("crear reserva: se esperaba 201, obtuvo %d", createResponse.StatusCode)
	}
	var created struct {
		Datos struct {
			ID uint `json:"reserva_id"`
		} `json:"datos"`
	}
	if err := json.NewDecoder(createResponse.Body).Decode(&created); err != nil {
		t.Fatalf("leer reserva creada: %v", err)
	}
	if created.Datos.ID == 0 {
		t.Fatal("la respuesta no incluyó el ID de la reserva")
	}
	t.Logf("crear reserva como cliente: HTTP %d", createResponse.StatusCode)

	readNotice := func(conn *websocket.Conn, name string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		messageType, payload, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("%s no recibió el aviso: %v", name, err)
		}
		if messageType != websocket.MessageText {
			t.Fatalf("%s: se esperaba un mensaje de texto, obtuvo %v", name, messageType)
		}
		var notice struct {
			Tipo   string `json:"tipo"`
			ID     uint   `json:"id"`
			Estado string `json:"estado"`
		}
		if err := json.Unmarshal(payload, &notice); err != nil {
			t.Fatalf("%s recibió un aviso inválido: %v", name, err)
		}
		if notice.Tipo != "reserva_nueva" || notice.ID != created.Datos.ID || notice.Estado != modelos.ReservaPendiente {
			t.Fatalf("%s recibió un aviso inesperado: %+v", name, notice)
		}
		t.Logf("%s recibió reserva_nueva para reserva %d", name, notice.ID)
	}
	readNotice(adminUno, "administrador 1")
	readNotice(adminDos, "administrador 2")

	assertNoNotice := func(conn *websocket.Conn, name string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		_, _, err := conn.Read(ctx)
		if err == nil {
			t.Fatalf("%s recibió indebidamente el aviso de creación", name)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("%s terminó inesperadamente: %v", name, err)
		}
		t.Logf("%s: sin aviso de creación", name)
	}
	assertNoNotice(creador, "creador")
	assertNoNotice(otroCliente, "otro cliente")
}

func itoa(v uint) string {
	if v == 0 {
		return "0"
	}
	b := make([]byte, 0, 10)
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	return string(b)
}
