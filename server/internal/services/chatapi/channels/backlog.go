package channels

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/httpx"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/google/uuid"
)

const (
	defaultBacklogLimit = 50
	maxBacklogLimit     = 100
	maxBacklogAckBytes  = 4 * 1024
)

type backlogMessage struct {
	MessageID  int32         `json:"message_id"`
	EventID    uuid.UUID     `json:"event_id"`
	SenderID   uuid.NullUUID `json:"sender_id"`
	SenderName string        `json:"sender_name"`
	ChannelID  uuid.UUID     `json:"channel_id"`
	Content    string        `json:"content"`
	SentAt     time.Time     `json:"sent_at"`
}

type backlogPage struct {
	Messages    []backlogMessage `json:"messages"`
	NextSinceID *int32           `json:"next_since_id"`
}

func (s *Service) backlogPage(ctx context.Context, userID, channelID uuid.UUID, sinceID, limit int32) (backlogPage, error) {
	rows, err := s.store.ListBacklog(ctx, store.ListBacklogParams{
		UserID: userID, ChannelID: channelID, SinceID: sinceID, PageSize: limit + 1,
	})
	if err != nil {
		return backlogPage{}, err
	}
	var page backlogPage
	if len(rows) > int(limit) {
		rows = rows[:limit]
		page.NextSinceID = &rows[len(rows)-1].MessageID
	}
	page.Messages = make([]backlogMessage, 0, len(rows))
	for _, row := range rows {
		page.Messages = append(page.Messages, backlogMessage(row))
	}
	return page, nil
}

func (s *Service) acknowledgeBacklog(ctx context.Context, userID, channelID uuid.UUID, ids []int32) error {
	return s.store.AcknowledgeBacklog(ctx, store.AcknowledgeBacklogParams{
		UserID: userID, ChannelID: channelID, MessageIds: ids,
	})
}

func (h *Handler) backlogRecipient(w http.ResponseWriter, r *http.Request) (userID, channelID uuid.UUID, ok bool) {
	userID, ok = h.authenticatedUser(w, r)
	if !ok {
		return userID, uuid.Nil, false
	}
	channelID, err := uuid.Parse(r.PathValue("channel_id"))
	if err != nil || channelID == uuid.Nil {
		httpx.WriteError(w, http.StatusBadRequest, "Invalid channel_id.", err)
		return userID, uuid.Nil, false
	}
	return userID, channelID, true
}

func (h *Handler) listBacklog(w http.ResponseWriter, r *http.Request) {
	userID, channelID, ok := h.backlogRecipient(w, r)
	if !ok {
		return
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Malformed backlog query.", err)
		return
	}
	sinceID, limit := int64(0), int64(defaultBacklogLimit)
	for name, values := range query {
		if len(values) != 1 {
			httpx.WriteError(w, http.StatusBadRequest, "Backlog parameters must not repeat.", nil)
			return
		}
		value, err := strconv.ParseInt(values[0], 10, 32)
		switch {
		case err == nil && name == "since_id" && value >= 0:
			sinceID = value
		case err == nil && name == "limit" && value >= 1 && value <= maxBacklogLimit:
			limit = value
		default:
			httpx.WriteError(w, http.StatusBadRequest, "Expected since_id >= 0 and limit between 1 and 100.", err)
			return
		}
	}
	page, err := h.channels.backlogPage(r.Context(), userID, channelID, int32(sinceID), int32(limit))
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "Could not load backlog.", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) acknowledgeBacklog(w http.ResponseWriter, r *http.Request) {
	userID, channelID, ok := h.backlogRecipient(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBacklogAckBytes))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Could not read backlog acknowledgment.", err)
		return
	}
	var input struct {
		MessageIDs []int32 `json:"message_ids"`
	}
	if err := events.DecodeJSON(body, &input); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Malformed backlog acknowledgment.", err)
		return
	}
	if len(input.MessageIDs) == 0 || len(input.MessageIDs) > maxBacklogLimit {
		httpx.WriteError(w, http.StatusBadRequest, "Expected between 1 and 100 message IDs.", nil)
		return
	}
	for _, id := range input.MessageIDs {
		if id <= 0 {
			httpx.WriteError(w, http.StatusBadRequest, "Message IDs must be positive integers.", nil)
			return
		}
	}
	if err := h.channels.acknowledgeBacklog(r.Context(), userID, channelID, input.MessageIDs); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "Could not acknowledge backlog.", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
