package gateway

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"sync"

	"github.com/Sanjit10/ChatServer/internal/message"
	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	"github.com/Sanjit10/ChatServer/internal/store"
	"github.com/Sanjit10/ChatServer/internal/token"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	amqp "github.com/rabbitmq/amqp091-go"
)

var ErrEventNotSupported = errors.New("unsupported event type")

type Store interface {
	GetUserByID(context.Context, uuid.UUID) (store.User, error)
	GetOrCreateChannel(context.Context, string) (store.Channel, error)
	UpsertChannelMembership(context.Context, store.UpsertChannelMembershipParams) (store.ChannelMembership, error)
}

type Manager struct {
	sync.RWMutex
	clients        ClientList
	handlers       map[string]EventHandler
	dbQ            Store
	jwtSecret      string
	allowedOrigins []string
	publisher      *rabbitmq.IngestionPublisher
	consumer       *rabbitmq.Consumer
	ctx            context.Context
	cancel         context.CancelFunc
	closing        bool
	writers        sync.WaitGroup
}

func NewManager(ctx context.Context, queries Store, jwtSecret string, conn *amqp.Connection, allowedOrigins []string) (*Manager, error) {
	publisher, err := rabbitmq.NewIngestionPublisher(conn)
	if err != nil {
		return nil, err
	}
	consumer, err := rabbitmq.NewGatewayConsumer(conn)
	if err != nil {
		return nil, errors.Join(err, publisher.Close())
	}
	ctx, cancel := context.WithCancel(ctx)
	return &Manager{
		clients: make(ClientList), dbQ: queries, jwtSecret: jwtSecret,
		allowedOrigins: slices.Clone(allowedOrigins),
		publisher:      publisher, consumer: consumer, ctx: ctx, cancel: cancel,
		handlers: map[string]EventHandler{EventSendMessage: SendMessageHandler, EventChangeRoom: ChatRoomHandler},
	}, nil
}

func (m *Manager) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin != "" && slices.Contains(m.allowedOrigins, origin)
}

func (m *Manager) routeEvent(event Event, client *Client) error {
	if handler, ok := m.handlers[event.Type]; ok {
		return handler(event, client)
	}
	return ErrEventNotSupported
}

func (m *Manager) ServeWS(w http.ResponseWriter, r *http.Request) {
	accessToken := r.URL.Query().Get("token")
	if accessToken == "" {
		http.Error(w, "missing access token", http.StatusUnauthorized)
		return
	}
	userID, err := token.ValidateAccess(accessToken, m.jwtSecret)
	if err != nil {
		http.Error(w, "invalid or expired access token", http.StatusUnauthorized)
		return
	}
	user, err := m.dbQ.GetUserByID(r.Context(), userID)
	if err != nil {
		http.Error(w, "user not found", http.StatusUnauthorized)
		return
	}
	upgrader := websocket.Upgrader{
		CheckOrigin:     m.checkOrigin,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	connection, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade WebSocket: %v", err)
		return
	}
	client := NewClient(connection, m, user)
	m.Lock()
	if m.closing {
		m.Unlock()
		client.stop()
		return
	}
	m.clients[client] = true
	m.writers.Add(2)
	go func() {
		defer m.writers.Done()
		client.readMessages()
	}()
	go func() {
		defer m.writers.Done()
		client.writeMessages()
	}()
	m.Unlock()
}

func (m *Manager) Run() error {
	defer m.cancel()
	finished := make(chan error, 1)
	go func() { finished <- m.consumer.Run(m.ctx, m.handleFanout) }()
	select {
	case err := <-finished:
		return err
	case reason := <-m.publisher.Done():
		stopping := m.ctx.Err() != nil
		m.cancel()
		err := <-finished
		if stopping {
			return err
		}
		return errors.Join(fmt.Errorf("ingestion publisher closed: %v", reason), err)
	case <-m.ctx.Done():
		return <-finished
	}
}

func (m *Manager) handleFanout(_ context.Context, delivery amqp.Delivery) error {
	persisted, err := message.DecodePersisted(delivery.Body)
	if err != nil {
		log.Printf("discard invalid live event: %v", err)
		return delivery.Nack(false, false)
	}
	outgoing, err := newEvent(EventNewMessage, persisted)
	if err != nil {
		return err
	}
	m.broadcast(persisted.ChannelID, outgoing)
	return delivery.Ack(false)
}

func (m *Manager) broadcast(channelID uuid.UUID, event Event) {
	var slow []*Client
	m.RLock()
	for client := range m.clients {
		if client.channelID == channelID && !client.enqueue(event) {
			slow = append(slow, client)
		}
	}
	m.RUnlock()
	for _, client := range slow {
		client.stop()
	}
}

func (m *Manager) Close() error {
	m.Lock()
	m.closing = true
	clients := make([]*Client, 0, len(m.clients))
	for client := range m.clients {
		clients = append(clients, client)
	}
	m.Unlock()
	m.cancel()
	for _, client := range clients {
		client.stop()
	}
	m.writers.Wait()
	return errors.Join(m.consumer.Close(), m.publisher.Close())
}
