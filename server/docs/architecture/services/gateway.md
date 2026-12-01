# WebSocket gateway

[Service boundaries](README.md)

Entry point: `cmd/ws-management/`. Implementation: `internal/gateway/`.

## Connection lifecycle

1. Client opens `GET /ws?token=<access-jwt>`.
2. Gateway validates the JWT locally using `internal/token` and the shared secret.
3. Gateway loads the user by ID, upgrades the connection, and registers the local client.
4. Separate read/write goroutines handle events, outgoing messages, and ping/pong liveness.
5. Disconnect removes the client from the local connection map and releases resources.

One application writer sends outgoing events and server pings; event producers only enqueue.
Each client has **64 queued events**. Enqueue never waits for a socket: a full queue disconnects
the slow client. Every socket write has a **5-second deadline**; a write failure disconnects it.
Client registration/removal, iteration, and current channel identity use the manager lock.

The gateway owns long-lived ingestion and per-instance fan-out channels. Its synchronous
live consumer uses prefetch one to bound unacknowledged deliveries. On shutdown the process
cancels service work and stops HTTP intake, joins the consumer, closes and joins WebSocket workers,
closes publishing channels, then closes the RabbitMQ connection and database pool.
Web UI assets are served independently by the standalone `ChatWebUI` project, whose origins are
validated against `ALLOWED_ORIGINS`.

## Feature boundaries

- Room joins follow [channel and membership semantics](../data/channels.md).
- Message ingestion and live fan-out follow the [delivery lifecycle](../messaging/delivery.md).
- Each instance keeps only its own connected clients and uses the
  [per-instance broker queue](../messaging/topology.md), not a centralized routing table.
- Offline replay follows the [recovery design](../data/recovery.md).

The live path is wired and tested; [messaging implementation status](../implementation/messaging.md)
distinguishes completed behavior from the still-unimplemented receipts and offline replay.
