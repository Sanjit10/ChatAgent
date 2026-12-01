package delivery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Sanjit10/ChatServer/internal/message"
	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	"github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
)

var ErrInvalidSubmission = errors.New("invalid submitted message")

type Service struct {
	db       *sql.DB
	consumer *rabbitmq.Consumer
	fanout   *rabbitmq.FanoutPublisher
}

func NewService(db *sql.DB, conn *amqp.Connection) (*Service, error) {
	fanout, err := rabbitmq.NewFanoutPublisher(conn)
	if err != nil {
		return nil, err
	}
	consumer, err := rabbitmq.NewSubmissionConsumer(conn)
	if err != nil {
		return nil, errors.Join(err, fanout.Close())
	}
	return &Service{db: db, consumer: consumer, fanout: fanout}, nil
}

// Run has exactly one synchronous worker. PostgreSQL message_id is the v1 order, not a gap-free sequence.
func (s *Service) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	watchFinished := make(chan struct{})
	go func() {
		defer close(watchFinished)
		select {
		case reason := <-s.fanout.Done():
			if ctx.Err() == nil {
				log.Printf("live publisher closed; committed messages remain durable: %v", reason)
			}
		case <-ctx.Done():
		}
	}()
	err := s.consumer.Run(ctx, s.handleDelivery)
	cancel()
	<-watchFinished
	return err
}

func (s *Service) Close() error {
	return errors.Join(s.consumer.Close(), s.fanout.Close())
}

func settlementFor(err error) rabbitmq.AckType {
	if err == nil {
		return rabbitmq.Ack
	}
	// Recipient foreign-key races are temporary; only invalid message references are permanent.
	var pgError *pq.Error
	if errors.Is(err, ErrInvalidSubmission) || (errors.As(err, &pgError) && pgError.Code == "23503" && pgError.Table == "messages") {
		return rabbitmq.NackDiscard
	}
	return rabbitmq.NackRequeue
}

func (s *Service) handleDelivery(ctx context.Context, delivery amqp.Delivery) error {
	submitted, err := message.DecodeSubmission(delivery.Body)
	if err != nil {
		log.Printf("reject invalid ingestion: %v", err)
		return delivery.Nack(false, false)
	}
	persisted, err := s.persistMessage(ctx, submitted)
	if ctx.Err() != nil && err != nil {
		return nil // Channel cleanup requeues unfinished work on shutdown.
	}
	switch settlementFor(err) {
	case rabbitmq.NackDiscard:
		log.Printf("reject event %s: %v", submitted.EventID, err)
		return delivery.Nack(false, false)
	case rabbitmq.NackRequeue:
		return errors.Join(fmt.Errorf("temporary persistence failure for event %s: %w", submitted.EventID, err), delivery.Nack(false, true))
	}
	if err := delivery.Ack(false); err != nil {
		return fmt.Errorf("ack committed event %s: %w", submitted.EventID, err)
	}
	// Live publication follows settlement; its failure cannot replay the committed ingestion solely for fan-out.
	publishCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := s.fanout.Publish(publishCtx, persisted); err != nil {
		log.Printf("best-effort fan-out failed for message %d: %v", persisted.MessageID, err)
	}
	return nil
}
