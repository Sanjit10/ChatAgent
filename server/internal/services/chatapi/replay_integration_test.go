//go:build integration

package chatapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/services/delivery"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/authkit"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/Sanjit10/ChatAgent/server/internal/testsupport"
	"github.com/google/uuid"
)

func TestReplayPagesOnlyCallerAndChannelBacklog(t *testing.T) {
	const secret = "test-secret"
	db := testsupport.Postgres(t)
	queries := store.New(db)
	repo := delivery.NewPostgresRepository(db)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	handler, _ := NewHandlers(db, secret, nil)

	request := func(method, path, token, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s status = %d; want %d (%s)", method, path, w.Code, status, w.Body)
		}
		return w
	}
	createUser := func(name string) (uuid.UUID, string) {
		t.Helper()
		user, err := queries.CreateUser(ctx, store.CreateUserParams{
			UserName: name, Email: name + "@example.test", PasswordHash: "test",
		})
		if err != nil {
			t.Fatal(err)
		}
		token, err := authkit.MakeAccessToken(user.UserID, secret, 5*time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return user.UserID, token
	}
	join := func(token, name string) uuid.UUID {
		t.Helper()
		w := request(http.MethodPost, "/api/channels/join", token, fmt.Sprintf(`{"name":%q}`, name), http.StatusOK)
		var joined struct {
			ID uuid.UUID `json:"channel_id"`
		}
		if err := json.NewDecoder(w.Body).Decode(&joined); err != nil {
			t.Fatal(err)
		}
		return joined.ID
	}

	aliceID, alice := createUser("alice")
	_, bob := createUser("bob")
	notJoined := uuid.New()
	general := join(alice, "general")
	join(bob, "general")
	ops := join(alice, "ops")
	persist := func(channel uuid.UUID, content string) events.MessagePersisted {
		t.Helper()
		message, err := repo.PersistMessage(ctx, events.SubmitMessage{
			EventID: uuid.New(), SenderID: aliceID, ChannelID: channel, Content: content,
		})
		if err != nil {
			t.Fatal(err)
		}
		return message
	}
	first := persist(general, "missed while offline")
	first.SentAt = first.SentAt.UTC()
	other := persist(ops, "another channel")
	second := persist(general, "received live and replayed")
	path := "/api/channels/" + general.String() + "/backlog"
	opsPath := "/api/channels/" + ops.String() + "/backlog"

	type page struct {
		Messages []events.MessagePersisted `json:"messages"`
		Next     *int32                    `json:"next_since_id"`
	}
	getPage := func(path, token string, want ...int32) page {
		t.Helper()
		w := request(http.MethodGet, path, token, "", http.StatusOK)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("backlog responses must not be cached")
		}
		var p page
		if err := json.NewDecoder(w.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		var ids []int32
		for _, msg := range p.Messages {
			ids = append(ids, msg.MessageID)
		}
		if p.Messages == nil || !slices.Equal(ids, want) {
			t.Fatalf("%s returned IDs %v; want %v (and a JSON array)", path, ids, want)
		}
		return p
	}

	request(http.MethodGet, path, "", "", http.StatusUnauthorized)
	for _, invalid := range []string{"invalid", uuid.Nil.String()} {
		request(http.MethodGet, "/api/channels/"+invalid+"/backlog", alice, "", http.StatusBadRequest)
	}
	for _, query := range []string{"?limit=0", "?limit=101", "?limit=1&limit=2", "?since_id=-1", "?since_id=2147483648"} {
		request(http.MethodGet, path+query, alice, "", http.StatusBadRequest)
	}
	p := getPage(path+"?limit=1&since_id=0", alice, first.MessageID)
	if p.Next == nil || *p.Next != first.MessageID || p.Messages[0] != first {
		t.Fatalf("first page lost its cursor or message metadata: %+v", p)
	}
	p = getPage(fmt.Sprintf("%s?limit=1&since_id=%d", path, *p.Next), alice, second.MessageID)
	if p.Next != nil {
		t.Fatalf("final page has a next cursor: %d", *p.Next)
	}
	getPage(path+"?limit=100", alice, first.MessageID, second.MessageID) // GET is not a receipt.
	getPage(opsPath, bob)
	getPage("/api/channels/"+notJoined.String()+"/backlog", alice)

	body := fmt.Sprintf(`{"message_ids":[%d,%d]}`, first.MessageID, other.MessageID)
	request(http.MethodPost, path+"/ack", "", body, http.StatusUnauthorized)
	request(http.MethodPost, path+"/ack", alice, `{"message_ids":[1,0]}`, http.StatusBadRequest)
	request(http.MethodPost, path+"/ack", alice, `{"message_ids":[]}`, http.StatusBadRequest)
	request(http.MethodPost, path+"/ack", alice, `{"message_ids":[2147483647`+strings.Repeat(",2147483647", 99)+`]}`, http.StatusNoContent)
	request(http.MethodPost, path+"/ack", alice, `{"message_ids":[2147483647`+strings.Repeat(",2147483647", 100)+`]}`, http.StatusBadRequest)
	request(http.MethodPost, path+"/ack", alice, body, http.StatusNoContent)
	request(http.MethodPost, path+"/ack", alice, body, http.StatusNoContent)
	getPage(path, alice, second.MessageID)
	getPage(path, bob, first.MessageID, second.MessageID)
	getPage(opsPath, alice, other.MessageID)

	if _, err := db.ExecContext(ctx, "DELETE FROM users WHERE user_id = $1", aliceID); err != nil {
		t.Fatal(err)
	}
	p = getPage(path, bob, first.MessageID, second.MessageID)
	if msg := p.Messages[0]; msg.SenderID != uuid.Nil || msg.SenderName != "[deleted user]" {
		t.Fatalf("replay lost the deleted sender placeholder: %+v", msg)
	}
}
