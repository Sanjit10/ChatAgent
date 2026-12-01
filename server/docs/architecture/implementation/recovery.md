# Recovery implementation status

[Implementation status](README.md) · [Intended recovery design](../data/recovery.md)

## Present

Message/backlog creation is transactional; eligible recipients are members active in that
channel within 30 days. Gateway joins refresh persisted membership activity. The browser
can reconnect a socket and deduplicates live events by saved message ID, but retrieves no backlog.

## Missing implementation

- No authenticated replay endpoint or backlog-reading query.
- No acknowledgment path for replayed messages.
- No purge query or scheduled per-channel cleanup job.
- Long-lived active sessions still need an activity-refresh policy.

## Decisions before implementation

- Which service hosts replay, and what is the exact route/response/cursor contract?
- How are replayed pages acknowledged without treating a fetch as successful delivery?
- How should long-lived channel activity refresh `last_connected_at`?
- Where and how often does the cleanup job run?

Follow [recovery/retention invariants](../data/recovery.md) rather than inventing a different
age rule. Saved-event identity and live receipts depend on the
[messaging work](messaging.md).

Tests should cover missed-message replay, live/replay deduplication, recipient isolation,
activity in different channels, long-lived activity, and the retention cutoff.
