package channels

import (
	"errors"
	"io"
	"net/http"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/authkit"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/httpx"
	"github.com/google/uuid"
)

const maxJoinBodyBytes = 4 * 1024

type Handler struct {
	channels  *Service
	jwtSecret string
}

func NewHandler(service *Service, jwtSecret string) *Handler {
	return &Handler{
		channels:  service,
		jwtSecret: jwtSecret,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/channels/join", h.JoinHandler)
	mux.HandleFunc("GET /api/channels/{channel_id}/backlog", h.listBacklog)
	mux.HandleFunc("POST /api/channels/{channel_id}/backlog/ack", h.acknowledgeBacklog)
}

func (h *Handler) authenticatedUser(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	accessToken, err := httpx.GetBearerToken(r.Header)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "Missing or malformed authorization header.", err)
		return uuid.Nil, false
	}
	userID, err := authkit.ValidateAccessToken(accessToken, h.jwtSecret)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "Invalid or expired access token.", err)
		return uuid.Nil, false
	}
	return userID, true
}

func (h *Handler) JoinHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.authenticatedUser(w, r)
	if !ok {
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxJoinBodyBytes+1))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Failed to read request body.", err)
		return
	}
	if len(body) > maxJoinBodyBytes {
		httpx.WriteError(w, http.StatusBadRequest, "Request body too large.", errors.New("join payload too large"))
		return
	}

	var params struct {
		Name string `json:"name"`
	}
	if err := events.DecodeJSON(body, &params); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Malformed channel join body.", err)
		return
	}

	channel, err := h.channels.Join(r.Context(), userID, params.Name)
	if err != nil {
		if errors.Is(err, ErrEmptyChannelName) {
			httpx.WriteError(w, http.StatusBadRequest, "Channel name cannot be empty.", err)
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "Could not join channel.", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, channel)
}
