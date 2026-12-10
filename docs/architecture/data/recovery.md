# Offline recovery and retention

[Data and recovery](README.md)

See [recovery status](../implementation/recovery.md) for coverage and remaining work.

## Reconnect replay

A saved message awaiting receipt remains in `undelivered_messages`. `chat-api` serves the
recipient's backlog for the rejoined channel via a [paginated REST GET](../../../contracts/http-api.md#get-apichannelschannel_idbacklog),
not a new WebSocket event. Starting replay after the gateway confirms the subscription keeps
live delivery active while catch-up runs.

The web client shares `message_id` deduplication across live and replay arrivals. It advances
pagination from the replay response, not from live IDs, so a newer live message cannot skip an
older missed one. Fetching does not clear backlog: the client [acknowledges exact page IDs](../../../contracts/http-api.md#post-apichannelschannel_idbacklogack)
after processing them, including messages it already displayed live. This is separate from
planned [socket-write receipts](../messaging/delivery.md#planned-receipts).

## Retention

The 30-day rule applies to **each `(user, channel)`**, using the activity definition in
[channel semantics](channels.md). Purge that recipient's backlog for a channel abandoned
for more than 30 days.

Do not base cleanup on global user activity or flat message age. An active member never
ages out merely because a particular message is old. This rule concerns backlog deletion,
not deletion of all message history.
