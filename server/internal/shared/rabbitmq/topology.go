package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type topologyChannel interface {
	ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error)
	QueueBind(name, key, exchange string, noWait bool, args amqp.Table) error
}

// DeclareStaticTopology verifies the shared topology required by every
// RabbitMQ-using process. RabbitMQ rejects declarations that conflict with an
// existing resource, so a process cannot start against incompatible topology.
func DeclareStaticTopology(conn *amqp.Connection) error {
	channel, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("create rabbitmq topology channel: %w", err)
	}
	defer func() {
		_ = channel.Close()
	}()

	return declareStaticTopology(channel)
}

func declareStaticTopology(channel topologyChannel) error {
	if err := declareDeadLetterTopology(channel); err != nil {
		return err
	}
	if err := declareMessageCommandTopology(channel); err != nil {
		return err
	}
	if err := declareMessageEventExchange(channel); err != nil {
		return err
	}
	return nil
}

func declareDeadLetterTopology(channel topologyChannel) error {
	if err := channel.ExchangeDeclare(
		DeadLetterExchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare dead-letter exchange %q: %w", DeadLetterExchangeName, err)
	}

	queue, err := channel.QueueDeclare(
		DeadLetterQueueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare dead-letter queue %q: %w", DeadLetterQueueName, err)
	}
	if err := channel.QueueBind(queue.Name, DeadLetterBindingKey, DeadLetterExchangeName, false, nil); err != nil {
		return fmt.Errorf("bind dead-letter queue %q to exchange %q: %w", queue.Name, DeadLetterExchangeName, err)
	}
	return nil
}

func declareMessageCommandTopology(channel topologyChannel) error {
	if err := channel.ExchangeDeclare(
		MessageCommandsExchangeName,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare message-command exchange %q: %w", MessageCommandsExchangeName, err)
	}

	if err := declareCommandQueue(channel, PersistMessageQueueName, SubmitMessageRoutingKey); err != nil {
		return err
	}
	return declareCommandQueue(channel, DeliveryReceiptQueueName, DeliveryReceiptRoutingKey)
}

func declareCommandQueue(channel topologyChannel, name, key string) error {
	queue, err := channel.QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		amqp.Table{"x-dead-letter-exchange": DeadLetterExchangeName},
	)
	if err != nil {
		return fmt.Errorf("declare command queue %q: %w", name, err)
	}
	if err := channel.QueueBind(queue.Name, key, MessageCommandsExchangeName, false, nil); err != nil {
		return fmt.Errorf("bind command queue %q to exchange %q: %w", queue.Name, MessageCommandsExchangeName, err)
	}
	return nil
}

func declareMessageEventExchange(channel topologyChannel) error {
	if err := channel.ExchangeDeclare(
		MessageEventsExchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare message-event exchange %q: %w", MessageEventsExchangeName, err)
	}
	return nil
}

// DeclareGatewayMessageQueue creates the queue owned by one gateway instance.
// RabbitMQ generates its name, and removes it when the owning connection closes.
func DeclareGatewayMessageQueue(channel *amqp.Channel) (amqp.Queue, error) {
	return declareGatewayMessageQueue(channel)
}

func declareGatewayMessageQueue(channel topologyChannel) (amqp.Queue, error) {
	queue, err := channel.QueueDeclare(
		"",
		false,
		true,
		true,
		false,
		nil,
	)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("declare gateway message-event queue: %w", err)
	}
	if err := channel.QueueBind(
		queue.Name,
		MessagePersistedRoutingKey,
		MessageEventsExchangeName,
		false,
		nil,
	); err != nil {
		return amqp.Queue{}, fmt.Errorf(
			"bind gateway queue %q to exchange %q: %w",
			queue.Name,
			MessageEventsExchangeName,
			err,
		)
	}
	return queue, nil
}
