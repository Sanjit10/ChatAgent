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

	if err := declareDeadLetterTopology(conn, channel); err != nil {
		return err
	}

	if err := declareMessageDirectTopology(conn, channel); err != nil {
		return err
	}

	if err := declareMessageFanoutExchange(channel); err != nil {
		return err
	}

	return nil
}

func declareDeadLetterTopology(conn *amqp.Connection, channel *amqp.Channel) error {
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
	_, _, err := DeclareAndBind(
		conn,
		DeadLetterExchangeName,
		DeadLetterQueueName,
		DeadLetterBindingKey,
		QueueTypeDurable,
		false,
	)
	if err != nil {
		return fmt.Errorf("bind dead letter queue %q: %w", DeadLetterQueueName, err)
	}
	return nil
}

func declareMessageDirectTopology(conn *amqp.Connection, channel *amqp.Channel) error {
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
	_, _, err := DeclareAndBind(
		conn,
		MessageDirectExchangeName,
		MessageDirectQueueName,
		MessageDirectBindingKey,
		QueueTypeDurable,
		false,
	)
	if err != nil {
		return fmt.Errorf("bind message direct queue %q: %w", MessageDirectQueueName, err)
	}

	return nil
}

func declareMessageFanoutExchange(channel *amqp.Channel) error {
	if err := channel.ExchangeDeclare(
		MessageFanoutExchangeName,
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("declare message fanout exchange %q: %w", MessageFanoutExchangeName, err)
	}
	return nil
}
