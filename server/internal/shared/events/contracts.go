// Package events defines trusted broker commands and persisted-message events.
package events

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	SubmitType      = "message.submit"
	PersistedType   = "message.persisted"
	DeliveredType   = "message.delivered"
	MaxContentBytes = 4 * 1024
)

type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type SubmitMessage struct {
	EventID   uuid.UUID `json:"event_id"`
	SenderID  uuid.UUID `json:"sender_id"`
	ChannelID uuid.UUID `json:"channel_id"`
	Content   string    `json:"content"`
}

type MessagePersisted struct {
	EventID    uuid.UUID `json:"event_id"`
	MessageID  int32     `json:"message_id"`
	SenderID   uuid.UUID `json:"sender_id"`
	SenderName string    `json:"sender_name"`
	ChannelID  uuid.UUID `json:"channel_id"`
	Content    string    `json:"content"`
	SentAt     time.Time `json:"sent_at"`
}

type DeliveryReceipt struct {
	MessageID int32     `json:"message_id"`
	UserID    uuid.UUID `json:"user_id"`
}

func (r DeliveryReceipt) validate() error {
	if r.MessageID <= 0 || r.UserID == uuid.Nil {
		return errors.New("delivery receipts require a positive message_id and nonzero user_id")
	}
	return nil
}

func ValidateContent(content string) error {
	if !utf8.ValidString(content) || strings.TrimSpace(content) == "" || len(content) > MaxContentBytes {
		return errors.New("content must be nonempty UTF-8 text of at most 4096 bytes")
	}
	return nil
}

func (m SubmitMessage) Validate() error {
	if m.EventID == uuid.Nil || m.SenderID == uuid.Nil || m.ChannelID == uuid.Nil {
		return errors.New("event_id, sender_id, and channel_id must be nonzero UUIDs")
	}
	return ValidateContent(m.Content)
}

func (m MessagePersisted) Validate() error {
	if err := (SubmitMessage{m.EventID, m.SenderID, m.ChannelID, m.Content}).Validate(); err != nil {
		return err
	}
	if m.MessageID <= 0 || strings.TrimSpace(m.SenderName) == "" || m.SentAt.IsZero() {
		return errors.New("persisted messages require message_id, sender_name, and sent_at")
	}
	return nil
}

// DecodeJSON rejects unknown fields and trailing JSON values at a trust boundary.
func DecodeJSON(body []byte, target any) error {
	if !utf8.Valid(body) {
		return errors.New("expected UTF-8 JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("expected one JSON value")
	}
	return nil
}

func encode(kind string, payload any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Type: kind, Payload: body})
}

func decode(body []byte, kind string, target any) error {
	var envelope Envelope
	if err := DecodeJSON(body, &envelope); err != nil {
		return err
	}
	if envelope.Type != kind {
		return fmt.Errorf("unsupported event type %q; expected %q", envelope.Type, kind)
	}
	return DecodeJSON(envelope.Payload, target)
}

func EncodeSubmission(m SubmitMessage) ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return encode(SubmitType, m)
}

func DecodeSubmission(body []byte) (SubmitMessage, error) {
	var m SubmitMessage
	if err := decode(body, SubmitType, &m); err != nil {
		return m, err
	}
	return m, m.Validate()
}

func EncodePersisted(m MessagePersisted) ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return encode(PersistedType, m)
}

func DecodePersisted(body []byte) (MessagePersisted, error) {
	var m MessagePersisted
	if err := decode(body, PersistedType, &m); err != nil {
		return m, err
	}
	return m, m.Validate()
}

func EncodeReceipt(receipt DeliveryReceipt) ([]byte, error) {
	if err := receipt.validate(); err != nil {
		return nil, err
	}
	return encode(DeliveredType, receipt)
}

func DecodeReceipt(body []byte) (DeliveryReceipt, error) {
	var receipt DeliveryReceipt
	if err := decode(body, DeliveredType, &receipt); err != nil {
		return receipt, err
	}
	return receipt, receipt.validate()
}
