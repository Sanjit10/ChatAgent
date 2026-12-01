package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Sanjit10/ChatServer/internal/message"
	"github.com/Sanjit10/ChatServer/internal/store"
	"github.com/google/uuid"
)

// Event is the browser protocol, not a broker envelope.
type Event struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type EventHandler func(Event, *Client) error

const (
	EventSendMessage     = "send_message"
	EventNewMessage      = "new_message"
	EventChangeRoom      = "change_room"
	EventRoomChanged     = "room_changed"
	EventMessageAccepted = "message_accepted"
	EventError           = "error"
)

type SendMessageInput struct {
	Message string `json:"message"`
}

type ChangeRoomEvent struct {
	Name string `json:"name"`
}

type RoomChangedEvent struct {
	ChannelID uuid.UUID `json:"channel_id"`
	Name      string    `json:"name"`
}

type MessageAcceptedEvent struct {
	EventID uuid.UUID `json:"event_id"`
}

type ErrorEvent struct {
	Code    string     `json:"code"`
	Message string     `json:"message"`
	EventID *uuid.UUID `json:"event_id,omitempty"`
}

type browserError struct {
	public ErrorEvent
	cause  error
}

func (e *browserError) Error() string { return fmt.Sprintf("%s: %v", e.public.Code, e.cause) }

func invalidInput(code, text string, err error) error {
	return &browserError{public: ErrorEvent{Code: code, Message: text}, cause: err}
}

func newEvent(kind string, payload any) (Event, error) {
	body, err := json.Marshal(payload)
	return Event{Type: kind, Payload: body}, err
}

func SendMessageHandler(event Event, c *Client) error {
	var input SendMessageInput
	if err := message.DecodeJSON(event.Payload, &input); err != nil {
		return invalidInput("invalid_message", "send_message accepts message content only", err)
	}
	if err := message.ValidateContent(input.Message); err != nil {
		return invalidInput("invalid_message", err.Error(), err)
	}
	c.manager.RLock()
	channelID := c.channelID
	c.manager.RUnlock()
	if channelID == uuid.Nil {
		return invalidInput("channel_required", "join a channel before sending", errors.New("no resolved channel"))
	}
	submitted := message.SubmitMessage{
		EventID: uuid.New(), SenderID: c.userID, ChannelID: channelID, Content: input.Message,
	}
	ctx, cancel := context.WithTimeout(c.manager.ctx, 5*time.Second)
	defer cancel()
	if err := c.manager.publisher.Publish(ctx, submitted); err != nil {
		return &browserError{
			public: ErrorEvent{Code: "message_not_accepted", Message: "message acceptance could not be confirmed", EventID: &submitted.EventID},
			cause:  err,
		}
	}
	accepted, err := newEvent(EventMessageAccepted, MessageAcceptedEvent{EventID: submitted.EventID})
	if err != nil {
		return err
	}
	if !c.enqueue(accepted) {
		c.stop()
	}
	return nil
}

func ChatRoomHandler(event Event, c *Client) error {
	var input ChangeRoomEvent
	if err := message.DecodeJSON(event.Payload, &input); err != nil {
		return invalidInput("invalid_channel", "change_room requires a channel name", err)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return invalidInput("invalid_channel", "channel name cannot be empty", errors.New("empty channel name"))
	}
	ctx, cancel := context.WithTimeout(c.manager.ctx, 5*time.Second)
	defer cancel()
	channel, err := c.manager.dbQ.GetOrCreateChannel(ctx, name)
	if err != nil {
		return invalidInput("channel_join_failed", "could not join channel", err)
	}
	if _, err := c.manager.dbQ.UpsertChannelMembership(ctx, store.UpsertChannelMembershipParams{
		ChannelID: channel.ChannelID, UserID: c.userID,
	}); err != nil {
		return invalidInput("channel_join_failed", "could not join channel", err)
	}
	c.manager.Lock()
	c.channelID, c.channelName = channel.ChannelID, channel.ChannelName
	c.manager.Unlock()
	changed, err := newEvent(EventRoomChanged, RoomChangedEvent{ChannelID: channel.ChannelID, Name: channel.ChannelName})
	if err != nil {
		return err
	}
	if !c.enqueue(changed) {
		c.stop()
	}
	return nil
}
