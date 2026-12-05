package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLimitarLoginPorIP(t *testing.T) {
	handler := LimitarLogin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	doRequest := func(remoteAddr string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/login", nil)
		request.RemoteAddr = remoteAddr
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}

	for i := 0; i < 5; i++ {
		if response := doRequest("203.0.113.1:1234"); response.Code != http.StatusNoContent {
			t.Fatalf("request %d from first IP: got status %d, want %d", i+1, response.Code, http.StatusNoContent)
		}
	}

	response := doRequest("203.0.113.1:1234")
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("sixth request from first IP: got status %d, want %d", response.Code, http.StatusTooManyRequests)
	}
	if got := response.Header().Get("Retry-After"); got != "12" {
		t.Fatalf("Retry-After: got %q, want %q", got, "12")
	}

	if response := doRequest("203.0.113.2:1234"); response.Code != http.StatusNoContent {
		t.Fatalf("request from second IP: got status %d, want %d", response.Code, http.StatusNoContent)
	}
}
