package rabbitmq

import "github.com/Sanjit10/ChatAgent/server/internal/shared/events"

const (
	DeadLetterExchangeName = "chat.message.dead_letters"
	DeadLetterQueueName    = "operations.chat_message_dead_letters"
	DeadLetterBindingKey   = "#"

	MessageCommandsExchangeName = "chat.message.commands"
	PersistMessageQueueName     = "message_delivery.persist_message"
	SubmitMessageRoutingKey     = events.SubmitType
	DeliveryReceiptQueueName    = "message_delivery.confirm_delivery"
	DeliveryReceiptRoutingKey   = events.DeliveredType

	MessageEventsExchangeName  = "chat.message.events"
	MessagePersistedRoutingKey = events.PersistedType
)
