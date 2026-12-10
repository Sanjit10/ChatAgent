package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/authkit"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/google/uuid"
)

type stubChannelStore struct {
	channel    store.Channel
	membership store.UpsertChannelMembershipParams
	joinErr    error
}

func (s *stubChannelStore) GetOrCreateChannel(_ context.Context, name string) (store.Channel, error) {
	if s.channel.ChannelName != name {
		return store.Channel{}, errors.New("unexpected channel name")
	}
	return s.channel, nil
}

func (s *stubChannelStore) UpsertChannelMembership(_ context.Context, params store.UpsertChannelMembershipParams) (store.ChannelMembership, error) {
	s.membership = params
	return store.ChannelMembership{}, s.joinErr
}

func (s *stubChannelStore) ListBacklog(context.Context, store.ListBacklogParams) ([]store.ListBacklogRow, error) {
	return nil, errors.New("unexpected backlog read")
}

func (s *stubChannelStore) AcknowledgeBacklog(context.Context, store.AcknowledgeBacklogParams) error {
	return errors.New("unexpected backlog acknowledgment")
}

func TestJoinHandlerValidatesAuthPayloadAndMembership(t *testing.T) {
	const secret = "test-secret"
	userID := uuid.New()
	channelID := uuid.New()
	mem := &stubChannelStore{
		channel: store.Channel{ChannelID: channelID, ChannelName: "general"},
	}
	svc := NewService(mem)
	handler := NewHandler(svc, secret)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	token, err := authkit.MakeAccessToken(userID, secret, 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/channels/join", bytes.NewBufferString(`{"name":" general "}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("join status = %d; want 200 (%s)", rec.Code, rec.Body.String())
	}

	var resp Channel
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.ChannelID != channelID || resp.Name != "general" {
		t.Fatalf("unexpected channel response: %#v", resp)
	}
	if mem.membership.UserID != userID || mem.membership.ChannelID != channelID {
		t.Fatalf("unexpected membership upsert: %#v", mem.membership)
	}

	for _, tc := range []struct {
		name   string
		token  string
		body   string
		status int
	}{
		{"missing token", "", `{"name":"general"}`, http.StatusUnauthorized},
		{"bad token", "not-a-jwt", `{"name":"general"}`, http.StatusUnauthorized},
		{"empty name", token, `{"name":"   "}`, http.StatusBadRequest},
		{"unknown field", token, `{"name":"general","user_id":"spoof"}`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/channels/join", bytes.NewBufferString(tc.body))
			if tc.token != "" {
				r.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status = %d; want %d (%s)", w.Code, tc.status, w.Body.String())
			}
		})
	}
}
