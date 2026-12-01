package gateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Sanjit10/ChatServer/internal/store"
	"github.com/google/uuid"
)

type channelStore struct {
	channel    store.Channel
	membership store.UpsertChannelMembershipParams
	joinErr    error
}

func (s *channelStore) GetUserByID(context.Context, uuid.UUID) (store.User, error) {
	return store.User{}, nil
}
func (s *channelStore) GetOrCreateChannel(_ context.Context, name string) (store.Channel, error) {
	if s.channel.ChannelName != name {
		return store.Channel{}, errors.New("unexpected channel name")
	}
	return s.channel, nil
}
func (s *channelStore) UpsertChannelMembership(_ context.Context, params store.UpsertChannelMembershipParams) (store.ChannelMembership, error) {
	s.membership = params
	return store.ChannelMembership{}, s.joinErr
}

func testManager(t *testing.T, queries Store) *Manager {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	return &Manager{ctx: ctx, cancel: cancel, dbQ: queries, clients: make(ClientList)}
}

func TestRoomChangeUsesResolvedIdentityAndPreservesPreviousOnFailure(t *testing.T) {
	queries := &channelStore{channel: store.Channel{ChannelID: uuid.New(), ChannelName: "general"}}
	manager := testManager(t, queries)
	client := NewClient(nil, manager, store.User{UserID: uuid.New()})
	event := Event{Type: EventChangeRoom, Payload: []byte(`{"name":"general"}`)}
	if err := ChatRoomHandler(event, client); err != nil {
		t.Fatal(err)
	}
	if client.channelID != queries.channel.ChannelID || client.channelName != "general" {
		t.Fatal("connection did not store the resolved database channel")
	}
	if queries.membership.UserID != client.userID || queries.membership.ChannelID != client.channelID {
		t.Fatal("membership did not use trusted sender and resolved channel")
	}
	if got := <-client.egress; got.Type != EventRoomChanged {
		t.Fatalf("browser event = %s; want room_changed", got.Type)
	}
	queries.joinErr = errors.New("membership failed")
	queries.channel.ChannelID = uuid.New()
	previous := client.channelID
	if err := ChatRoomHandler(event, client); err == nil || client.channelID != previous {
		t.Fatal("failed room change replaced a valid previous channel")
	}
}

func TestSendingRejectsUnjoinedAndUntrustedBrowserFields(t *testing.T) {
	for name, payload := range map[string]string{
		"unjoined": `{"message":"hello"}`,
		"sender":   `{"message":"hello","sender_id":"spoofed"}`,
		"old from": `{"message":"hello","from":"spoofed"}`,
		"channel":  `{"message":"hello","channel_id":"spoofed"}`,
		"sent":     `{"message":"hello","sent_at":"2026-10-10"}`,
		"empty":    `{"message":" "}`,
		"oversize": `{"message":"` + strings.Repeat("x", 4097) + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := NewClient(nil, testManager(t, nil), store.User{UserID: uuid.New()})
			if name != "unjoined" {
				client.channelID = uuid.New()
			}
			if err := SendMessageHandler(Event{Type: EventSendMessage, Payload: []byte(payload)}, client); err == nil {
				t.Fatal("accepted input without trusted state or structural validation")
			}
			if len(client.egress) != 0 {
				t.Fatal("invalid send emitted acceptance or local delivery")
			}
		})
	}
}

func TestFanoutFiltersChannelsAndDisconnectsSlowClients(t *testing.T) {
	manager := testManager(t, nil)
	channelID := uuid.New()
	fast := NewClient(nil, manager, store.User{})
	slow := NewClient(nil, manager, store.User{})
	other := NewClient(nil, manager, store.User{})
	fast.channelID, slow.channelID, other.channelID = channelID, channelID, uuid.New()
	manager.clients[fast], manager.clients[slow], manager.clients[other] = true, true, true
	for range ClientQueueCapacity {
		slow.egress <- Event{}
	}
	manager.broadcast(channelID, Event{Type: EventNewMessage})
	if len(fast.egress) != 1 || len(other.egress) != 0 {
		t.Fatal("fan-out did not filter by the resolved local channel")
	}
	select {
	case <-slow.done:
	default:
		t.Fatal("full egress did not disconnect the slow client")
	}
	if manager.clients[slow] {
		t.Fatal("slow client remained registered")
	}
}

func TestFanoutRoomStateAndRemovalAreRaceSafe(t *testing.T) {
	manager := testManager(t, nil)
	var work sync.WaitGroup
	for range 16 {
		work.Go(func() {
			client := NewClient(nil, manager, store.User{})
			channelID := uuid.New()
			manager.Lock()
			manager.clients[client] = true
			client.channelID, client.channelName = channelID, "general"
			manager.Unlock()
			for range 4 {
				manager.Lock()
				channelID = uuid.New()
				client.channelID, client.channelName = channelID, "another"
				manager.Unlock()
				manager.broadcast(channelID, Event{Type: EventNewMessage})
			}
			client.stop()
		})
	}
	work.Wait()
	if len(manager.clients) != 0 {
		t.Fatal("clients remained after concurrent removal")
	}
}

func TestCheckOriginMatchesConfiguredAllowlist(t *testing.T) {
	manager := &Manager{allowedOrigins: []string{"https://localhost:5173", "http://localhost:5173"}}

	allowedReq := httptest.NewRequest(http.MethodGet, "/ws", nil)
	allowedReq.Header.Set("Origin", "https://localhost:5173")
	if !manager.checkOrigin(allowedReq) {
		t.Fatal("expected configured origin to be allowed")
	}

	deniedReq := httptest.NewRequest(http.MethodGet, "/ws", nil)
	deniedReq.Header.Set("Origin", "https://evil.example")
	if manager.checkOrigin(deniedReq) {
		t.Fatal("expected unconfigured origin to be rejected")
	}

	emptyReq := httptest.NewRequest(http.MethodGet, "/ws", nil)
	if manager.checkOrigin(emptyReq) {
		t.Fatal("expected missing origin header to be rejected")
	}
}
