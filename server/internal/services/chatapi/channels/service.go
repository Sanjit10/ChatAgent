// Package channels implements channel resolution and membership tracking.
package channels

import (
	"context"
	"errors"
	"strings"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/google/uuid"
)

var ErrEmptyChannelName = errors.New("channel name cannot be empty")

type Store interface {
	GetOrCreateChannel(context.Context, string) (store.Channel, error)
	UpsertChannelMembership(context.Context, store.UpsertChannelMembershipParams) (store.ChannelMembership, error)
	ListBacklog(context.Context, store.ListBacklogParams) ([]store.ListBacklogRow, error)
	AcknowledgeBacklog(context.Context, store.AcknowledgeBacklogParams) error
}

type Channel struct {
	ChannelID uuid.UUID `json:"channel_id"`
	Name      string    `json:"name"`
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) Join(ctx context.Context, userID uuid.UUID, rawName string) (Channel, error) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		return Channel{}, ErrEmptyChannelName
	}

	channel, err := s.store.GetOrCreateChannel(ctx, name)
	if err != nil {
		return Channel{}, err
	}
	if _, err := s.store.UpsertChannelMembership(ctx, store.UpsertChannelMembershipParams{
		ChannelID: channel.ChannelID,
		UserID:    userID,
	}); err != nil {
		return Channel{}, err
	}

	return Channel{
		ChannelID: channel.ChannelID,
		Name:      channel.ChannelName,
	}, nil
}
