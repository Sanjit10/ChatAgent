package rabbitmq

const (
	ConnectionURLEnv = "RABBITMQ_CON_URL"

	DeadLetterExchangeName = "message_dlx"
	DeadLetterQueueName    = "message_dlq"
	DeadLetterRoutingKey   = "#"

	MessageTopicExchangeName = "messages"
	MessageTopicQueueName    = "messages_queue"
	MessageTopicBindingKey   = "messages.*"

	MessageDirectExchangeName = "client_messages"
	MessageDirectQueueName    = "client_messages_queue"
	MessageDirectBindingKey   = "client_message"
)
