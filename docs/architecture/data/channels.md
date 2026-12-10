# Channels and membership

[Data and recovery](README.md)

## Joining

Membership is **ungated**. [HTTP join](../../../contracts/http-api.md#post-apichannelsjoin)
resolves or creates a channel by unique name, then upserts the authenticated user's membership.
The client uses the returned UUID to [subscribe](../../../contracts/ws-events.md#subscribe_channel)
on its socket. An HTTP join failure leaves the existing subscription alone. Membership drives
offline backlog, not access control.

## Activity and recipients

`channel_membership.last_connected_at` represents activity for a particular `(user, channel)`.
HTTP join refreshes it; a WebSocket subscription does not. Eligible backlog recipients are
members active in that channel within the last 30 days.

Activity in another channel must not keep an abandoned channel's backlog alive. Active
members should not age out; the refresh policy for long-lived active sessions needs to
satisfy that invariant.

See [retention design](recovery.md#retention) and [recovery status](../implementation/recovery.md).
