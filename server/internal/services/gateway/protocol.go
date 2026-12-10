package gateway

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// Event is the client WebSocket protocol envelope, not a broker envelope.
type Event struct {
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	messageID int32
}

const (
	EventSubscribeChannel  = "subscribe_channel"
	EventChannelSubscribed = "channel_subscribed"
	EventSendMessage       = "send_message"
	EventMessageAccepted   = "message_accepted"
	EventNewMessage        = "new_message"
	EventError             = "error"
)

type SubscribeChannelInput struct {
	ChannelID uuid.UUID `json:"channel_id"`
}

type ChannelSubscribedEvent struct {
	ChannelID uuid.UUID `json:"channel_id"`
}

type SendMessageInput struct {
	Message string `json:"message"`
}

type MessageAcceptedEvent struct {
	EventID uuid.UUID `json:"event_id"`
}

type ErrorEvent struct {
	Code    string     `json:"code"`
	Message string     `json:"message"`
	EventID *uuid.UUID `json:"event_id,omitempty"`
}

type ClientError struct {
	public ErrorEvent
	cause  error
}

func (e *ClientError) Error() string {
	return fmt.Sprintf("%s: %v", e.public.Code, e.cause)
}

func (e *ClientError) Public() ErrorEvent {
	return e.public
}

func InvalidInput(code, text string, err error) error {
	return &ClientError{
		public: ErrorEvent{Code: code, Message: text},
		cause:  err,
	}
}

func NewEvent(kind string, payload any) (Event, error) {
	body, err := json.Marshal(payload)
	return Event{Type: kind, Payload: body}, err
}
