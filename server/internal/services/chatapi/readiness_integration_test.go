//go:build integration

package chatapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/testsupport"
)

func TestInternalReadiness(t *testing.T) {
	db := testsupport.Postgres(t)
	public, internal := NewHandlers(db, "test-secret", nil)
	probe := func(handler http.Handler, wantStatus int, wantBody string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodGet, "/health", nil))
		if ctx.Err() != nil {
			t.Fatalf("GET /health outlasted the request deadline: %v", ctx.Err())
		}
		if w.Code != wantStatus || w.Body.String() != wantBody {
			t.Fatalf("GET /health = %d %q, want %d %q", w.Code, w.Body.String(), wantStatus, wantBody)
		}
	}

	probe(public, http.StatusNotFound, "404 page not found\n")
	probe(internal, http.StatusOK, "OK")

	db.SetMaxOpenConns(1)
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	probe(internal, http.StatusServiceUnavailable, "Service Unavailable\n")
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	probe(internal, http.StatusOK, "OK")

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	probe(internal, http.StatusServiceUnavailable, "Service Unavailable\n")
}
