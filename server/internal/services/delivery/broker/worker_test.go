package broker

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Sanjit10/ChatAgent/server/internal/services/delivery"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

type failingAcker struct {
	ackErr, nackErr error
	acked, nacked   bool
	requeued        bool
}

func (a *failingAcker) Ack(uint64, bool) error { a.acked = true; return a.ackErr }
func (a *failingAcker) Nack(_ uint64, _ bool, requeue bool) error {
	a.nacked, a.requeued = true, requeue
	return a.nackErr
}
func (a *failingAcker) Reject(tag uint64, requeue bool) error { return a.Nack(tag, false, requeue) }

func TestMalformedSettlementFailureIsTerminal(t *testing.T) {
	failure := errors.New("settlement failed")
	acker := &failingAcker{nackErr: failure}
	err := (&Worker{}).handleDelivery(t.Context(), amqp.Delivery{Body: []byte(`{"broken":true}`), Acknowledger: acker})
	if !errors.Is(err, failure) || !acker.nacked || acker.requeued {
		t.Fatalf("malformed settlement = %v, %#v", err, acker)
	}
}

func TestPersistenceSettlementMapping(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want rabbitmq.AckType
	}{
		{"committed", nil, rabbitmq.Ack},
		{"invalid", delivery.ErrInvalidSubmission, rabbitmq.NackDiscard},
		{"wrapped invalid", fmt.Errorf("%w: missing channel", delivery.ErrInvalidSubmission), rabbitmq.NackDiscard},
		{"database connection", errors.New("connection refused"), rabbitmq.NackRequeue},
		{"cancelled transaction", context.Canceled, rabbitmq.NackRequeue},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := SettlementFor(test.err); got != test.want {
				t.Fatalf("settlement = %v; want %v", got, test.want)
			}
		})
	}
}
