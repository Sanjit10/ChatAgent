// Package delivery owns durable message persistence and live fan-out triggering.
package delivery

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
)

var ErrInvalidSubmission = errors.New("invalid submitted message")

type Repository interface {
	PersistMessage(ctx context.Context, submitted events.SubmitMessage) (events.MessagePersisted, error)
	ConfirmDelivery(ctx context.Context, receipt events.DeliveryReceipt) error
}

type LivePublisher interface {
	Publish(ctx context.Context, persisted events.MessagePersisted) error
}

type Processor struct {
	repo   Repository
	fanout LivePublisher
}

func NewProcessor(repo Repository, fanout LivePublisher) *Processor {
	return &Processor{repo: repo, fanout: fanout}
}

func (p *Processor) Persist(ctx context.Context, submitted events.SubmitMessage) (events.MessagePersisted, error) {
	if err := submitted.Validate(); err != nil {
		return events.MessagePersisted{}, fmt.Errorf("%w: %v", ErrInvalidSubmission, err)
	}
	return p.repo.PersistMessage(ctx, submitted)
}

// PublishLive follows settlement; its failure cannot replay a committed ingestion solely for fan-out.
func (p *Processor) PublishLive(ctx context.Context, persisted events.MessagePersisted) {
	if p.fanout == nil {
		return
	}
	publishCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := p.fanout.Publish(publishCtx, persisted); err != nil {
		log.Printf("best-effort fan-out failed for message %d: %v", persisted.MessageID, err)
	}
}
