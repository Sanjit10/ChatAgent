// Package broker adapts RabbitMQ ingestion and fan-out to the delivery processor.
package broker

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/Sanjit10/ChatAgent/server/internal/services/delivery"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Worker struct {
	processor *delivery.Processor
	consumer  *rabbitmq.Consumer
	fanout    *rabbitmq.FanoutPublisher
}

func NewWorker(conn *amqp.Connection, repo delivery.Repository) (*Worker, error) {
	fanout, err := rabbitmq.NewFanoutPublisher(conn)
	if err != nil {
		return nil, err
	}
	consumer, err := rabbitmq.NewSubmissionConsumer(conn)
	if err != nil {
		return nil, errors.Join(err, fanout.Close())
	}
	return &Worker{
		processor: delivery.NewProcessor(repo, fanout),
		consumer:  consumer,
		fanout:    fanout,
	}, nil
}

// Run has one synchronous worker. PostgreSQL message_id is the v1 order, not a gap-free sequence.
func (w *Worker) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	watchFinished := make(chan struct{})
	go func() {
		defer close(watchFinished)
		select {
		case reason := <-w.fanout.Done():
			if ctx.Err() == nil {
				log.Printf("live publisher closed; committed messages remain durable: %v", reason)
			}
		case <-ctx.Done():
		}
	}()
	err := w.consumer.Run(ctx, w.handleDelivery)
	cancel()
	<-watchFinished
	return err
}

func (w *Worker) Close() error {
	return errors.Join(w.consumer.Close(), w.fanout.Close())
}

func SettlementFor(err error) rabbitmq.AckType {
	if err == nil {
		return rabbitmq.Ack
	}
	if errors.Is(err, delivery.ErrInvalidSubmission) {
		return rabbitmq.NackDiscard
	}
	return rabbitmq.NackRequeue
}

func (w *Worker) handleDelivery(ctx context.Context, msg amqp.Delivery) error {
	submitted, err := events.DecodeSubmission(msg.Body)
	if err != nil {
		log.Printf("reject invalid ingestion: %v", err)
		return msg.Nack(false, false)
	}
	persisted, err := w.processor.Persist(ctx, submitted)
	if ctx.Err() != nil && err != nil {
		return nil // Channel cleanup requeues unfinished work on shutdown.
	}
	switch SettlementFor(err) {
	case rabbitmq.NackDiscard:
		log.Printf("reject event %s: %v", submitted.EventID, err)
		return msg.Nack(false, false)
	case rabbitmq.NackRequeue:
		return errors.Join(fmt.Errorf("temporary persistence failure for event %s: %w", submitted.EventID, err), msg.Nack(false, true))
	}
	if err := msg.Ack(false); err != nil {
		return fmt.Errorf("ack committed event %s: %w", submitted.EventID, err)
	}
	w.processor.PublishLive(ctx, persisted)
	return nil
}
