package rabbitmq

const (
	DeadLetterExchangeName = "message_dlx"
	DeadLetterQueueName    = "message_dlq"
	DeadLetterBindingKey   = "#"

	MessageFanoutExchangeName = "messages"
	MessageFanoutQueueName    = "messages_queue"
	MessageFanoutBindingKey   = "messages.*"

	MessageDirectExchangeName = "client_messages"
	MessageDirectQueueName    = "client_messages_queue"
	MessageDirectBindingKey   = "client_message"
	MessageDirectRoutingKey   = MessageDirectBindingKey
)
