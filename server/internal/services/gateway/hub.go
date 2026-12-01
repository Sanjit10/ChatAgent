package gateway

import (
	"sync"

	"github.com/google/uuid"
)

// Hub tracks active WebSocket sessions on a single gateway instance and their
// currently subscribed channel ID.
type Hub struct {
	mu       sync.RWMutex
	sessions map[*Session]uuid.UUID
	closing  bool
	wg       sync.WaitGroup
}

func NewHub() *Hub {
	return &Hub{
		sessions: make(map[*Session]uuid.UUID),
	}
}

func (h *Hub) Register(s *Session) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closing {
		return false
	}
	h.sessions[s] = uuid.Nil
	return true
}

func (h *Hub) Unregister(s *Session) {
	h.mu.Lock()
	delete(h.sessions, s)
	h.mu.Unlock()
}

func (h *Hub) SetChannel(s *Session, channelID uuid.UUID) {
	h.mu.Lock()
	if _, ok := h.sessions[s]; ok {
		h.sessions[s] = channelID
	}
	h.mu.Unlock()
}

func (h *Hub) ChannelOf(s *Session) uuid.UUID {
	h.mu.RLock()
	channelID := h.sessions[s]
	h.mu.RUnlock()
	return channelID
}

func (h *Hub) Broadcast(channelID uuid.UUID, event Event) {
	var slow []*Session
	h.mu.RLock()
	for session, subscribedChannel := range h.sessions {
		if subscribedChannel == channelID && !session.Enqueue(event) {
			slow = append(slow, session)
		}
	}
	h.mu.RUnlock()
	for _, session := range slow {
		session.Stop()
	}
}

func (h *Hub) Track(fn func()) {
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		fn()
	}()
}

func (h *Hub) CloseAll() {
	h.mu.Lock()
	h.closing = true
	sessions := make([]*Session, 0, len(h.sessions))
	for session := range h.sessions {
		sessions = append(sessions, session)
	}
	h.mu.Unlock()

	for _, session := range sessions {
		session.Stop()
	}
	h.wg.Wait()
}

func (h *Hub) Count() int {
	h.mu.RLock()
	n := len(h.sessions)
	h.mu.RUnlock()
	return n
}
