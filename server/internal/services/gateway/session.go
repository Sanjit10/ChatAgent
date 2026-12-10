package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"sync"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	ClientQueueCapacity = 64
	SocketWriteTimeout  = 5 * time.Second
	pongWait            = 10 * time.Second
	pingInterval        = pongWait * 9 / 10
)

type EventDispatcher interface {
	HandleEvent(ctx context.Context, session *Session, event Event) error
}

type sessionSocket interface {
	Close() error
	SetReadLimit(int64)
	SetReadDeadline(time.Time) error
	SetPongHandler(func(string) error)
	ReadMessage() (int, []byte, error)
	SetWriteDeadline(time.Time) error
	WriteMessage(int, []byte) error
}

type Session struct {
	conn       sessionSocket
	hub        *Hub
	dispatcher EventDispatcher
	egress     chan Event
	done       chan struct{}
	stopOnce   sync.Once
	userID     uuid.UUID
}

func NewSession(conn sessionSocket, hub *Hub, dispatcher EventDispatcher, userID uuid.UUID) *Session {
	return &Session{
		conn:       conn,
		hub:        hub,
		dispatcher: dispatcher,
		egress:     make(chan Event, ClientQueueCapacity),
		done:       make(chan struct{}),
		userID:     userID,
	}
}

func (s *Session) UserID() uuid.UUID {
	return s.userID
}

func (s *Session) Done() <-chan struct{} {
	return s.done
}

func (s *Session) Enqueue(event Event) bool {
	select {
	case <-s.done:
		return false
	default:
	}
	select {
	case s.egress <- event:
		return true
	case <-s.done:
		return false
	default:
		return false
	}
}

func (s *Session) Stop() {
	s.stopOnce.Do(func() {
		if s.hub != nil {
			s.hub.Unregister(s)
		}
		close(s.done)
		if s.conn != nil {
			if err := s.conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
				log.Printf("close WebSocket: %v", err)
			}
		}
	})
}

func (s *Session) ReadLoop(ctx context.Context) {
	defer s.Stop()
	// JSON can expand a content byte to six bytes; allow envelope overhead as well.
	s.conn.SetReadLimit(events.MaxContentBytes*6 + 1024)
	if err := s.conn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		return
	}
	s.conn.SetPongHandler(func(string) error {
		return s.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		kind, payload, err := s.conn.ReadMessage()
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
			err = events.DecodeJSON(payload, &event)
		}
		if err == nil {
			err = s.dispatcher.HandleEvent(ctx, s, event)
		}
		if err != nil {
			public := ErrorEvent{Code: "invalid_event", Message: "unsupported or malformed client event"}
			var clientErr *ClientError
			if errors.As(err, &clientErr) {
				public = clientErr.Public()
			}
			log.Printf("client event failed: %v", err)
			outgoing, encodeErr := NewEvent(EventError, public)
			if encodeErr != nil || !s.Enqueue(outgoing) {
				return
			}
		}
	}
}

func (s *Session) WriteLoop(ctx context.Context, onDelivered func(events.DeliveryReceipt)) {
	defer s.Stop()
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		var kind int
		var body []byte
		var event Event
		select {
		case <-s.done:
			return
		case <-ctx.Done():
			return
		case event = <-s.egress:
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
		if err := s.conn.SetWriteDeadline(time.Now().Add(SocketWriteTimeout)); err != nil {
			return
		}
		if err := s.conn.WriteMessage(kind, body); err != nil {
			log.Printf("write WebSocket: %v", err)
			return
		}
		if event.messageID > 0 {
			onDelivered(events.DeliveryReceipt{MessageID: event.messageID, UserID: s.userID})
		}
	}
}
