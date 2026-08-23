package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

func DeclareAndBind(
	conn *amqp.Connection,
	exchange,
	queueName,
	key string,
	queueType SimpleQueueType,
	exclusive bool,
) (*amqp.Channel, amqp.Queue, error) {
	channel, err := conn.Channel()
	if err != nil {
		return nil, amqp.Queue{}, err
	}

	durable := queueType == QueueTypeDurable
	queue, err := channel.QueueDeclare(
		queueName,
		durable,
		!durable,
		exclusive,
		false,
		amqp.Table{
			"x-dead-letter-exchange": DeadLetterExchangeName,
		},
	)
	if err != nil {
		_ = channel.Close()
		return nil, amqp.Queue{}, fmt.Errorf("declare queue %q: %w", queueName, err)
	}

	if err := channel.QueueBind(queue.Name, key, exchange, false, nil); err != nil {
		_ = channel.Close()
		return nil, amqp.Queue{}, fmt.Errorf("bind queue %q to exchange %q: %w", queue.Name, exchange, err)
	}

	return channel, queue, nil
}
