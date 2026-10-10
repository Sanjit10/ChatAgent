//go:build integration

package delivery

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/Sanjit10/ChatServer/internal/message"
	"github.com/Sanjit10/ChatServer/internal/store"
	"github.com/Sanjit10/ChatServer/internal/testsupport"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func seedSubmission(t *testing.T, db *sql.DB) message.SubmitMessage {
	t.Helper()
	queries := store.New(db)
	ctx := t.Context()
	channel, err := queries.GetOrCreateChannel(ctx, "general")
	if err != nil {
		t.Fatal(err)
	}
	var sender uuid.UUID
	for _, name := range []string{"alice", "bob", "stale"} {
		user, err := queries.CreateUser(ctx, store.CreateUserParams{UserName: name, Email: name + "@example.test", PasswordHash: "test"})
		if err != nil {
			t.Fatal(err)
		}
		if sender == uuid.Nil {
			sender = user.UserID
		}
		if _, err := queries.UpsertChannelMembership(ctx, store.UpsertChannelMembershipParams{ChannelID: channel.ChannelID, UserID: user.UserID}); err != nil {
			t.Fatal(err)
		}
		if name == "stale" {
			if _, err := db.ExecContext(ctx, "UPDATE channel_membership SET last_connected_at=NOW()-INTERVAL '31 days' WHERE user_id=$1", user.UserID); err != nil {
				t.Fatal(err)
			}
		}
	}
	return message.SubmitMessage{EventID: uuid.New(), SenderID: sender, ChannelID: channel.ChannelID, Content: "hello"}
}

func TestTransactionalPersistenceAndIdempotentRedelivery(t *testing.T) {
	db := testsupport.Postgres(t)
	service := &Service{db: db}
	submitted := seedSubmission(t, db)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `
CREATE FUNCTION reject_test_backlog() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'simulated backlog failure'; END $$;
CREATE TRIGGER reject_test_backlog BEFORE INSERT ON undelivered_messages
FOR EACH ROW EXECUTE FUNCTION reject_test_backlog();`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.persistMessage(ctx, submitted); err == nil {
		t.Fatal("backlog failure did not roll back persistence")
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Messages WHERE event_id=$1", submitted.EventID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial message survived rollback: %d, %v", count, err)
	}
	if _, err := db.ExecContext(ctx, "DROP TRIGGER reject_test_backlog ON undelivered_messages; DROP FUNCTION reject_test_backlog();"); err != nil {
		t.Fatal(err)
	}
	first, err := service.persistMessage(ctx, submitted)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM undelivered_messages WHERE message_id=$1", first.MessageID).Scan(&count); err != nil || count != 2 {
		t.Fatalf("active recipient backlog = %d, %v; want 2", count, err)
	}
	changed := submitted
	changed.Content, changed.SenderID, changed.ChannelID = "must not overwrite", uuid.New(), uuid.New()
	second, err := service.persistMessage(ctx, changed)
	if err != nil || second.MessageID != first.MessageID || second.Content != first.Content || second.SenderID != first.SenderID || !second.SentAt.Equal(first.SentAt) {
		t.Fatalf("redelivery changed persisted facts: %#v, %v", second, err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Messages WHERE event_id=$1", submitted.EventID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("redelivery message count = %d, %v", count, err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM undelivered_messages WHERE message_id=$1", first.MessageID).Scan(&count); err != nil || count != 2 {
		t.Fatalf("redelivery backlog count = %d, %v", count, err)
	}
	unknown := submitted
	unknown.EventID, unknown.ChannelID = uuid.New(), uuid.New()
	if _, err := service.persistMessage(ctx, unknown); !errors.Is(err, ErrInvalidSubmission) {
		t.Fatalf("missing channel was not a permanent invalid submission: %v", err)
	}

	ackFailure := errors.New("ack failed")
	acker := &failingAcker{ackErr: ackFailure}
	submitted.EventID = uuid.New()
	body, err := message.EncodeSubmission(submitted)
	if err != nil {
		t.Fatal(err)
	}
	err = service.handleDelivery(ctx, amqp.Delivery{Body: body, Acknowledger: acker})
	if !errors.Is(err, ackFailure) || !acker.acked || acker.nacked {
		t.Fatalf("uncertain ack was not terminal: %v, %#v", err, acker)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Messages WHERE event_id=$1", submitted.EventID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("ack happened before durable commit: %d, %v", count, err)
	}
}
