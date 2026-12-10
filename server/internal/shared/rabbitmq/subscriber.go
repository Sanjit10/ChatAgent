package rabbitmq

import (
	"context"
	"errors"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// V1 has one synchronous ingestion worker; increasing prefetch/workers changes its ordering guarantee.
const IngestionPrefetch = 1

type Consumer struct {
	conn       *amqp.Connection
	channel    *amqp.Channel
	deliveries <-chan amqp.Delivery
	closed     <-chan *amqp.Error
}

func NewSubmissionConsumer(conn *amqp.Connection) (*Consumer, error) {
	return newCommandConsumer(conn, PersistMessageQueueName)
}

func NewDeliveryReceiptConsumer(conn *amqp.Connection) (*Consumer, error) {
	return newCommandConsumer(conn, DeliveryReceiptQueueName)
}

func newCommandConsumer(conn *amqp.Connection, queue string) (*Consumer, error) {
	channel, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	if err := channel.Qos(IngestionPrefetch, 0, false); err != nil {
		return nil, errors.Join(err, closeChannel(channel, conn))
	}
	return startConsumer(conn, channel, queue)
}

func NewGatewayConsumer(conn *amqp.Connection) (*Consumer, error) {
	channel, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	if err := channel.Qos(1, 0, false); err != nil {
		return nil, errors.Join(err, closeChannel(channel, conn))
	}
	queue, err := DeclareGatewayMessageQueue(channel)
	if err != nil {
		return nil, errors.Join(err, closeChannel(channel, conn))
	}
	return startConsumer(conn, channel, queue.Name)
}

func startConsumer(conn *amqp.Connection, channel *amqp.Channel, queue string) (*Consumer, error) {
	deliveries, err := channel.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("consume %q: %w", queue, err), closeChannel(channel, conn))
	}
	return &Consumer{
		conn: conn, channel: channel, deliveries: deliveries,
		closed: channel.NotifyClose(make(chan *amqp.Error, 1)),
	}, nil
}

// Run owns intake and settlement sequencing. A handler failure closes the channel, requeuing unacked work.
func (c *Consumer) Run(ctx context.Context, handler func(context.Context, amqp.Delivery) error) (err error) {
	defer func() { err = errors.Join(err, c.Close()) }()
	for {
		if ctx.Err() != nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case reason := <-c.closed:
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("consumer channel closed: %v", reason)
		case delivery, ok := <-c.deliveries:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}
				return errors.New("consumer delivery stream closed unexpectedly")
			}
			if err := handler(ctx, delivery); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}
		}
	}
}

func (c *Consumer) IsClosed() bool { return c.conn.IsClosed() || c.channel.IsClosed() }

func (c *Consumer) Close() error { return closeChannel(c.channel, c.conn) }
