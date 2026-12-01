# Offline recovery and retention

[Data and recovery](README.md)

These are intended features, not current endpoints or jobs. Implementation gaps and open
contract decisions live in [recovery status](../implementation/recovery.md).

## Reconnect replay

A saved message without a successful recipient receipt remains in `undelivered_messages`.
On reconnect, the client retrieves missed messages through an authenticated REST `GET`
endpoint with a `since_id`/`limit`-style pagination contract, rather than a new WebSocket
payload type. HTTP suits pagination and request/retry semantics.

Replay is scoped to the requesting user's backlog, with channel filtering as required.
Saved `message_id` values identify messages for pagination and client deduplication.
The client deduplicates live and replay responses by that ID because the two paths may race
around reconnect.

Fetching a page is not itself proof of delivery. Endpoint placement, exact response/cursor
semantics, and the replay receipt contract still need a decision.

## Retention

The 30-day rule applies to **each `(user, channel)`**, using the activity definition in
[channel semantics](channels.md). Purge that recipient's backlog for a channel abandoned
for more than 30 days.

Do not base cleanup on global user activity or flat message age. An active member never
ages out merely because a particular message is old. This rule concerns backlog deletion,
not deletion of all message history.
