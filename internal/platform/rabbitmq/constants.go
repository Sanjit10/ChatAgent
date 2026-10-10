package rabbitmq

import "github.com/Sanjit10/ChatServer/internal/message"

const (
	DeadLetterExchangeName = "chat.message.dead_letters"
	DeadLetterQueueName    = "operations.chat_message_dead_letters"
	DeadLetterBindingKey   = "#"

	MessageCommandsExchangeName = "chat.message.commands"
	PersistMessageQueueName     = "message_delivery.persist_message"
	SubmitMessageRoutingKey     = message.SubmitType

	MessageEventsExchangeName  = "chat.message.events"
	MessagePersistedRoutingKey = message.PersistedType
)
