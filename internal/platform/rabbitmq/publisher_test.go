package rabbitmq

import (
	"context"
	"errors"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestPublisherConfirmationOutcomes(t *testing.T) {
	for _, name := range []string{"ack", "nack", "return before ack", "cancel", "channel closure", "wrong sequence"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			confirmations := make(chan amqp.Confirmation, 1)
			returns := make(chan amqp.Return, 1)
			closed := make(chan *amqp.Error, 1)
			var want error
			switch name {
			case "ack":
				confirmations <- amqp.Confirmation{DeliveryTag: 1, Ack: true}
			case "nack":
				confirmations <- amqp.Confirmation{DeliveryTag: 1, Ack: false}
				want = ErrPublishNack
			case "return before ack":
				returns <- amqp.Return{ReplyCode: 312, ReplyText: "NO_ROUTE"}
				confirmations <- amqp.Confirmation{DeliveryTag: 1, Ack: true}
				want = ErrUnroutable
			case "cancel":
				cancel()
				want = context.Canceled
			case "channel closure":
				close(closed)
				want = ErrPublisherClosed
			case "wrong sequence":
				confirmations <- amqp.Confirmation{DeliveryTag: 2, Ack: true}
			}
			err := waitConfirmation(ctx, 1, confirmations, returns, closed)
			if name == "wrong sequence" {
				if err == nil {
					t.Fatal("accepted another publication's confirmation")
				}
			} else if !errors.Is(err, want) {
				t.Fatalf("confirmation outcome = %v; want %v", err, want)
			}
		})
	}
}
