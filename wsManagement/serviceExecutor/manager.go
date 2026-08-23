package serviceexecutor

import (
	"errors"
	"log"
	"net/http"
	"sync"

	"github.com/Sanjit10/ChatServer/internal/token"
	"github.com/Sanjit10/ChatServer/rabbitmq"
	database "github.com/Sanjit10/ChatServer/sqlDB"
	"github.com/gorilla/websocket"
	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	/**
	websocketUpgrader is used to upgrade incomming HTTP requests into a persitent websocket connection
	*/
	websocketUpgrader = websocket.Upgrader{
		CheckOrigin:     checkOrigin,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
)

var (
	ErrEventNotSupported = errors.New("Unsupported EventType.")
)

func checkOrigin(r *http.Request) bool {

	origin := r.Header.Get("Origin")

	switch origin {
	case "https://localhost:8080":
		return true
	default:
		return false
	}
}

// Manager is used to hold references to all Clients Registered, and Broadcasting etc
type Manager struct {
	sync.RWMutex

	clients   ClientList
	handlers  map[string]EventHandler
	dbQ       *database.Queries
	jwtSecret string
	mQconn    *amqp.Connection
}

// NewManager is used to initalize all the values inside the manager
func NewManager(dbQ *database.Queries, jwtSecret string, conn *amqp.Connection) *Manager {
	m := &Manager{
		clients:   make(ClientList),
		handlers:  make(map[string]EventHandler),
		dbQ:       dbQ,
		jwtSecret: jwtSecret,
		mQconn:    conn,
	}
	m.setupEventHandlers()
	return m
}

// setupEventHandlers configures and adds all handlers
func (m *Manager) setupEventHandlers() {
	m.handlers[EventSendMessage] = SendMessageHandler
	m.handlers[EventChangeRoom] = ChatRoomHandler
}

// routeEvent is used to make sure the correct event goes into the correct handler
func (m *Manager) routeEvent(event Event, c *Client) error {
	// Check if Handler is present in Map
	if handler, ok := m.handlers[event.Type]; ok {
		// Execute the handler and return any err
		if err := handler(event, c); err != nil {
			return err
		}
		return nil
	} else {
		return ErrEventNotSupported
	}
}

// serveWS is a HTTP Handler that the has the Manager that allows connections
func (m *Manager) ServeWS(w http.ResponseWriter, r *http.Request) {

	accessToken := r.URL.Query().Get("token")
	if accessToken == "" {
		http.Error(w, "missing access token", http.StatusUnauthorized)
		return
	}

	userID, err := token.ValidateAccess(accessToken, m.jwtSecret)
	if err != nil {
		if errors.Is(err, token.ErrExpired) {
			http.Error(w, "access token expired", http.StatusUnauthorized)
			return
		}
		http.Error(w, "invalid access token", http.StatusUnauthorized)
		return
	}

	user, err := m.dbQ.GetUserByID(r.Context(), userID)
	if err != nil {
		http.Error(w, "user not found", http.StatusUnauthorized)
		return
	}

	log.Println("New connection")
	conn, err := websocketUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// Create New Client
	client := NewClient(conn, m, user)
	// Add the newly created client to the manager
	m.addClient(client)

	go client.readMessages()
	go client.writeMessages()
}

// addClient will add clients to our clientList
func (m *Manager) addClient(client *Client) {
	// Lock so we can manipulate
	m.Lock()
	defer m.Unlock()

	// Add Client
	m.clients[client] = true
}

// removeClient will remove the client and clean up
func (m *Manager) removeClient(client *Client) {
	m.Lock()
	defer m.Unlock()

	// Check if Client exists, then delete it
	if _, ok := m.clients[client]; ok {
		// close connection
		client.connection.Close()
		// remove
		delete(m.clients, client)
	}
}

//setUp message Queue consumers
func (m *Manager) StartFanoutConsumer() error {
	rabbitmq.Subscribe(
		m.mQconn,
		rabbitmq.MessageTopicExchangeName,
		"",
		rabbitmq.MessageTopicBindingKey,
		rabbitmq.QueueTypeTransient,
		true,
	)
}
