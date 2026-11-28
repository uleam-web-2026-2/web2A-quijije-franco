package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSAllowsConfiguredOriginAndRejectsOtherPreflights(t *testing.T) {
	const allowedOrigin = "http://localhost:5173"
	nextCalled := false
	handler := CORS(allowedOrigin)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	}))

	allowed := httptest.NewRequest(http.MethodOptions, "/reservas", nil)
	allowed.Header.Set("Origin", allowedOrigin)
	allowed.Header.Set("Access-Control-Request-Method", http.MethodPost)
	allowedResponse := httptest.NewRecorder()
	handler.ServeHTTP(allowedResponse, allowed)
	if allowedResponse.Code != http.StatusNoContent {
		t.Fatalf("preflight permitido: se esperaba 204, obtuvo %d", allowedResponse.Code)
	}
	if got := allowedResponse.Header().Get("Access-Control-Allow-Origin"); got != allowedOrigin {
		t.Fatalf("origen permitido inesperado: %q", got)
	}
	if nextCalled {
		t.Fatal("el preflight no debe ejecutar el handler")
	}

	forbidden := httptest.NewRequest(http.MethodOptions, "/reservas", nil)
	forbidden.Header.Set("Origin", "http://malicioso.example")
	forbiddenResponse := httptest.NewRecorder()
	handler.ServeHTTP(forbiddenResponse, forbidden)
	if forbiddenResponse.Code != http.StatusForbidden {
		t.Fatalf("preflight ajeno: se esperaba 403, obtuvo %d", forbiddenResponse.Code)
	}
	if got := forbiddenResponse.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("no debe habilitarse un origen ajeno: %q", got)
	}
}
