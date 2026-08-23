package delivery

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	"github.com/Sanjit10/ChatServer/internal/store"
	"github.com/google/uuid"
)

func parsePayload(event Event) (SendMessageEvent, error) {
	var msg SendMessageEvent
	return msg, json.Unmarshal(event.Payload, &msg)
}

func (eventManager *EventManager) PersistMessage(msg SendMessageEvent) error {
	// Get the user : MessageSender
	userID, err := uuid.Parse(msg.From)
	if err != nil {
		return err
	}
	user, err := eventManager.database.GetUserByID(eventManager.ctx, userID)
	if err != nil {
		return err
	}

	// Get the channel From which Message was sent
	channelID, err := uuid.Parse(msg.ChannelID)
	if err != nil {
		return err
	}
	channel, err := eventManager.database.GetChannelByID(eventManager.ctx, channelID)
	if err != nil {
		return err
	}

	// Persist the message
	message, err := eventManager.database.CreateMessage(eventManager.ctx, store.CreateMessageParams{
		ChannelID: channel.ChannelID,
		UserID:    uuid.NullUUID{UUID: user.UserID, Valid: true},
		Content:   msg.Message,
	})
	if err != nil {
		return err
	}

	// Get other members of the channel
	channelMemebers, err := eventManager.database.GetChannelMembers(eventManager.ctx, channel.ChannelID)
	if err != nil {
		return err
	}
	for _, member := range channelMemebers {
		_, err := eventManager.database.CreateUndeliveredMessage(
			eventManager.ctx,
			store.CreateUndeliveredMessageParams{
				MessageID: message.MessageID,
				UserID:    member.UserID,
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (eventManager *EventManager) FanOutMessage(msg SendMessageEvent) error {
	ch, err := eventManager.amqpConn.Channel()
	if err != nil {
		return fmt.Errorf("Couldn't bind a channel to conneciton.Details\n%w", err)
	}
	defer ch.Close()

	err = rabbitmq.PublishJSONWithContext(
		eventManager.ctx,
		ch,
		rabbitmq.MessageTopicExchangeName,
		rabbitmq.MessageTopicBindingKey,
		msg,
	)
	if err != nil {
		return fmt.Errorf("Couldn,t publish message via messageQueue.Details\n%w", err)
	}
	return nil
}

func (eventManager *EventManager) SendMessageEventHandler(event Event) rabbitmq.AckType {
	msg, err := parsePayload(event)
	if err != nil {
		return rabbitmq.NackDiscard
	}
	err = eventManager.PersistMessage(msg)
	if err != nil {
		return rabbitmq.NackDiscard
	}
	go func() {
		if err := eventManager.FanOutMessage(msg); err != nil {
			log.Printf("fanout failed: %v", err)
		}
	}()

	return rabbitmq.Ack
}
