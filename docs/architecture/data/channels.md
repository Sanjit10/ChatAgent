# Channels and membership

[Data and recovery](README.md)

## Joining

A channel is a durable entity with a UUID and a unique name. Joining by name resolves or
creates that entity atomically by its unique name and upserts the authenticated user's membership.
The connection adopts the returned UUID/name only after membership succeeds; a failed change
preserves its previous valid channel. Sending before a successful join is rejected.

Membership is **ungated**: anyone can join a named channel. It records who should receive
offline backlog, not who is allowed to enter. Client routing uses the channel currently
selected on that connection.

## Activity and recipients

`channel_membership.last_connected_at` represents activity for a particular `(user, channel)`.
It is refreshed when the user connects to that channel. Eligible backlog recipients are
members active in that channel within the last 30 days.

Activity in another channel must not keep an abandoned channel's backlog alive. Active
members should not age out; the refresh policy for long-lived active sessions needs to
satisfy that invariant.

Backlog cleanup is specified in [recovery and retention](recovery.md).
Implemented gateway membership behavior is tracked in
[messaging implementation status](../implementation/messaging.md); long-lived activity-refresh and
cleanup work is tracked in [recovery status](../implementation/recovery.md).
