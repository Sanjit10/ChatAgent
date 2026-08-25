package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

func DeclareAndBind(
	channel *amqp.Channel,
	exchange,
	queueName,
	key string,
	queueType SimpleQueueType,
) (amqp.Queue, error) {

	durable := queueType == QueueTypeDurable
	queue, err := channel.QueueDeclare(
		queueName,
		durable,
		!durable,
		!durable,
		false,
		amqp.Table{
			"x-dead-letter-exchange": DeadLetterExchangeName,
		},
	)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("declare queue %q: %w", queueName, err)
	}
	if err := channel.QueueBind(queue.Name, key, exchange, false, nil); err != nil {
		return amqp.Queue{}, fmt.Errorf("bind queue %q to exchange %q: %w", queue.Name, exchange, err)
	}

	return queue, nil
}

func DeclareAndBindTransient(
	channel *amqp.Channel,
	exchange,
	key string,
) (amqp.Queue, error) {
	return DeclareAndBind(
		channel,
		exchange,
		"",
		key,
		QueueTypeTransient,
	)
}
