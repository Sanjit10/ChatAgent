package gateway

import (
	"context"
	"errors"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/google/uuid"
)

var ErrEventNotSupported = errors.New("unsupported event type")

type SubmissionPublisher interface {
	Publish(ctx context.Context, msg events.SubmitMessage) error
}

type Service struct {
	hub       *Hub
	publisher SubmissionPublisher
}

func NewService(hub *Hub, publisher SubmissionPublisher) *Service {
	return &Service{
		hub:       hub,
		publisher: publisher,
	}
}

func (s *Service) HandleEvent(ctx context.Context, session *Session, event Event) error {
	switch event.Type {
	case EventSubscribeChannel:
		return s.handleSubscribeChannel(session, event)
	case EventSendMessage:
		return s.handleSendMessage(ctx, session, event)
	default:
		return ErrEventNotSupported
	}
}

func (s *Service) handleSubscribeChannel(session *Session, event Event) error {
	var input SubscribeChannelInput
	if err := events.DecodeJSON(event.Payload, &input); err != nil {
		return InvalidInput("invalid_channel", "subscribe_channel requires a channel_id", err)
	}
	if input.ChannelID == uuid.Nil {
		return InvalidInput("invalid_channel", "channel_id must be a valid UUID", errors.New("nil channel_id"))
	}

	s.hub.SetChannel(session, input.ChannelID)
	subscribed, err := NewEvent(EventChannelSubscribed, ChannelSubscribedEvent(input))
	if err != nil {
		return err
	}
	if !session.Enqueue(subscribed) {
		session.Stop()
	}
	return nil
}

func (s *Service) handleSendMessage(ctx context.Context, session *Session, event Event) error {
	var input SendMessageInput
	if err := events.DecodeJSON(event.Payload, &input); err != nil {
		return InvalidInput("invalid_message", "send_message accepts message content only", err)
	}
	if err := events.ValidateContent(input.Message); err != nil {
		return InvalidInput("invalid_message", err.Error(), err)
	}

	channelID := s.hub.ChannelOf(session)
	if channelID == uuid.Nil {
		return InvalidInput("channel_required", "join and subscribe to a channel before sending", errors.New("no subscribed channel"))
	}

	submitted := events.SubmitMessage{
		EventID:   uuid.New(),
		SenderID:  session.UserID(),
		ChannelID: channelID,
		Content:   input.Message,
	}
	publishCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := s.publisher.Publish(publishCtx, submitted); err != nil {
		return &ClientError{
			public: ErrorEvent{
				Code:    "message_not_accepted",
				Message: "message acceptance could not be confirmed",
				EventID: &submitted.EventID,
			},
			cause: err,
		}
	}

	accepted, err := NewEvent(EventMessageAccepted, MessageAcceptedEvent{EventID: submitted.EventID})
	if err != nil {
		return err
	}
	if !session.Enqueue(accepted) {
		session.Stop()
	}
	return nil
}

func (s *Service) HandleFanout(_ context.Context, persisted events.MessagePersisted) error {
	outgoing, err := NewEvent(EventNewMessage, persisted)
	if err != nil {
		return err
	}
	outgoing.messageID = persisted.MessageID
	s.hub.Broadcast(persisted.ChannelID, outgoing)
	return nil
}
