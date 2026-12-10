//go:build integration

package broker

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/httpx"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/rabbitmq"
	"github.com/Sanjit10/ChatAgent/server/internal/testsupport"
)

func TestGatewayReadiness(t *testing.T) {
	conn, err := rabbitmq.NewConnection(testsupport.RabbitMQ(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.CloseDeadline(time.Now().Add(time.Second)); err != nil {
			t.Error(err)
		}
	})

	for _, side := range []string{"publisher", "consumer"} {
		t.Run(side, func(t *testing.T) {
			broker, err := NewGatewayBroker(conn)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := broker.Close(); err != nil {
					t.Error(err)
				}
			})
			handler := httpx.ReadinessHandler(broker.CheckReady)
			probe := func(wantStatus int) {
				t.Helper()
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil))
				if w.Code != wantStatus {
					t.Fatalf("GET /health = %d %q, want %d", w.Code, w.Body.String(), wantStatus)
				}
			}

			probe(http.StatusOK)
			closeChannel := broker.publisher.Close
			if side == "consumer" {
				closeChannel = broker.consumer.Close
			}
			if err := closeChannel(); err != nil {
				t.Fatal(err)
			}
			if conn.IsClosed() {
				t.Fatal("closing one channel unexpectedly closed the connection")
			}
			probe(http.StatusServiceUnavailable)
		})
	}
}
