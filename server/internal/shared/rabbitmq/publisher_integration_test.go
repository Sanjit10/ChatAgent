//go:build integration

package rabbitmq

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/Sanjit10/ChatAgent/server/internal/testsupport"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func TestConfirmedIngestionAndBestEffortFanout(t *testing.T) {
	url := testsupport.RabbitMQ(t)
	conn := connectTestRabbitMQ(t, url)
	publisher, err := NewIngestionPublisher(conn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := publisher.Close(); err != nil {
			t.Error(err)
		}
	})
	channel, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	submitted := events.SubmitMessage{EventID: uuid.New(), SenderID: uuid.New(), ChannelID: uuid.New(), Content: "hello"}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := publisher.Publish(ctx, submitted); err != nil {
		t.Fatal(err)
	}
	delivery, ok, err := channel.Get(PersistMessageQueueName, false)
	if err != nil || !ok || delivery.DeliveryMode != amqp.Persistent {
		t.Fatalf("durable submission = %#v, %t, %v", delivery, ok, err)
	}
	got, err := events.DecodeSubmission(delivery.Body)
	if err != nil || got != submitted || delivery.MessageId != submitted.EventID.String() {
		t.Fatalf("submitted facts = %#v, %v", got, err)
	}
	if err := delivery.Ack(false); err != nil {
		t.Fatal(err)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if err := publisher.Publish(cancelled, submitted); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled publication = %v", err)
	}
	if err := channel.QueueUnbind(PersistMessageQueueName, SubmitMessageRoutingKey, MessageCommandsExchangeName, nil); err != nil {
		t.Fatal(err)
	}
	if err := publisher.Publish(ctx, submitted); !errors.Is(err, ErrUnroutable) {
		t.Fatalf("missing route = %v; want unroutable", err)
	}
	if _, ok, err := channel.Get(PersistMessageQueueName, true); err != nil || ok {
		t.Fatalf("cancelled/unroutable publication reached ingestion: %t, %v", ok, err)
	}

	first, err := NewGatewayConsumer(conn)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewGatewayConsumer(connectTestRabbitMQ(t, url))
	if err != nil {
		t.Fatal(err)
	}
	other, err := channel.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := channel.QueueBind(other.Name, "message.other", MessageEventsExchangeName, false, nil); err != nil {
		t.Fatal(err)
	}
	fanout, err := NewFanoutPublisher(conn)
	if err != nil {
		t.Fatal(err)
	}
	persisted := events.MessagePersisted{
		EventID: submitted.EventID, MessageID: 42, SenderID: submitted.SenderID,
		SenderName: "alice", ChannelID: submitted.ChannelID, Content: submitted.Content, SentAt: time.Now().UTC(),
	}
	for range 2 {
		if err := fanout.Publish(ctx, persisted); err != nil {
			t.Fatal(err)
		}
		for _, consumer := range []*Consumer{first, second} {
			select {
			case delivery := <-consumer.deliveries:
				got, err := events.DecodePersisted(delivery.Body)
				if err != nil || got.MessageID != persisted.MessageID || delivery.DeliveryMode != amqp.Transient || delivery.RoutingKey != MessagePersistedRoutingKey {
					t.Fatalf("live event = %#v, %v; delivery = %#v", got, err, delivery)
				}
				if err := delivery.Ack(false); err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
	}
	if _, ok, err := channel.Get(other.Name, true); err != nil || ok {
		t.Fatalf("wrong event key received fan-out: %t, %v", ok, err)
	}
	if err := publisher.Close(); err != nil {
		t.Fatal(err)
	}
	if err := publisher.Publish(ctx, submitted); !errors.Is(err, amqp.ErrClosed) && !errors.Is(err, ErrPublisherClosed) {
		t.Fatalf("closed publisher = %v", err)
	}
	if err := errors.Join(first.Close(), second.Close(), fanout.Close()); err != nil {
		t.Fatal(err)
	}
}

func TestSettlementFailureTerminatesConsumer(t *testing.T) {
	conn := connectTestRabbitMQ(t, testsupport.RabbitMQ(t))
	publisher, err := NewIngestionPublisher(conn)
	if err != nil {
		t.Fatal(err)
	}
	consumer, err := NewSubmissionConsumer(conn)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	submitted := events.SubmitMessage{EventID: uuid.New(), SenderID: uuid.New(), ChannelID: uuid.New(), Content: "hello"}
	if err := publisher.Publish(ctx, submitted); err != nil {
		t.Fatal(err)
	}
	err = consumer.Run(ctx, func(_ context.Context, delivery amqp.Delivery) error {
		if err := consumer.Close(); err != nil {
			return err
		}
		return delivery.Ack(false)
	})
	if !errors.Is(err, amqp.ErrClosed) {
		t.Fatalf("uncertain settlement did not terminate intake: %v", err)
	}
}
