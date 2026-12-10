package gateway

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/google/uuid"
)

type testWriteSocket struct {
	sessionSocket
	write func() error
}

func (s testWriteSocket) Close() error                     { return nil }
func (s testWriteSocket) SetWriteDeadline(time.Time) error { return nil }
func (s testWriteSocket) WriteMessage(int, []byte) error   { return s.write() }

func TestSessionReceiptsRequireSuccessfulMessageWrite(t *testing.T) {
	for _, tt := range []struct {
		name  string
		event Event
		err   error
		want  bool
	}{
		{name: "message", event: Event{Type: EventNewMessage, messageID: 1}, want: true},
		{name: "write failure", event: Event{Type: EventNewMessage, messageID: 1}, err: errors.New("socket closed")},
		{name: "confirmation frame", event: Event{Type: EventChannelSubscribed}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			unblock := sync.OnceFunc(func() { close(release) })
			receipts := make(chan events.DeliveryReceipt, 2)
			socket := testWriteSocket{write: func() error {
				close(entered)
				<-release
				return tt.err
			}}
			userID := uuid.New()
			session := NewSession(socket, nil, nil, userID)
			if !session.Enqueue(tt.event) {
				t.Fatal("could not enqueue event")
			}
			go func() {
				defer close(done)
				session.WriteLoop(ctx, func(receipt events.DeliveryReceipt) { receipts <- receipt })
			}()
			defer func() {
				unblock()
				cancel()
				<-done
			}()
			select {
			case <-entered:
			case <-ctx.Done():
				t.Fatal("socket write did not begin")
			}
			select {
			case receipt := <-receipts:
				t.Fatalf("receipt before write completed: %+v", receipt)
			default:
			}
			unblock()
			if tt.want {
				select {
				case receipt := <-receipts:
					if want := (events.DeliveryReceipt{MessageID: 1, UserID: userID}); receipt != want {
						t.Fatalf("receipt = %+v; want %+v", receipt, want)
					}
				case <-ctx.Done():
					t.Fatal("successful message write did not emit a receipt")
				}
			}
			if tt.err == nil {
				cancel()
			}
			<-done
			select {
			case receipt := <-receipts:
				t.Fatalf("unexpected receipt: %+v", receipt)
			default:
			}
		})
	}
}
