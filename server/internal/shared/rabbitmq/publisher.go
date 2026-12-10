package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	ErrPublishNack     = errors.New("broker rejected publication")
	ErrUnroutable      = errors.New("publication was returned as unroutable")
	ErrPublisherClosed = errors.New("publisher channel closed")
)

type IngestionPublisher struct {
	conn          *amqp.Connection
	channel       *amqp.Channel
	gate          chan struct{}
	confirmations <-chan amqp.Confirmation
	returns       <-chan amqp.Return
	closed        <-chan *amqp.Error
}

func NewIngestionPublisher(conn *amqp.Connection) (*IngestionPublisher, error) {
	channel, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	if err := channel.Confirm(false); err != nil {
		return nil, errors.Join(err, closeChannel(channel, conn))
	}
	return &IngestionPublisher{
		conn: conn, channel: channel, gate: make(chan struct{}, 1),
		confirmations: channel.NotifyPublish(make(chan amqp.Confirmation, 1)),
		returns:       channel.NotifyReturn(make(chan amqp.Return, 1)),
		closed:        channel.NotifyClose(make(chan *amqp.Error, 1)),
	}, nil
}

func (p *IngestionPublisher) Done() <-chan *amqp.Error { return p.closed }

func (p *IngestionPublisher) IsClosed() bool { return p.conn.IsClosed() || p.channel.IsClosed() }

func (p *IngestionPublisher) Publish(ctx context.Context, submitted events.SubmitMessage) error {
	body, err := events.EncodeSubmission(submitted)
	if err != nil {
		return err
	}
	select {
	case p.gate <- struct{}{}:
		defer func() { <-p.gate }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	stop := abortOnCancel(ctx, p.conn)
	defer stop()
	sequence := p.channel.GetNextPublishSeqNo()
	if err := p.channel.PublishWithContext(ctx, MessageCommandsExchangeName, SubmitMessageRoutingKey, true, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent,
		MessageId: submitted.EventID.String(), Body: body,
	}); err != nil {
		return fmt.Errorf("publish submission: %w", err)
	}
	return waitConfirmation(ctx, sequence, p.confirmations, p.returns, p.closed)
}

func waitConfirmation(ctx context.Context, sequence uint64, confirmations <-chan amqp.Confirmation, returns <-chan amqp.Return, closed <-chan *amqp.Error) error {
	var returned *amqp.Return
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case reason := <-closed:
			return fmt.Errorf("%w: %v", ErrPublisherClosed, reason)
		case result, ok := <-returns:
			if !ok {
				return ErrPublisherClosed
			}
			returned = &result
		case confirmation, ok := <-confirmations:
			if !ok {
				return ErrPublisherClosed
			}
			if confirmation.DeliveryTag != sequence {
				return fmt.Errorf("unexpected confirmation %d; expected %d", confirmation.DeliveryTag, sequence)
			}
			// RabbitMQ sends basic.return before its confirmation; drain it even if select chose the ack first.
			if returned == nil {
				select {
				case result, ok := <-returns:
					if !ok {
						return ErrPublisherClosed
					}
					returned = &result
				default:
				}
			}
			if returned != nil {
				return fmt.Errorf("%w: %d %s", ErrUnroutable, returned.ReplyCode, returned.ReplyText)
			}
			if !confirmation.Ack {
				return ErrPublishNack
			}
			return nil
		}
	}
}

func (p *IngestionPublisher) Close() error { return closeChannel(p.channel, p.conn) }

type FanoutPublisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	closed  <-chan *amqp.Error
}

func NewFanoutPublisher(conn *amqp.Connection) (*FanoutPublisher, error) {
	channel, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	return &FanoutPublisher{conn: conn, channel: channel, closed: channel.NotifyClose(make(chan *amqp.Error, 1))}, nil
}

func (p *FanoutPublisher) Publish(ctx context.Context, persisted events.MessagePersisted) error {
	body, err := events.EncodePersisted(persisted)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	stop := abortOnCancel(ctx, p.conn)
	defer stop()
	return p.channel.PublishWithContext(ctx, MessageEventsExchangeName, MessagePersistedRoutingKey, false, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Transient,
		MessageId: persisted.EventID.String(), Body: body,
	})
}

func (p *FanoutPublisher) Done() <-chan *amqp.Error { return p.closed }

func (p *FanoutPublisher) Close() error { return closeChannel(p.channel, p.conn) }

// AMQP writes are not interruptible by context alone; an expired operation requires connection teardown.
func abortOnCancel(ctx context.Context, conn *amqp.Connection) func() {
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		if err := conn.CloseDeadline(time.Now().Add(time.Second)); err != nil && !errors.Is(err, amqp.ErrClosed) {
			log.Printf("close cancelled AMQP connection: %v", err)
		}
	})
	return func() {
		if !stop() {
			<-done
		}
	}
}

func closeChannel(channel *amqp.Channel, conn *amqp.Connection) error {
	done := make(chan struct{})
	timer := time.AfterFunc(time.Second, func() {
		defer close(done)
		if err := conn.CloseDeadline(time.Now().Add(time.Second)); err != nil && !errors.Is(err, amqp.ErrClosed) {
			log.Printf("close stalled AMQP connection: %v", err)
		}
	})
	err := channel.Close()
	if !timer.Stop() {
		<-done
	}
	if errors.Is(err, amqp.ErrClosed) {
		return nil
	}
	return err
}
