package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

func DeclareTopology(conn *amqp.Connection) error {
	channel, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("create rabbitmq topology channel: %w", err)
	}
	defer channel.Close()

	if err := declareDeadLetterTopology(channel); err != nil {
		return err
	}

	if err := declareMessageTopicTopology(channel); err != nil {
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

	if _, err := channel.QueueDeclare(
		DeadLetterQueueName,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare dead letter queue %q: %w", DeadLetterQueueName, err)
	}

	if err := channel.QueueBind(
		DeadLetterQueueName,
		DeadLetterRoutingKey,
		DeadLetterExchangeName,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("bind dead letter queue %q: %w", DeadLetterQueueName, err)
	}

	return nil
}

func declareMessageTopicTopology(channel *amqp.Channel) error {
	if err := channel.ExchangeDeclare(
		MessageTopicExchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare message topic exchange %q: %w", MessageTopicExchangeName, err)
	}

	if _, err := channel.QueueDeclare(
		MessageTopicQueueName,
		true,
		false,
		false,
		false,
		amqp.Table{
			"x-dead-letter-exchange": DeadLetterExchangeName,
		},
	); err != nil {
		return fmt.Errorf("declare message topic queue %q: %w", MessageTopicQueueName, err)
	}

	if err := channel.QueueBind(
		MessageTopicQueueName,
		MessageTopicBindingKey,
		MessageTopicExchangeName,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("bind message topic queue %q: %w", MessageTopicQueueName, err)
	}

	return nil
}
