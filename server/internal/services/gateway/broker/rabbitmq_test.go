package broker

import (
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
)

func TestFullReceiptBufferDoesNotBlockSocketWriter(t *testing.T) {
	broker := &GatewayBroker{receipts: make(chan events.DeliveryReceipt, 1)}
	first := events.DeliveryReceipt{MessageID: 1}
	broker.EnqueueReceipt(first)
	done := make(chan struct{})
	go func() {
		defer close(done)
		broker.EnqueueReceipt(events.DeliveryReceipt{MessageID: 2})
	}()
	select {
	case <-done:
		if got := <-broker.receipts; got != first {
			t.Fatalf("overflow replaced queued receipt: %+v", got)
		}
	case <-time.After(5 * time.Second):
		<-broker.receipts
		<-done
		t.Fatal("receipt overflow blocked the writer")
	}
}
