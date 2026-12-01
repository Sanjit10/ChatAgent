//go:build integration

package rabbitmq

import (
	"errors"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/testsupport"
	amqp "github.com/rabbitmq/amqp091-go"
)

func TestTopologyAgainstRabbitMQ(t *testing.T) {
	connectionURL := testsupport.RabbitMQ(t)
	firstConnection := connectTestRabbitMQ(t, connectionURL)
	secondConnection := connectTestRabbitMQ(t, connectionURL)

	inspectionChannel, err := firstConnection.Channel()
	if err != nil {
		t.Fatalf("open topology inspection channel: %v", err)
	}

	assertExchange := func(name, kind string) {
		t.Helper()
		if err := inspectionChannel.ExchangeDeclarePassive(name, kind, true, false, false, false, nil); err != nil {
			t.Fatalf("verify exchange %q: %v", name, err)
		}
	}
	assertExchange(DeadLetterExchangeName, "topic")
	assertExchange(MessageCommandsExchangeName, "direct")
	assertExchange(MessageEventsExchangeName, "topic")

	if _, err := inspectionChannel.QueueDeclarePassive(
		DeadLetterQueueName,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		t.Fatalf("verify dead-letter queue %q: %v", DeadLetterQueueName, err)
	}
	if _, err := inspectionChannel.QueueDeclarePassive(
		PersistMessageQueueName,
		true,
		false,
		false,
		false,
		amqp.Table{"x-dead-letter-exchange": DeadLetterExchangeName},
	); err != nil {
		t.Fatalf("verify persistence queue %q: %v", PersistMessageQueueName, err)
	}

	firstChannel, err := firstConnection.Channel()
	if err != nil {
		t.Fatalf("open first gateway channel: %v", err)
	}
	firstQueue, err := DeclareGatewayMessageQueue(firstChannel)
	if err != nil {
		t.Fatalf("declare first gateway queue: %v", err)
	}

	secondChannel, err := secondConnection.Channel()
	if err != nil {
		t.Fatalf("open second gateway channel: %v", err)
	}
	secondQueue, err := DeclareGatewayMessageQueue(secondChannel)
	if err != nil {
		t.Fatalf("declare second gateway queue: %v", err)
	}

	if firstQueue.Name == "" || secondQueue.Name == "" {
		t.Fatal("RabbitMQ did not generate gateway queue names")
	}
	if firstQueue.Name == secondQueue.Name {
		t.Fatalf("gateway connections share queue %q; want distinct queues", firstQueue.Name)
	}

	if err := firstConnection.CloseDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("close first gateway connection: %v", err)
	}
	assertQueueDeleted(t, secondConnection, firstQueue.Name)
}

func connectTestRabbitMQ(t *testing.T, connectionURL string) *amqp.Connection {
	t.Helper()
	connection, err := NewConnection(connectionURL)
	if err != nil {
		t.Fatalf("connect and verify topology: %v", err)
	}
	// Closing a connection also closes its channels and deletes its exclusive queues.
	t.Cleanup(func() {
		if !connection.IsClosed() {
			if err := connection.CloseDeadline(time.Now().Add(5 * time.Second)); err != nil {
				t.Errorf("close test connection: %v", err)
			}
		}
	})
	return connection
}

func assertQueueDeleted(t *testing.T, connection *amqp.Connection, queueName string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		channel, err := connection.Channel()
		if err != nil {
			t.Fatalf("open queue inspection channel: %v", err)
		}
		_, err = channel.QueueDeclarePassive(queueName, false, true, true, false, nil)
		if !channel.IsClosed() {
			if closeErr := channel.Close(); closeErr != nil {
				t.Fatalf("close queue inspection channel: %v", closeErr)
			}
		}
		var brokerError *amqp.Error
		if errors.As(err, &brokerError) && brokerError.Code == amqp.NotFound {
			return
		}
		if err != nil && (brokerError == nil || brokerError.Code != amqp.ResourceLocked) {
			t.Fatalf("inspect gateway queue %q after owner disconnected: %v", queueName, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("gateway queue %q still exists after its owner disconnected", queueName)
}
