package delivery

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	database "github.com/Sanjit10/ChatServer/internal/store"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	// EventSendMessage is the event name for new chat messages sent
	// EventNewMessage is a response to send_message
	// EventChangeRoom is event when switching rooms
	EventSendMessage = "send_message"
	EventNewMessage  = "new_message"
	EventChangeRoom  = "change_room"
)

// Event is the Messages sent over the websocket
// Used to differ between different actions
type Event struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// SendMessageEvent is the payload sent in the send_message event
type SendMessageEvent struct {
	Message   string `json:"message"`
	From      string `json:"from"`
	ChannelID string `json:"channel_id"`
}

// NewMessageEvent is returned when responding to send_message
type NewMessageEvent struct {
	SendMessageEvent
	Sent time.Time `json:"sent"`
}

// ChangeRoomEvent is returned when user chnages ChatRoom
type ChangeRoomEvent struct {
	Name string `json:"name"`
}

type EventManager struct {
	database      *database.Queries
	eventHandlers map[string]EventHandler
	ctx           context.Context
	amqpConn      *amqp.Connection
}

type EventHandler func(*EventManager, Event) rabbitmq.AckType

func setupEventHandlers() map[string]EventHandler {
	return map[string]EventHandler{
		EventSendMessage: (*EventManager).SendMessageEventHandler,
	}
}

func (eventManager *EventManager) eventRouteHandler(event Event) rabbitmq.AckType {
	if handler, ok := eventManager.eventHandlers[event.Type]; ok {
		return handler(eventManager, event)
	}
	return rabbitmq.NackDiscard
}
