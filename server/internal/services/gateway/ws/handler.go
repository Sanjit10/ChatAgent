// Package ws handles WebSocket HTTP upgrades, JWT verification, and origin checks.
package ws

import (
	"context"
	"log"
	"net/http"
	"slices"

	"github.com/Sanjit10/ChatAgent/server/internal/services/gateway"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/authkit"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/gorilla/websocket"
)

type Handler struct {
	ctx            context.Context
	hub            *gateway.Hub
	service        *gateway.Service
	jwtSecret      string
	allowedOrigins []string
	onDelivered    func(events.DeliveryReceipt)
}

func NewHandler(
	ctx context.Context,
	hub *gateway.Hub,
	service *gateway.Service,
	jwtSecret string,
	allowedOrigins []string,
	onDelivered func(events.DeliveryReceipt),
) *Handler {
	return &Handler{
		ctx:            ctx,
		hub:            hub,
		service:        service,
		jwtSecret:      jwtSecret,
		allowedOrigins: slices.Clone(allowedOrigins),
		onDelivered:    onDelivered,
	}
}

func (h *Handler) CheckOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin != "" && slices.Contains(h.allowedOrigins, origin)
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	accessToken := r.URL.Query().Get("token")
	if accessToken == "" {
		http.Error(w, "missing access token", http.StatusUnauthorized)
		return
	}
	userID, err := authkit.ValidateAccessToken(accessToken, h.jwtSecret)
	if err != nil {
		http.Error(w, "invalid or expired access token", http.StatusUnauthorized)
		return
	}

	upgrader := websocket.Upgrader{
		CheckOrigin:     h.CheckOrigin,
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	connection, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade WebSocket: %v", err)
		return
	}

	session := gateway.NewSession(connection, h.hub, h.service, userID)
	if !h.hub.Register(session) {
		session.Stop()
		return
	}

	h.hub.Track(func() { session.ReadLoop(h.ctx) })
	h.hub.Track(func() { session.WriteLoop(h.ctx, h.onDelivered) })
}
