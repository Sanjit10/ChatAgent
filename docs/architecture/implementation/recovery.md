# Recovery implementation status

[Implementation status](README.md) · [Intended recovery design](../data/recovery.md)

## Present

[HTTP joins](../data/channels.md#activity-and-recipients) refresh membership activity. The browser
can reconnect and deduplicate live events, but does not retrieve backlog.

## Missing implementation and open decisions

- Replay needs a backlog query, an API owner and cursor contract, and an acknowledgment
  that does not treat a page fetch as delivery.
- Long-lived sessions need an activity-refresh policy for `last_connected_at`.
- Retention needs a purge query and a job owner and schedule.

Verify replay across missed messages, live duplicates, and recipient isolation; verify cleanup
against channel-specific activity, long-lived sessions, and the [retention cutoff](../data/recovery.md#retention).
