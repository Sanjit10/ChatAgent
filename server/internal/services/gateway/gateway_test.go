package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/google/uuid"
)

type stubPublisher struct {
	published []events.SubmitMessage
	err       error
}

func (p *stubPublisher) Publish(_ context.Context, msg events.SubmitMessage) error {
	if p.err != nil {
		return p.err
	}
	p.published = append(p.published, msg)
	return nil
}

func TestSubscribeChannelValidatesAndPreservesPreviousOnFailure(t *testing.T) {
	hub := NewHub()
	svc := NewService(hub, &stubPublisher{})
	session := NewSession(nil, hub, svc, uuid.New())
	if !hub.Register(session) {
		t.Fatal("failed to register session")
	}

	firstChannel := uuid.New()
	payload, err := json.Marshal(SubscribeChannelInput{ChannelID: firstChannel})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.HandleEvent(t.Context(), session, Event{Type: EventSubscribeChannel, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	if got := hub.ChannelOf(session); got != firstChannel {
		t.Fatalf("channel = %s; want %s", got, firstChannel)
	}
	if got := <-session.egress; got.Type != EventChannelSubscribed {
		t.Fatalf("event = %s; want %s", got.Type, EventChannelSubscribed)
	}

	for _, badPayload := range []string{
		`{"channel_id":"00000000-0000-0000-0000-000000000000"}`,
		`{"channel_id":"not-a-uuid"}`,
		`{"channel_id":"` + uuid.NewString() + `","extra":"nope"}`,
	} {
		if err := svc.HandleEvent(t.Context(), session, Event{Type: EventSubscribeChannel, Payload: []byte(badPayload)}); err == nil {
			t.Fatalf("accepted invalid subscribe payload: %s", badPayload)
		}
		if got := hub.ChannelOf(session); got != firstChannel {
			t.Fatalf("invalid subscribe changed previous channel: %s", got)
		}
	}
}

func TestSendingRejectsUnsubscribedAndUntrustedBrowserFields(t *testing.T) {
	for name, payload := range map[string]string{
		"unjoined": `{"message":"hello"}`,
		"sender":   `{"message":"hello","sender_id":"spoofed"}`,
		"old from": `{"message":"hello","from":"spoofed"}`,
		"channel":  `{"message":"hello","channel_id":"spoofed"}`,
		"sent":     `{"message":"hello","sent_at":"2026-10-10"}`,
		"empty":    `{"message":" "}`,
		"oversize": `{"message":"` + strings.Repeat("x", events.MaxContentBytes+1) + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			hub := NewHub()
			pub := &stubPublisher{}
			svc := NewService(hub, pub)
			session := NewSession(nil, hub, svc, uuid.New())
			hub.Register(session)
			if name != "unjoined" {
				hub.SetChannel(session, uuid.New())
			}
			if err := svc.HandleEvent(t.Context(), session, Event{Type: EventSendMessage, Payload: []byte(payload)}); err == nil {
				t.Fatal("accepted input without subscribed state or structural validation")
			}
			if len(session.egress) != 0 || len(pub.published) != 0 {
				t.Fatal("invalid send emitted acceptance or published submission")
			}
		})
	}
}

func TestSendingPublishesTrustedMetadataAndHandlesPublisherError(t *testing.T) {
	hub := NewHub()
	pub := &stubPublisher{}
	svc := NewService(hub, pub)
	userID := uuid.New()
	channelID := uuid.New()
	session := NewSession(nil, hub, svc, userID)
	hub.Register(session)
	hub.SetChannel(session, channelID)

	if err := svc.HandleEvent(t.Context(), session, Event{
		Type:    EventSendMessage,
		Payload: []byte(`{"message":"hello world"}`),
	}); err != nil {
		t.Fatal(err)
	}
	if len(pub.published) != 1 {
		t.Fatalf("published = %d; want 1", len(pub.published))
	}
	msg := pub.published[0]
	if msg.EventID == uuid.Nil || msg.SenderID != userID || msg.ChannelID != channelID || msg.Content != "hello world" {
		t.Fatalf("unexpected submission: %#v", msg)
	}
	accepted := <-session.egress
	if accepted.Type != EventMessageAccepted {
		t.Fatalf("event = %s; want %s", accepted.Type, EventMessageAccepted)
	}

	pub.err = errors.New("broker unavailable")
	err := svc.HandleEvent(t.Context(), session, Event{
		Type:    EventSendMessage,
		Payload: []byte(`{"message":"fails"}`),
	})
	var clientErr *ClientError
	if !errors.As(err, &clientErr) || clientErr.Public().Code != "message_not_accepted" || clientErr.Public().EventID == nil {
		t.Fatalf("expected message_not_accepted client error, got: %v", err)
	}
}

func TestFanoutFiltersChannelsAndDisconnectsSlowClients(t *testing.T) {
	hub := NewHub()
	channelID := uuid.New()
	fast := NewSession(nil, hub, nil, uuid.New())
	slow := NewSession(nil, hub, nil, uuid.New())
	other := NewSession(nil, hub, nil, uuid.New())
	hub.Register(fast)
	hub.Register(slow)
	hub.Register(other)
	hub.SetChannel(fast, channelID)
	hub.SetChannel(slow, channelID)
	hub.SetChannel(other, uuid.New())

	for range ClientQueueCapacity {
		slow.egress <- Event{}
	}
	hub.Broadcast(channelID, Event{Type: EventNewMessage})
	if len(fast.egress) != 1 || len(other.egress) != 0 {
		t.Fatal("fan-out did not filter by the subscribed local channel")
	}
	select {
	case <-slow.Done():
	default:
		t.Fatal("full egress did not disconnect the slow client")
	}
	if hub.Count() != 2 {
		t.Fatalf("slow client remained registered; count=%d", hub.Count())
	}
}

func TestFanoutRoomStateAndRemovalAreRaceSafe(t *testing.T) {
	hub := NewHub()
	var work sync.WaitGroup
	for range 16 {
		work.Go(func() {
			session := NewSession(nil, hub, nil, uuid.New())
			hub.Register(session)
			for range 4 {
				channelID := uuid.New()
				hub.SetChannel(session, channelID)
				hub.Broadcast(channelID, Event{Type: EventNewMessage})
			}
			session.Stop()
		})
	}
	work.Wait()
	if hub.Count() != 0 {
		t.Fatalf("sessions remained after concurrent removal: %d", hub.Count())
	}
}
