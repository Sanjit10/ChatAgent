//go:build integration

package gateway

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Sanjit10/ChatServer/internal/store"
	"github.com/Sanjit10/ChatServer/internal/testsupport"
	"github.com/google/uuid"
)

func TestConcurrentChannelResolutionAndMembershipRefresh(t *testing.T) {
	db := testsupport.Postgres(t)
	queries := store.New(db)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	type result struct {
		channel store.Channel
		err     error
	}
	results := make(chan result, 32)
	var workers sync.WaitGroup
	for range 32 {
		workers.Go(func() {
			channel, err := queries.GetOrCreateChannel(ctx, "general")
			results <- result{channel: channel, err: err}
		})
	}
	workers.Wait()
	close(results)
	ids := make(map[uuid.UUID]bool)
	for result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}
		ids[result.channel.ChannelID] = true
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
	user, err := queries.CreateUser(ctx, store.CreateUserParams{UserName: "alice", Email: "alice@example.test", PasswordHash: "test"})
	if err != nil {
		t.Fatal(err)
	}
	params := store.UpsertChannelMembershipParams{ChannelID: channel.ChannelID, UserID: user.UserID}
	if _, err := queries.UpsertChannelMembership(ctx, params); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "UPDATE channel_membership SET last_connected_at=NOW()-INTERVAL '1 hour'"); err != nil {
		t.Fatal(err)
	}
	refreshed, err := queries.UpsertChannelMembership(ctx, params)
	if err != nil || time.Since(refreshed.LastConnectedAt) > time.Minute {
		t.Fatalf("membership not refreshed: %#v, %v", refreshed, err)
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM channel_membership").Scan(&count); err != nil || count != 1 {
		t.Fatalf("membership count = %d, %v; want 1", count, err)
	}
}
