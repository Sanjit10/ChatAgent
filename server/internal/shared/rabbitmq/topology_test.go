package rabbitmq

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

type exchangeDeclaration struct {
	name       string
	kind       string
	durable    bool
	autoDelete bool
	internal   bool
	noWait     bool
	args       amqp.Table
}

type queueDeclaration struct {
	name       string
	durable    bool
	autoDelete bool
	exclusive  bool
	noWait     bool
	args       amqp.Table
}

type bindingDeclaration struct {
	queue    string
	key      string
	exchange string
	noWait   bool
	args     amqp.Table
}

type recordingTopologyChannel struct {
	exchanges       []exchangeDeclaration
	queues          []queueDeclaration
	bindings        []bindingDeclaration
	exchangeErrors  map[string]error
	queueErrors     map[string]error
	bindingErrors   map[string]error
	generatedQueues int
}

func (channel *recordingTopologyChannel) ExchangeDeclare(
	name, kind string,
	durable, autoDelete, internal, noWait bool,
	args amqp.Table,
) error {
	channel.exchanges = append(channel.exchanges, exchangeDeclaration{
		name: name, kind: kind, durable: durable, autoDelete: autoDelete,
		internal: internal, noWait: noWait, args: args,
	})
	return channel.exchangeErrors[name]
}

func (channel *recordingTopologyChannel) QueueDeclare(
	name string,
	durable, autoDelete, exclusive, noWait bool,
	args amqp.Table,
) (amqp.Queue, error) {
	channel.queues = append(channel.queues, queueDeclaration{
		name: name, durable: durable, autoDelete: autoDelete,
		exclusive: exclusive, noWait: noWait, args: args,
	})
	if err := channel.queueErrors[name]; err != nil {
		return amqp.Queue{}, err
	}
	if name == "" {
		channel.generatedQueues++
		name = fmt.Sprintf("amq.gen-test-%d", channel.generatedQueues)
	}
	return amqp.Queue{Name: name}, nil
}

func (channel *recordingTopologyChannel) QueueBind(
	name, key, exchange string,
	noWait bool,
	args amqp.Table,
) error {
	channel.bindings = append(channel.bindings, bindingDeclaration{
		queue: name, key: key, exchange: exchange, noWait: noWait, args: args,
	})
	return channel.bindingErrors[name]
}

func TestDeclareStaticTopologyUsesRoleSpecificProperties(t *testing.T) {
	channel := &recordingTopologyChannel{}

	if err := declareStaticTopology(channel); err != nil {
		t.Fatalf("declare static topology: %v", err)
	}

	wantExchanges := []exchangeDeclaration{
		{name: DeadLetterExchangeName, kind: "topic", durable: true},
		{name: MessageCommandsExchangeName, kind: "direct", durable: true},
		{name: MessageEventsExchangeName, kind: "topic", durable: true},
	}
	if !reflect.DeepEqual(channel.exchanges, wantExchanges) {
		t.Fatalf("exchange declarations mismatch\n got: %#v\nwant: %#v", channel.exchanges, wantExchanges)
	}

	wantQueues := []queueDeclaration{
		{name: DeadLetterQueueName, durable: true},
		{
			name:    PersistMessageQueueName,
			durable: true,
			args:    amqp.Table{"x-dead-letter-exchange": DeadLetterExchangeName},
		},
		{
			name:    DeliveryReceiptQueueName,
			durable: true,
			args:    amqp.Table{"x-dead-letter-exchange": DeadLetterExchangeName},
		},
	}
	if !reflect.DeepEqual(channel.queues, wantQueues) {
		t.Fatalf("queue declarations mismatch\n got: %#v\nwant: %#v", channel.queues, wantQueues)
	}

	wantBindings := []bindingDeclaration{
		{queue: DeadLetterQueueName, key: DeadLetterBindingKey, exchange: DeadLetterExchangeName},
		{queue: PersistMessageQueueName, key: SubmitMessageRoutingKey, exchange: MessageCommandsExchangeName},
		{queue: DeliveryReceiptQueueName, key: DeliveryReceiptRoutingKey, exchange: MessageCommandsExchangeName},
	}
	if !reflect.DeepEqual(channel.bindings, wantBindings) {
		t.Fatalf("binding declarations mismatch\n got: %#v\nwant: %#v", channel.bindings, wantBindings)
	}
}

func TestDeclareGatewayMessageQueueIsConnectionOwned(t *testing.T) {
	channel := &recordingTopologyChannel{}

	first, err := declareGatewayMessageQueue(channel)
	if err != nil {
		t.Fatalf("declare first gateway queue: %v", err)
	}
	second, err := declareGatewayMessageQueue(channel)
	if err != nil {
		t.Fatalf("declare second gateway queue: %v", err)
	}

	if first.Name == second.Name {
		t.Fatalf("gateway queue names must be distinct; both were %q", first.Name)
	}
	for _, declaration := range channel.queues {
		if declaration.name != "" {
			t.Errorf("gateway queue requested name %q; want RabbitMQ-generated name", declaration.name)
		}
		if declaration.durable || !declaration.autoDelete || !declaration.exclusive {
			t.Errorf("gateway queue properties = durable:%t auto-delete:%t exclusive:%t; want false, true, true",
				declaration.durable, declaration.autoDelete, declaration.exclusive)
		}
	}
	for _, binding := range channel.bindings {
		if binding.exchange != MessageEventsExchangeName || binding.key != MessagePersistedRoutingKey {
			t.Errorf("gateway binding = exchange:%q key:%q; want exchange:%q key:%q",
				binding.exchange, binding.key, MessageEventsExchangeName, MessagePersistedRoutingKey)
		}
	}
}

func TestDeclareStaticTopologyReportsIncompatibleResource(t *testing.T) {
	brokerReason := "PRECONDITION_FAILED - inequivalent arg 'durable'"
	channel := &recordingTopologyChannel{
		queueErrors: map[string]error{
			PersistMessageQueueName: errors.New(brokerReason),
		},
	}

	err := declareStaticTopology(channel)
	if err == nil {
		t.Fatal("declare static topology succeeded; want incompatible-resource error")
	}
	if !strings.Contains(err.Error(), PersistMessageQueueName) {
		t.Errorf("error %q does not name resource %q", err, PersistMessageQueueName)
	}
	if !strings.Contains(err.Error(), brokerReason) {
		t.Errorf("error %q does not preserve broker reason %q", err, brokerReason)
	}
}
