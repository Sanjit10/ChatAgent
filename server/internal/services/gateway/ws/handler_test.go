package ws

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Sanjit10/ChatAgent/server/internal/services/gateway"
)

func TestCheckOriginMatchesConfiguredAllowlist(t *testing.T) {
	handler := NewHandler(t.Context(), gateway.NewHub(), nil, "secret", []string{"https://localhost:5173", "http://localhost:5173"}, nil)

	allowedReq := httptest.NewRequest(http.MethodGet, "/ws", nil)
	allowedReq.Header.Set("Origin", "https://localhost:5173")
	if !handler.CheckOrigin(allowedReq) {
		t.Fatal("expected configured origin to be allowed")
	}

	deniedReq := httptest.NewRequest(http.MethodGet, "/ws", nil)
	deniedReq.Header.Set("Origin", "https://evil.example")
	if handler.CheckOrigin(deniedReq) {
		t.Fatal("expected unconfigured origin to be rejected")
	}

	emptyReq := httptest.NewRequest(http.MethodGet, "/ws", nil)
	if handler.CheckOrigin(emptyReq) {
		t.Fatal("expected missing origin header to be rejected")
	}
}

func TestServeWSRejectsMissingOrInvalidToken(t *testing.T) {
	handler := NewHandler(t.Context(), gateway.NewHub(), nil, "secret", []string{"https://localhost:5173"}, nil)

	for _, url := range []string{"/ws", "/ws?token=not-a-valid-jwt"} {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		rec := httptest.NewRecorder()
		handler.ServeWS(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s status = %d; want 401", url, rec.Code)
		}
	}
}
