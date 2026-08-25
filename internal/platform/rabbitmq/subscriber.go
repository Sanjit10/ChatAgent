package rabbitmq

import (
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Subscribe[T any](
	conn *amqp.Connection,
	exchange,
	queueName,
	key string,
	queueType SimpleQueueType,
	handler func(T) AckType,
) error {
	channel, err := conn.Channel()
	if err != nil {
		return err
	}
	queue, err := DeclareAndBind(channel, exchange, queueName, key, queueType)
	if err != nil {
		return err
	}

	deliveries, err := channel.Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		_ = channel.Close()
		return fmt.Errorf("consume queue %q: %w", queue.Name, err)
	}

	go func() {
		for d := range deliveries {
			var msg T
			if err := json.Unmarshal(d.Body, &msg); err != nil {
				log.Printf("failed to unmarshal rabbitmq message: %v", err)
				_ = d.Nack(false, false)
				continue
			}

			switch handler(msg) {
			case Ack:
				_ = d.Ack(false)
			case NackDiscard:
				_ = d.Nack(false, false)
			case NackRequeue:
				_ = d.Nack(false, true)
			}
		}
	}()

	return nil
}
