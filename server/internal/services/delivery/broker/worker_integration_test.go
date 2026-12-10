//go:build integration

package broker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/services/delivery"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/events"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/rabbitmq"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/Sanjit10/ChatAgent/server/internal/testsupport"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func seedSubmission(t *testing.T, db *sql.DB) events.SubmitMessage {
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
	return events.SubmitMessage{EventID: uuid.New(), SenderID: sender, ChannelID: channel.ChannelID, Content: "hello"}
}

func brokerConnection(t *testing.T, url string) *amqp.Connection {
	t.Helper()
	conn, err := rabbitmq.NewConnection(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.CloseDeadline(time.Now().Add(5 * time.Second)); err != nil && !errors.Is(err, amqp.ErrClosed) {
			t.Error(err)
		}
	})
	return conn
}

func runWorker(t *testing.T, db *sql.DB, conn *amqp.Connection) (*Worker, context.CancelFunc, func() error) {
	t.Helper()
	worker, err := NewWorker(conn, delivery.NewPostgresRepository(db))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	var runErr error
	go func() {
		runErr = worker.Run(ctx)
		close(done)
	}()
	wait := func() error {
		t.Helper()
		select {
		case <-done:
			return runErr
		case <-time.After(10 * time.Second):
			t.Fatal("ingestion worker did not terminate")
			return nil
		}
	}
	t.Cleanup(func() {
		cancel()
		if err := wait(); err != nil {
			t.Logf("worker ended: %v", err)
		}
		if err := worker.Close(); err != nil {
			t.Error(err)
		}
	})
	return worker, cancel, wait
}

func getDelivery(t *testing.T, ctx context.Context, channel *amqp.Channel, queue string) amqp.Delivery {
	t.Helper()
	for {
		deliveryMsg, ok, err := channel.Get(queue, false)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			return deliveryMsg
		}
		select {
		case <-ctx.Done():
			t.Fatalf("queue %s remained empty: %v", queue, ctx.Err())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func TestIngestionDeadLettersPrefetchCancellationAndTemporaryFailure(t *testing.T) {
	db := testsupport.Postgres(t)
	submitted := seedSubmission(t, db)
	conn := brokerConnection(t, testsupport.RabbitMQ(t))
	publisher, err := rabbitmq.NewCommandPublisher(conn)
	if err != nil {
		t.Fatal(err)
	}
	channel, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	// Uncertain ack must terminate delivery handling only after durable commit.
	ackFailure := errors.New("ack failed")
	acker := &failingAcker{ackErr: ackFailure}
	ackTestWorker := &Worker{processor: delivery.NewProcessor(delivery.NewPostgresRepository(db), nil)}
	ackSubmission := submitted
	ackSubmission.EventID = uuid.New()
	ackBody, err := events.EncodeSubmission(ackSubmission)
	if err != nil {
		t.Fatal(err)
	}
	err = ackTestWorker.handleDelivery(ctx, amqp.Delivery{Body: ackBody, Acknowledger: acker})
	if !errors.Is(err, ackFailure) || !acker.acked || acker.nacked {
		t.Fatalf("uncertain ack was not terminal: %v, %#v", err, acker)
	}
	var ackCount int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Messages WHERE event_id=$1", ackSubmission.EventID).Scan(&ackCount); err != nil || ackCount != 1 {
		t.Fatalf("ack happened before durable commit: %d, %v", ackCount, err)
	}

	worker, stop, wait := runWorker(t, db, conn)

	// A failed live publisher must not nack committed ingestion or stop durable intake.
	if err := worker.fanout.Close(); err != nil {
		t.Fatal(err)
	}
	if err := publisher.Publish(ctx, submitted); err != nil {
		t.Fatal(err)
	}
	for {
		var count int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Messages WHERE event_id=$1", submitted.EventID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 1 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(20 * time.Millisecond):
		}
	}
	for _, body := range []string{"not JSON", `{"type":"unsupported","payload":{}}`} {
		if err := channel.PublishWithContext(ctx, rabbitmq.MessageCommandsExchangeName, rabbitmq.SubmitMessageRoutingKey, false, false, amqp.Publishing{Body: []byte(body)}); err != nil {
			t.Fatal(err)
		}
		invalid := getDelivery(t, ctx, channel, rabbitmq.DeadLetterQueueName)
		if string(invalid.Body) != body || invalid.RoutingKey != rabbitmq.SubmitMessageRoutingKey {
			t.Fatalf("malformed/invalid contract did not dead-letter: %#v", invalid)
		}
		if err := invalid.Ack(false); err != nil {
			t.Fatal(err)
		}
	}
	unknown := submitted
	unknown.EventID, unknown.ChannelID = uuid.New(), uuid.New()
	if err := publisher.Publish(ctx, unknown); err != nil {
		t.Fatal(err)
	}
	invalid := getDelivery(t, ctx, channel, rabbitmq.DeadLetterQueueName)
	if got, err := events.DecodeSubmission(invalid.Body); err != nil || got.EventID != unknown.EventID {
		t.Fatalf("permanently invalid event did not dead-letter: %#v, %v", got, err)
	}
	if err := invalid.Ack(false); err != nil {
		t.Fatal(err)
	}

	blocker, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := blocker.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			t.Error(err)
		}
	})
	if _, err := blocker.ExecContext(ctx, "LOCK TABLE Messages IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		submitted.EventID = uuid.New()
		if err := publisher.Publish(ctx, submitted); err != nil {
			t.Fatal(err)
		}
	}
	for {
		var blocked int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM pg_stat_activity WHERE wait_event_type='Lock' AND lower(query) LIKE '%messages%'").Scan(&blocked); err != nil {
			t.Fatal(err)
		}
		if blocked > 0 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("worker never entered the blocked transaction")
		case <-time.After(20 * time.Millisecond):
		}
	}
	queue, err := channel.QueueDeclarePassive(rabbitmq.PersistMessageQueueName, true, false, false, false, nil)
	if err != nil || queue.Messages != 2 || queue.Consumers != 1 {
		t.Fatalf("prefetch-one invariant = %#v, %v", queue, err)
	}
	stop()
	if err := wait(); err != nil {
		t.Fatalf("cancel worker: %v", err)
	}
	if err := blocker.Rollback(); err != nil {
		t.Fatal(err)
	}
	redelivered := false
	for range 3 {
		deliveryMsg := getDelivery(t, ctx, channel, rabbitmq.PersistMessageQueueName)
		redelivered = redelivered || deliveryMsg.Redelivered
		var count int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Messages WHERE event_id=$1", deliveryMsg.MessageId).Scan(&count); err != nil || count != 0 {
			t.Fatalf("cancelled transaction committed: %d, %v", count, err)
		}
		if err := deliveryMsg.Ack(false); err != nil {
			t.Fatal(err)
		}
	}
	if !redelivered {
		t.Fatal("work was acknowledged before commit instead of requeued on cancellation")
	}
	if err := worker.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	_, _, failed := runWorker(t, db, conn)
	submitted.EventID = uuid.New()
	if err := publisher.Publish(ctx, submitted); err != nil {
		t.Fatal(err)
	}
	if err := failed(); err == nil || !strings.Contains(err.Error(), "temporary persistence failure") {
		t.Fatalf("database outage did not terminate the worker: %v", err)
	}
	pending := getDelivery(t, ctx, channel, rabbitmq.PersistMessageQueueName)
	if pending.MessageId != submitted.EventID.String() || !pending.Redelivered {
		t.Fatalf("temporary failure lost the submitted event: %#v", pending)
	}
	if err := pending.Ack(false); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := channel.Get(rabbitmq.DeadLetterQueueName, true); err != nil || ok {
		t.Fatalf("temporary failure became a dead letter: %t, %v", ok, err)
	}
}

func TestReceiptsRetryWithoutClearingOtherBacklog(t *testing.T) {
	db := testsupport.Postgres(t)
	conn := brokerConnection(t, testsupport.RabbitMQ(t))
	publisher, err := rabbitmq.NewCommandPublisher(conn)
	if err != nil {
		t.Fatal(err)
	}
	channel, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	repo := delivery.NewPostgresRepository(db)
	submitted := seedSubmission(t, db)
	first, err := repo.PersistMessage(ctx, submitted)
	if err != nil {
		t.Fatal(err)
	}
	submitted.EventID = uuid.New()
	second, err := repo.PersistMessage(ctx, submitted)
	if err != nil {
		t.Fatal(err)
	}
	receipt := events.DeliveryReceipt{MessageID: first.MessageID, UserID: submitted.SenderID}
	backlog := func(messageID int32, count int, pending bool) {
		t.Helper()
		for {
			var got int
			var senderPending bool
			if err := db.QueryRowContext(ctx, `SELECT count(*), count(*) FILTER (WHERE user_id=$2) > 0
FROM undelivered_messages WHERE message_id=$1`, messageID, receipt.UserID).Scan(&got, &senderPending); err != nil {
				t.Fatal(err)
			}
			if got == count && senderPending == pending {
				return
			}
			select {
			case <-ctx.Done():
				t.Fatalf("message %d backlog: count=%d sender pending=%t; want %d, %t", messageID, got, senderPending, count, pending)
			case <-time.After(20 * time.Millisecond):
			}
		}
	}

	if err := channel.QueueUnbind(rabbitmq.DeliveryReceiptQueueName, rabbitmq.DeliveryReceiptRoutingKey, rabbitmq.MessageCommandsExchangeName, nil); err != nil {
		t.Fatal(err)
	}
	if err := publisher.PublishReceipt(ctx, receipt); !errors.Is(err, rabbitmq.ErrUnroutable) {
		t.Fatalf("missing receipt route: %v; want unroutable", err)
	}
	backlog(first.MessageID, 2, true)
	if err := channel.QueueBind(rabbitmq.DeliveryReceiptQueueName, rabbitmq.DeliveryReceiptRoutingKey, rabbitmq.MessageCommandsExchangeName, false, nil); err != nil {
		t.Fatal(err)
	}

	_, _, wait := runWorker(t, db, conn)
	submissionConsumers := func(want int) {
		t.Helper()
		queue, err := channel.QueueDeclarePassive(rabbitmq.PersistMessageQueueName, true, false, false, false, nil)
		if err != nil || queue.Consumers != want {
			t.Fatalf("submission consumers = %d, %v; want %d", queue.Consumers, err, want)
		}
	}
	submissionConsumers(1)
	if _, err := db.ExecContext(ctx, `
CREATE FUNCTION reject_test_receipt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'simulated receipt failure'; END $$;
CREATE TRIGGER reject_test_receipt BEFORE DELETE ON undelivered_messages
FOR EACH ROW EXECUTE FUNCTION reject_test_receipt();`); err != nil {
		t.Fatal(err)
	}
	if err := publisher.PublishReceipt(ctx, receipt); err != nil {
		t.Fatal(err)
	}
	if err := wait(); err == nil || !strings.Contains(err.Error(), "simulated receipt failure") {
		t.Fatalf("receipt failure did not stop the worker: %v", err)
	}
	submissionConsumers(0)
	backlog(first.MessageID, 2, true)
	pending := getDelivery(t, ctx, channel, rabbitmq.DeliveryReceiptQueueName)
	if got, err := events.DecodeReceipt(pending.Body); err != nil || got != receipt || !pending.Redelivered || pending.DeliveryMode != amqp.Persistent {
		t.Fatalf("receipt was not durably requeued: %+v, %v (delivery: %+v)", got, err, pending)
	}
	if _, err := db.ExecContext(ctx, "DROP TRIGGER reject_test_receipt ON undelivered_messages"); err != nil {
		t.Fatal(err)
	}
	if err := pending.Nack(false, true); err != nil {
		t.Fatal(err)
	}
	runWorker(t, db, conn)
	backlog(first.MessageID, 1, false)
	backlog(second.MessageID, 2, true)
	if err := publisher.PublishReceipt(ctx, receipt); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		fmt.Sprintf(`{"type":"message.delivered","payload":{"message_id":0,"user_id":%q}}`, receipt.UserID),
		fmt.Sprintf(`{"type":"message.delivered","payload":{"message_id":%d,"user_id":%q}}`, first.MessageID, uuid.Nil),
	} {
		if err := channel.PublishWithContext(ctx, rabbitmq.MessageCommandsExchangeName, rabbitmq.DeliveryReceiptRoutingKey, true, false, amqp.Publishing{Body: []byte(body)}); err != nil {
			t.Fatal(err)
		}
		invalid := getDelivery(t, ctx, channel, rabbitmq.DeadLetterQueueName)
		if string(invalid.Body) != body || invalid.RoutingKey != rabbitmq.DeliveryReceiptRoutingKey {
			t.Fatalf("invalid receipt did not dead-letter: %+v", invalid)
		}
		if err := invalid.Ack(false); err != nil {
			t.Fatal(err)
		}
	}
	backlog(first.MessageID, 1, false)
	backlog(second.MessageID, 2, true)
	receipt.MessageID = second.MessageID
	if err := publisher.PublishReceipt(ctx, receipt); err != nil {
		t.Fatal(err)
	}
	backlog(second.MessageID, 1, false)
}
