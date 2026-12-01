//go:build integration

package channels

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/shared/store"
	"github.com/Sanjit10/ChatAgent/server/internal/testsupport"
	"github.com/google/uuid"
)

func TestConcurrentChannelResolutionAndMembershipRefresh(t *testing.T) {
	db := testsupport.Postgres(t)
	queries := store.New(db)
	svc := NewService(NewPostgresStore(queries))
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	user, err := queries.CreateUser(ctx, store.CreateUserParams{
		UserName:     "alice",
		Email:        "alice@example.test",
		PasswordHash: "test",
	})
	if err != nil {
		t.Fatal(err)
	}

	type result struct {
		channel Channel
		err     error
	}
	results := make(chan result, 32)
	var workers sync.WaitGroup
	for range 32 {
		workers.Go(func() {
			channel, err := svc.Join(ctx, user.UserID, "general")
			results <- result{channel: channel, err: err}
		})
	}
	workers.Wait()
	close(results)

	ids := make(map[uuid.UUID]bool)
	for res := range results {
		if res.err != nil {
			t.Fatal(res.err)
		}
		ids[res.channel.ChannelID] = true
	}
	if len(ids) != 1 {
		t.Fatalf("concurrent joins resolved %d different channel IDs", len(ids))
	}

	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM Channels WHERE channel_name='general'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("channel count = %d, %v; want 1", count, err)
	}

	channel, err := queries.GetChannelByName(ctx, "general")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "UPDATE channel_membership SET last_connected_at=NOW()-INTERVAL '1 hour'"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Join(ctx, user.UserID, "general"); err != nil {
		t.Fatal(err)
	}
	refreshed, err := queries.UpsertChannelMembership(ctx, store.UpsertChannelMembershipParams{
		ChannelID: channel.ChannelID,
		UserID:    user.UserID,
	})
	if err != nil || time.Since(refreshed.LastConnectedAt) > time.Minute {
		t.Fatalf("membership not refreshed: %#v, %v", refreshed, err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM channel_membership").Scan(&count); err != nil || count != 1 {
		t.Fatalf("membership count = %d, %v; want 1", count, err)
	}
}
