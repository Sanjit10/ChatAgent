# WebSocket gateway (`ws-gateway`)

[Service boundaries](README.md) · [WebSocket wire contract](../../../contracts/ws-events.md)

The gateway validates the access JWT locally and requires an origin in `ALLOWED_ORIGINS`.
It keeps only local sessions and no PostgreSQL dependency; `server/architecture_test.go`
and `depguard` enforce that boundary. [HTTP joins](../data/channels.md) belong to `chat-api`.

## Internal readiness

When `WS_INTERNAL_ADDR` is set, `GET /health` returns `200 OK` (`OK`) if the RabbitMQ
connection and both the command publisher and live consumer channels are open, or
`503 Service Unavailable` otherwise. It uses local AMQP state, so network failures may
not be reflected until RabbitMQ's heartbeat detects them. The probe does not publish messages.

## Backpressure and shutdown

One application writer per session sends events and pings. Producers only enqueue; a full
**64-event queue** or a failed socket write disconnects the client. Writes have a **5-second
deadline**. The writer hands off live receipts without waiting for the broker. The `Hub` lock
protects registration, iteration, and subscription changes.

On shutdown, stop HTTP intake and join the [live consumer](../messaging/topology.md) and receipt
publisher loop. Close and join upgraded sessions before closing RabbitMQ resources. HTTP
shutdown alone does not close WebSockets.
