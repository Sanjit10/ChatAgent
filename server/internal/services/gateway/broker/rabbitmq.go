// Package broker adapts RabbitMQ submission publishing and fan-out consumption for the gateway.
package broker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

type GatewayBroker struct {
	publisher *rabbitmq.CommandPublisher
	consumer  *rabbitmq.Consumer
	receipts  chan events.DeliveryReceipt
}

func NewGatewayBroker(conn *amqp.Connection) (*GatewayBroker, error) {
	publisher, err := rabbitmq.NewCommandPublisher(conn)
	if err != nil {
		return nil, err
	}
	consumer, err := rabbitmq.NewGatewayConsumer(conn)
	if err != nil {
		return nil, errors.Join(err, publisher.Close())
	}
	return &GatewayBroker{
		publisher: publisher,
		consumer:  consumer,
		receipts:  make(chan events.DeliveryReceipt, 64),
	}, nil
}

func (b *GatewayBroker) CheckReady(_ context.Context) error {
	// shortcut: local state relies on AMQP heartbeat detection; add an active check if faster detection is required.
	if b.publisher.IsClosed() || b.consumer.IsClosed() {
		return errors.New("gateway RabbitMQ connection or channel closed")
	}
	return nil
}

func (b *GatewayBroker) Publish(ctx context.Context, msg events.SubmitMessage) error {
	return b.publisher.Publish(ctx, msg)
}

func (b *GatewayBroker) EnqueueReceipt(receipt events.DeliveryReceipt) {
	select {
	case b.receipts <- receipt:
	default:
		// shortcut: replay covers overflow; use a durable handoff if lost receipts become unacceptable.
		log.Printf("delivery receipt buffer full for message %d; leaving it for replay", receipt.MessageID)
	}
}

func (b *GatewayBroker) publishReceipts(ctx context.Context) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case receipt := <-b.receipts:
			publishCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := b.publisher.PublishReceipt(publishCtx, receipt)
			cancel()
			if err != nil {
				log.Printf("could not confirm delivery receipt for message %d: %v", receipt.MessageID, err)
			}
		}
	}
}

func (b *GatewayBroker) Run(ctx context.Context, onPersisted func(context.Context, events.MessagePersisted) error) error {
	runCtx, cancel := context.WithCancel(ctx)
	receiptsDone := make(chan struct{})
	go func() {
		defer close(receiptsDone)
		b.publishReceipts(runCtx)
	}()
	defer func() {
		cancel()
		<-receiptsDone
	}()

	finished := make(chan error, 1)
	go func() {
		finished <- b.consumer.Run(runCtx, func(deliveryCtx context.Context, delivery amqp.Delivery) error {
			persisted, err := events.DecodePersisted(delivery.Body)
			if err != nil {
				log.Printf("discard invalid live event: %v", err)
				return delivery.Nack(false, false)
			}
			if err := onPersisted(deliveryCtx, persisted); err != nil {
				return err
			}
			return delivery.Ack(false)
		})
	}()

	select {
	case err := <-finished:
		return err
	case reason := <-b.publisher.Done():
		stopping := runCtx.Err() != nil
		cancel()
		err := <-finished
		if stopping {
			return err
		}
		return errors.Join(fmt.Errorf("command publisher closed: %v", reason), err)
	case <-runCtx.Done():
		return <-finished
	}
}

func (b *GatewayBroker) Close() error {
	return errors.Join(b.consumer.Close(), b.publisher.Close())
}
