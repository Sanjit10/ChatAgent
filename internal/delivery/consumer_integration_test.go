//go:build integration

package delivery

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Sanjit10/ChatServer/internal/message"
	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	"github.com/Sanjit10/ChatServer/internal/testsupport"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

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

func runWorker(t *testing.T, db *sql.DB, conn *amqp.Connection) (*Service, context.CancelFunc, func() error) {
	t.Helper()
	service, err := NewService(db, conn)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	var runErr error
	go func() {
		runErr = service.Run(ctx)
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
		if err := service.Close(); err != nil {
			t.Error(err)
		}
	})
	return service, cancel, wait
}

func getDelivery(t *testing.T, ctx context.Context, channel *amqp.Channel, queue string) amqp.Delivery {
	t.Helper()
	for {
		delivery, ok, err := channel.Get(queue, false)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			return delivery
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
	publisher, err := rabbitmq.NewIngestionPublisher(conn)
	if err != nil {
		t.Fatal(err)
	}
	channel, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	service, stop, wait := runWorker(t, db, conn)

	// A failed live publisher must not nack committed ingestion or stop durable intake.
	if err := service.fanout.Close(); err != nil {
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
	if got, err := message.DecodeSubmission(invalid.Body); err != nil || got.EventID != unknown.EventID {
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
		delivery := getDelivery(t, ctx, channel, rabbitmq.PersistMessageQueueName)
		redelivered = redelivered || delivery.Redelivered
		var count int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Messages WHERE event_id=$1", delivery.MessageId).Scan(&count); err != nil || count != 0 {
			t.Fatalf("cancelled transaction committed: %d, %v", count, err)
		}
		if err := delivery.Ack(false); err != nil {
			t.Fatal(err)
		}
	}
	if !redelivered {
		t.Fatal("work was acknowledged before commit instead of requeued on cancellation")
	}
	if err := service.Close(); err != nil {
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
