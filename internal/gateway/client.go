package gateway

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"sync"
	"time"

	"github.com/Sanjit10/ChatServer/internal/message"
	"github.com/Sanjit10/ChatServer/internal/store"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	ClientQueueCapacity = 64
	SocketWriteTimeout  = 5 * time.Second
	pongWait            = 10 * time.Second
	pingInterval        = pongWait * 9 / 10
)

type ClientList map[*Client]bool

type Client struct {
	connection  *websocket.Conn
	manager     *Manager
	egress      chan Event
	done        chan struct{}
	stopOnce    sync.Once
	channelID   uuid.UUID // Protected by the manager lock, together with channelName.
	channelName string
	userID      uuid.UUID
}

func NewClient(conn *websocket.Conn, manager *Manager, user store.User) *Client {
	return &Client{
		connection: conn, manager: manager, egress: make(chan Event, ClientQueueCapacity),
		done: make(chan struct{}), userID: user.UserID,
	}
}

func (c *Client) enqueue(event Event) bool {
	select {
	case <-c.done:
		return false
	default:
	}
	select {
	case c.egress <- event:
		return true
	case <-c.done:
		return false
	default:
		return false
	}
}

func (c *Client) stop() {
	c.stopOnce.Do(func() {
		c.manager.Lock()
		delete(c.manager.clients, c)
		c.manager.Unlock()
		close(c.done)
		if c.connection != nil {
			if err := c.connection.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
				log.Printf("close WebSocket: %v", err)
			}
		}
	})
}

func (c *Client) readMessages() {
	defer c.stop()
	// JSON can expand a content byte to six bytes; allow envelope overhead as well.
	c.connection.SetReadLimit(message.MaxContentBytes*6 + 1024)
	if err := c.connection.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		return
	}
	c.connection.SetPongHandler(func(string) error {
		return c.connection.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		kind, payload, err := c.connection.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure, websocket.CloseAbnormalClosure) {
				log.Printf("read WebSocket: %v", err)
			}
			return
		}
		var event Event
		if kind != websocket.TextMessage {
			err = errors.New("expected a JSON text frame")
		} else {
			err = message.DecodeJSON(payload, &event)
		}
		if err == nil {
			err = c.manager.routeEvent(event, c)
		}
		if err != nil {
			public := ErrorEvent{Code: "invalid_event", Message: "unsupported or malformed browser event"}
			var browserErr *browserError
			if errors.As(err, &browserErr) {
				public = browserErr.public
			}
			log.Printf("browser event failed: %v", err)
			outgoing, encodeErr := newEvent(EventError, public)
			if encodeErr != nil || !c.enqueue(outgoing) {
				return
			}
		}
	}
}

func (c *Client) writeMessages() {
	defer c.stop()
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		var kind int
		var body []byte
		select {
		case <-c.done:
			return
		case <-c.manager.ctx.Done():
			return
		case event := <-c.egress:
			kind = websocket.TextMessage
			var err error
			body, err = json.Marshal(event)
			if err != nil {
				log.Printf("encode WebSocket event: %v", err)
				return
			}
		case <-ticker.C:
			kind = websocket.PingMessage
		}
		if err := c.connection.SetWriteDeadline(time.Now().Add(SocketWriteTimeout)); err != nil {
			return
		}
		if err := c.connection.WriteMessage(kind, body); err != nil {
			log.Printf("write WebSocket: %v", err)
			return
		}
	}
}
