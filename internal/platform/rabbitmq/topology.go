package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

func DeclareStaticTopology(conn *amqp.Connection) error {
	channel, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("create rabbitmq topology channel: %w", err)
	}
	defer func() {
		_ = channel.Close()
	}()

	if err := declareDeadLetterTopology(channel); err != nil {
		return err
	}

	if err := declareMessageDirectTopology(channel); err != nil {
		return err
	}

	if err := declareMessageFanoutExchange(channel); err != nil {
		return err
	}

	return nil
}

func declareDeadLetterTopology(channel *amqp.Channel) error {
	if err := channel.ExchangeDeclare(
		DeadLetterExchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare dead letter exchange %q: %w", DeadLetterExchangeName, err)
	}

	durable := true
	exclusive := false
	queue, err := channel.QueueDeclare(
		DeadLetterQueueName,
		durable,
		!durable,
		exclusive,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("declare queue %q: %w", DeadLetterQueueName, err)
	}
	if err := channel.QueueBind(queue.Name, DeadLetterBindingKey, DeadLetterExchangeName, false, nil); err != nil {
		return fmt.Errorf("bind queue %q to exchange %q: %w", queue.Name, DeadLetterExchangeName, err)
	}
	return nil
}

func declareMessageDirectTopology(channel *amqp.Channel) error {
	if err := channel.ExchangeDeclare(
		MessageDirectExchangeName,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare message direct exchange %q: %w", MessageDirectExchangeName, err)
	}
	_, err := DeclareAndBind(
		channel,
		MessageDirectExchangeName,
		MessageDirectQueueName,
		MessageDirectBindingKey,
		QueueTypeDurable,
	)
	if err != nil {
		return fmt.Errorf("bind message direct queue %q: %w", MessageDirectQueueName, err)
	}

	return nil
}

func declareMessageFanoutExchange(channel *amqp.Channel) error {
	if err := channel.ExchangeDeclare(
		MessageTopicExchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare message fanout exchange %q: %w", MessageTopicExchangeName, err)
	}
	return nil
}
