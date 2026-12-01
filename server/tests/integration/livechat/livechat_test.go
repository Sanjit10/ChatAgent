//go:build integration

package livechat_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/services/chatapi"
	"github.com/Sanjit10/ChatAgent/server/internal/services/chatapi/auth"
	"github.com/Sanjit10/ChatAgent/server/internal/services/chatapi/channels"
	"github.com/Sanjit10/ChatAgent/server/internal/services/delivery"
	deliverybroker "github.com/Sanjit10/ChatAgent/server/internal/services/delivery/broker"
	"github.com/Sanjit10/ChatAgent/server/internal/services/gateway"
	gatewaybroker "github.com/Sanjit10/ChatAgent/server/internal/services/gateway/broker"
	"github.com/Sanjit10/ChatAgent/server/internal/services/gateway/ws"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/rabbitmq"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/Sanjit10/ChatAgent/server/internal/testsupport"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	amqp "github.com/rabbitmq/amqp091-go"
)

func connectBroker(t *testing.T, url string) *amqp.Connection {
	t.Helper()
	conn, err := rabbitmq.NewConnection(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.CloseDeadline(time.Now().Add(5 * time.Second)); err != nil && !errors.Is(err, amqp.ErrClosed) {
			t.Error(err)
		}
	})
	return conn
}

func startDelivery(t *testing.T, db *sql.DB, brokerURL string) {
	t.Helper()
	worker, err := deliverybroker.NewWorker(connectBroker(t, brokerURL), delivery.NewPostgresRepository(db))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("delivery worker failed: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("delivery worker did not stop")
		}
		if err := worker.Close(); err != nil {
			t.Error(err)
		}
	})
}

func startGateway(t *testing.T, secret, brokerURL string) *httptest.Server {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	broker, err := gatewaybroker.NewGatewayBroker(connectBroker(t, brokerURL))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	hub := gateway.NewHub()
	service := gateway.NewService(hub, broker)
	wsHandler := ws.NewHandler(ctx, hub, service, secret, []string{"https://localhost:5173"})
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", wsHandler.ServeWS)
	server := httptest.NewTLSServer(mux)
	done := make(chan error, 1)
	go func() { done <- broker.Run(ctx, service.HandleFanout) }()
	t.Cleanup(func() {
		server.Close()
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("gateway consumer failed: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("gateway consumer did not stop")
		}
		hub.CloseAll()
		if err := broker.Close(); err != nil {
			t.Error(err)
		}
	})
	return server
}

func postJSON(t *testing.T, server *httptest.Server, path, bearer string, input any, status int, output any) {
	t.Helper()
	client := server.Client()
	client.Timeout = 5 * time.Second
	body, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	if response.StatusCode != status {
		t.Fatalf("%s status = %d; want %d", path, response.StatusCode, status)
	}
	if output != nil {
		if err := json.NewDecoder(response.Body).Decode(output); err != nil {
			t.Fatal(err)
		}
	}
}

func login(t *testing.T, server *httptest.Server, name string) (uuid.UUID, string) {
	t.Helper()
	var created auth.User
	postJSON(t, server, "/api/signup", "", map[string]string{
		"user_name": name,
		"email":     name + "@example.test",
		"password":  "integration-password",
	}, http.StatusCreated, &created)
	var authenticated struct {
		auth.User
		AccessToken string `json:"access_token"`
	}
	postJSON(t, server, "/api/login", "", map[string]string{
		"email":    name + "@example.test",
		"password": "integration-password",
	}, http.StatusOK, &authenticated)
	if authenticated.UserID != created.UserID || authenticated.AccessToken == "" {
		t.Fatal("authentication did not return the created user and access token")
	}
	return authenticated.UserID, authenticated.AccessToken
}

func connectSocket(t *testing.T, server *httptest.Server, token string) *websocket.Conn {
	t.Helper()
	transport := server.Client().Transport.(*http.Transport)
	dialer := websocket.Dialer{TLSClientConfig: transport.TLSClientConfig.Clone(), HandshakeTimeout: 5 * time.Second}
	header := http.Header{"Origin": []string{"https://localhost:5173"}}
	connection, response, err := dialer.DialContext(t.Context(), "wss"+strings.TrimPrefix(server.URL, "https")+"/ws?token="+token, header)
	if response != nil && response.Body != nil {
		if err := response.Body.Close(); err != nil {
			t.Error(err)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := connection.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Error(err)
		}
	})
	return connection
}

func send(t *testing.T, socket *websocket.Conn, kind string, payload any) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := socket.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := socket.WriteJSON(gateway.Event{Type: kind, Payload: body}); err != nil {
		t.Fatal(err)
	}
}

func receive(t *testing.T, socket *websocket.Conn) gateway.Event {
	t.Helper()
	if err := socket.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var event gateway.Event
	if err := socket.ReadJSON(&event); err != nil {
		t.Fatal(err)
	}
	return event
}

func browserError(t *testing.T, socket *websocket.Conn, code string) {
	t.Helper()
	event := receive(t, socket)
	var payload gateway.ErrorEvent
	if event.Type != gateway.EventError || json.Unmarshal(event.Payload, &payload) != nil || payload.Code != code {
		t.Fatalf("browser error = %s %s; want %s", event.Type, event.Payload, code)
	}
}

func joinAndSubscribe(t *testing.T, apiServer *httptest.Server, accessToken string, socket *websocket.Conn, name string) uuid.UUID {
	t.Helper()
	var joined channels.Channel
	postJSON(t, apiServer, "/api/channels/join", accessToken, map[string]string{"name": name}, http.StatusOK, &joined)
	if joined.ChannelID == uuid.Nil || joined.Name != name {
		t.Fatalf("channel join returned unexpected result: %#v", joined)
	}

	send(t, socket, gateway.EventSubscribeChannel, gateway.SubscribeChannelInput{ChannelID: joined.ChannelID})
	event := receive(t, socket)
	var subscribed gateway.ChannelSubscribedEvent
	if event.Type != gateway.EventChannelSubscribed || json.Unmarshal(event.Payload, &subscribed) != nil || subscribed.ChannelID != joined.ChannelID {
		t.Fatalf("channel subscription failed: %#v", event)
	}
	return joined.ChannelID
}

func persistedEvent(t *testing.T, event gateway.Event) events.MessagePersisted {
	t.Helper()
	var persisted events.MessagePersisted
	if event.Type != gateway.EventNewMessage {
		t.Fatalf("expected new_message; got %s", event.Type)
	}
	if err := json.Unmarshal(event.Payload, &persisted); err != nil {
		t.Fatal(err)
	}
	if err := persisted.Validate(); err != nil {
		t.Fatal(err)
	}
	return persisted
}

func TestAuthenticatedDurableChatAcrossGateways(t *testing.T) {
	db := testsupport.Postgres(t)
	brokerURL := testsupport.RabbitMQ(t)
	const secret = "integration-only-secret"
	queries := store.New(db)
	publicHandler, _ := chatapi.NewHandlers(db, secret, []string{"https://localhost:5173"})
	apiServer := httptest.NewTLSServer(publicHandler)
	t.Cleanup(apiServer.Close)

	aliceID, aliceToken := login(t, apiServer, "alice")
	_, bobToken := login(t, apiServer, "bob")

	startDelivery(t, db, brokerURL)
	firstGateway := startGateway(t, secret, brokerURL)
	secondGateway := startGateway(t, secret, brokerURL)

	alice := connectSocket(t, firstGateway, aliceToken)
	bob := connectSocket(t, secondGateway, bobToken)
	otherRoom := connectSocket(t, secondGateway, bobToken)

	send(t, alice, gateway.EventSendMessage, gateway.SendMessageInput{Message: "must not persist before joining"})
	browserError(t, alice, "channel_required")

	channelID := joinAndSubscribe(t, apiServer, aliceToken, alice, "general")
	if joinAndSubscribe(t, apiServer, bobToken, bob, "general") != channelID {
		t.Fatal("chat-api resolved different identities for the same channel")
	}
	joinAndSubscribe(t, apiServer, bobToken, otherRoom, "other")

	for _, field := range []string{"sender_id", "channel_id", "sent_at"} {
		send(t, alice, gateway.EventSendMessage, map[string]string{"message": "spoofed metadata", field: "untrusted"})
		browserError(t, alice, "invalid_message")
	}
	var count int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM Messages").Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid browser sends persisted data: %d, %v", count, err)
	}

	send(t, alice, gateway.EventSendMessage, gateway.SendMessageInput{Message: "hello across gateways"})
	var accepted gateway.MessageAcceptedEvent
	var aliceMessage events.MessagePersisted
	for range 2 {
		event := receive(t, alice)
		switch event.Type {
		case gateway.EventMessageAccepted:
			if err := json.Unmarshal(event.Payload, &accepted); err != nil {
				t.Fatal(err)
			}
		case gateway.EventNewMessage:
			aliceMessage = persistedEvent(t, event)
		default:
			t.Fatalf("unexpected sender event %s", event.Type)
		}
	}
	browserEvents := []gateway.Event{receive(t, bob)}
	persisted := persistedEvent(t, browserEvents[0])
	if accepted.EventID == uuid.Nil || accepted.EventID != persisted.EventID || aliceMessage.MessageID != persisted.MessageID || persisted.SenderID != aliceID || persisted.SenderName != "alice" || persisted.ChannelID != channelID || persisted.Content != "hello across gateways" {
		t.Fatalf("trusted facts or acceptance correlation differ: accepted=%#v, persisted=%#v", accepted, persisted)
	}
	saved, err := queries.GetMessageByEventID(t.Context(), accepted.EventID)
	if err != nil || saved.MessageID != persisted.MessageID || saved.Content != persisted.Content || !saved.SentAt.Equal(persisted.SentAt) {
		t.Fatalf("browser values are not authoritative database values: %#v, %v", saved, err)
	}
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM undelivered_messages WHERE message_id=$1", persisted.MessageID).Scan(&count); err != nil || count != 2 {
		t.Fatalf("durable backlog = %d, %v; want both active general members", count, err)
	}

	conn := connectBroker(t, brokerURL)
	publisher, err := rabbitmq.NewIngestionPublisher(conn)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	replay := events.SubmitMessage{EventID: persisted.EventID, SenderID: aliceID, ChannelID: channelID, Content: persisted.Content}
	if err := publisher.Publish(ctx, replay); err != nil {
		t.Fatal(err)
	}
	browserEvents = append(browserEvents, receive(t, bob))
	duplicate := persistedEvent(t, browserEvents[1])
	if duplicate.MessageID != persisted.MessageID || !duplicate.SentAt.Equal(persisted.SentAt) {
		t.Fatal("idempotent redelivery created new saved facts")
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Messages WHERE event_id=$1", persisted.EventID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("submitted replay duplicated persistence: %d, %v", count, err)
	}
	fanout, err := rabbitmq.NewFanoutPublisher(conn)
	if err != nil {
		t.Fatal(err)
	}
	if err := fanout.Publish(ctx, persisted); err != nil {
		t.Fatal(err)
	}
	browserEvents = append(browserEvents, receive(t, bob))
	duplicate = persistedEvent(t, browserEvents[2])
	if duplicate.MessageID != persisted.MessageID {
		t.Fatal("persisted replay changed the browser deduplication key")
	}
	if len(browserEvents) != 3 {
		t.Fatalf("replayed live events = %d; want 3", len(browserEvents))
	}
	if err := otherRoom.SetReadDeadline(time.Now().Add(300 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	_, _, err = otherRoom.ReadMessage()
	var timeout net.Error
	if !errors.As(err, &timeout) || !timeout.Timeout() {
		t.Fatalf("another channel received the message: %v", err)
	}
	if err := errors.Join(publisher.Close(), fanout.Close()); err != nil {
		t.Fatal(err)
	}
}
