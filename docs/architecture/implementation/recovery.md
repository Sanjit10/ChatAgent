# Recovery implementation status

[Implementation status](README.md) · [Intended recovery design](../data/recovery.md)

## Present

[HTTP joins](../data/channels.md#activity-and-recipients) refresh membership activity. In an
existing web session, reconnecting catches up the first confirmed room on the new socket. The
client shares its live deduplication state with replay, acknowledges processed pages separately,
and can retry a failed catch-up on the next reconnect. Initial login does not replay history.

[HTTP integration coverage](../../../server/internal/services/chatapi/replay_integration_test.go)
uses PostgreSQL to verify pagination, non-destructive fetches, and recipient/channel isolation
for acknowledgments. [Web session coverage](../../../clients/web/tests/chat-session.test.ts)
checks missed messages, overlap in either arrival order, retry, and stale responses.

## Missing implementation and open decisions

- Long-lived sessions need an activity-refresh policy for `last_connected_at`.
- Retention needs a purge query and a job owner and schedule. Verify cleanup against
  channel-specific activity, long-lived sessions, and the [retention cutoff](../data/recovery.md#retention).
