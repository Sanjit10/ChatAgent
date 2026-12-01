# WebSocket gateway (`ws-gateway`)

[Service boundaries](README.md)

Entry point: `server/cmd/ws-gateway/`. Implementation: `server/internal/services/gateway/`,
with HTTP upgrade transport in `gateway/ws/` and RabbitMQ adapter in `gateway/broker/`.

## Connection lifecycle

1. Client resolves a channel via `chat-api` (`POST /api/channels/join`).
2. Client opens `GET /ws?token=<access-jwt>` on `WS_PUBLIC_ADDR`.
3. Gateway validates the JWT locally using `internal/shared/authkit` and the shared `JWT_SECRET` (no database lookup), upgrades the connection, and registers the session in `Hub`.
4. Client sends `subscribe_channel` with the resolved `channel_id`; gateway responds `channel_subscribed`.
5. Separate read/write goroutines handle events, outgoing messages, and ping/pong liveness.
6. Disconnect removes the session from `Hub` and releases resources.

One application writer sends outgoing events and server pings; event producers only enqueue.
Each client has **64 queued events**. Enqueue never waits for a socket: a full queue disconnects
the slow client. Every socket write has a **5-second deadline**; a write failure disconnects it.
Session registration/removal, iteration, and current subscribed `channel_id` use the `Hub` lock.

The gateway owns long-lived ingestion and per-instance fan-out channels (`RABBITMQ_URL`). Its
synchronous live consumer uses prefetch one to bound unacknowledged deliveries. On shutdown
`shared/runtime` cancels service work, shuts down HTTP intake, joins the consumer, closes and
joins WebSocket sessions via `Hub.CloseAll()`, closes publishing channels, then closes the
RabbitMQ connection. Web UI assets are served independently by `clients/web`, whose origins are
validated against `ALLOWED_ORIGINS`.

## Feature boundaries

- `ws-gateway` has zero PostgreSQL dependencies (enforced by `architecture_test.go` and `depguard`).
- Room joins and membership live in [`chat-api`](auth.md) following [channel and membership semantics](../data/channels.md).
- Message ingestion and live fan-out follow the [delivery lifecycle](../messaging/delivery.md).
- Each instance keeps only its own connected sessions and uses the
  [per-instance broker queue](../messaging/topology.md), not a centralized routing table.
- Offline replay follows the [recovery design](../data/recovery.md).
