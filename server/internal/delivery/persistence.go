package delivery

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Sanjit10/ChatServer/internal/message"
	"github.com/Sanjit10/ChatServer/internal/store"
	"github.com/google/uuid"
)

func (s *Service) persistMessage(ctx context.Context, submitted message.SubmitMessage) (persisted message.MessagePersisted, err error) {
	if err := submitted.Validate(); err != nil {
		return persisted, fmt.Errorf("%w: %v", ErrInvalidSubmission, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return persisted, err
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	queries := store.New(tx)

	saved, err := queries.GetMessageByEventID(ctx, submitted.EventID)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := queries.GetUserByID(ctx, submitted.SenderID); err != nil {
			return persisted, existenceError("sender", err)
		}
		if _, err := queries.GetChannelByID(ctx, submitted.ChannelID); err != nil {
			return persisted, existenceError("channel", err)
		}
		saved, err = queries.CreateMessage(ctx, store.CreateMessageParams{
			EventID: submitted.EventID, ChannelID: submitted.ChannelID,
			UserID: uuid.NullUUID{UUID: submitted.SenderID, Valid: true}, Content: submitted.Content,
		})
		if errors.Is(err, sql.ErrNoRows) {
			// A concurrent insert may have committed after our first read.
			saved, err = queries.GetMessageByEventID(ctx, submitted.EventID)
		} else if err == nil {
			err = queries.CreateMessageBacklog(ctx, store.CreateMessageBacklogParams{
				MessageID: saved.MessageID, ChannelID: saved.ChannelID,
			})
		}
	}
	if err != nil {
		return persisted, err
	}
	if !saved.UserID.Valid {
		return persisted, fmt.Errorf("%w: saved sender no longer exists", ErrInvalidSubmission)
	}
	sender, err := queries.GetUserByID(ctx, saved.UserID.UUID)
	if err != nil {
		return persisted, existenceError("saved sender", err)
	}
	persisted = message.MessagePersisted{
		EventID: saved.EventID, MessageID: saved.MessageID, SenderID: saved.UserID.UUID,
		SenderName: sender.UserName, ChannelID: saved.ChannelID, Content: saved.Content, SentAt: saved.SentAt,
	}
	if err := persisted.Validate(); err != nil {
		return persisted, fmt.Errorf("%w: invalid persisted facts: %v", ErrInvalidSubmission, err)
	}
	if err := tx.Commit(); err != nil {
		return persisted, err
	}
	return persisted, nil
}

func existenceError(entity string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %s does not exist", ErrInvalidSubmission, entity)
	}
	return err
}
