# ChatServer — System Design

## Learning Goals

This server is a CV capstone and learning project. The primary goals are:

- Build a pseudo-production multi-service architecture for a group chat system
- Learn **RabbitMQ** for message fan-out across service instances — this now covers *all*
  inter-service communication (see "gRPC" under Deferred below)
- Learn **WebSocket** in Go for real-time client connections
- Understand how production chat systems handle routing, session management, and offline delivery

---

## Services

| Service | Role | Process |
|---|---|---|
| `userManagement` | Signup, login, JWT access + refresh token issuance, revoke. Public HTTPS server (signup/login/refresh/revoke) + a separate internal server (health/readiness) | Separate process |
| `wsManagement` | Holds WebSocket connections from clients. Verifies JWTs **locally** (shared secret, no callback to userManagement) on connect. Publishes sent messages to RabbitMQ; consumes the fan-out exchange to deliver to its own locally-connected clients | Separate process |
| `msgDelivery` | Consumes inbound messages from RabbitMQ, persists them, builds the offline-delivery backlog, and fans the message back out for live delivery | Separate process |
| Postgres | Durable storage: users, refresh tokens, channels, channel membership, messages, undelivered-message backlog | External |
| Redis | Client adapter exists (`internal/platform/redis/`) but is **not currently used** by any service | External, idle |
| RabbitMQ | All inter-service communication. Three exchanges — see Topology below | External |

**Channels** are a real DB entity (`channel_id`, unique `channel_name`) — not an in-process lookup.
Membership (`channel_membership`) is **ungated**: anyone can join a channel by name. It exists
purely to track who should receive the offline-delivery backlog, not to control access.

---

## RabbitMQ Topology

| Exchange | Type | Purpose | Consumers |
|---|---|---|---|
| `client_messages` | direct | Ingestion: `wsManagement` → `msgDelivery` | Single queue, competing consumers (each message processed exactly once) |
| `messages` | topic (`messages.*`) | Fan-out: `msgDelivery` → every `wsManagement` instance | Each instance declares its **own** exclusive, transient, server-named queue at startup — a shared/fixed queue name here would turn this into competing consumers instead of fan-out |
| `message_dlx` | topic (`#`) | Catches nacked-without-requeue messages from either of the above | One durable queue, catch-all binding |

---

## Architecture Diagram

```
              Browser Client
                    |
  HTTPS: signup / login / refresh / revoke
                    v
+----------------------------------------+
|             userManagement             |
|        (public + internal API)         |
+----------------------------------------+
                    |
  issues JWT access token + refresh token
                    v
Postgres: users, refresh_token

              Browser Client
                    |
  WSS + JWT (verified locally, no callback)
                    v
+----------------------------------------+
|              wsManagement              |
| (one process per instance, N replicas) |
+----------------------------------------+
                    |
  send_message
                    v
+----------------------------------------+
|            client_messages             |
|           (direct exchange)            |
+----------------------------------------+
                    |
                    v
+----------------------------------------+
|              msgDelivery               |
|  1. persist message (sync, gates ack)  |
|   2. backlog row per channel member    |
|3. fan-out publish (async, best-effort) |
+----------------------------------------+
                    |
  (1) + (2) write to ->
                    v
Postgres: channels, messages,
channel_membership, undelivered_messages

  (3) publishes to ->
+----------------------------------------+
|                messages                |
|   (topic exchange, key: messages.*)    |
+----------------------------------------+
                    |
  per-instance exclusive queue -
                    v
each wsManagement instance consumes here,
matches its own local clients, delivers

+----------------------------------------+
|              message_dlx               |
|    (dead-letter, catch-all key "#")    |
+----------------------------------------+
<- nacked-without-requeue, from either exchange above

+----------------------------------------+
|                 Redis                  |
|     idle - connected, not used yet     |
+----------------------------------------+
```

---

## Message Flow

### Sending a message

1. Client sends a `send_message` WS event to its connected `wsManagement` instance.
2. `wsManagement` publishes it onto the `client_messages` direct exchange.
3. `msgDelivery` consumes it (single/competing-consumer queue — one instance handles a given message).
4. `PersistMessage` runs **synchronously**: resolves sender + channel, inserts the message row,
   then inserts one `undelivered_messages` row per channel member. Its success/failure is what
   gates the RabbitMQ ack — a persistence failure requeues or discards the ingestion message;
   a failure further down (fan-out) does not, since persistence already succeeded and the
   message is durably recorded.
5. Only after persistence succeeds, `FanOutMessage` publishes to the `messages` topic exchange
   as a background goroutine — this is a best-effort "try to deliver live" hint, not itself a
   delivery guarantee.

### Live delivery *(not yet built)*

6. Each `wsManagement` instance holds its own exclusive queue on the `messages` topic exchange
   and receives every published message.
7. It checks its own locally-connected clients for one whose channel membership matches, and
   delivers over that client's WebSocket.
8. On a successful write, it publishes a delivered-ack back so `msgDelivery` can delete the
   corresponding `undelivered_messages` row.

### Offline / reconnect delivery *(not yet built)*

- A message with no successful ack sits in `undelivered_messages` until the recipient reconnects.
- Reconnect replay is planned as a **REST endpoint** (`GET` with a `since_id`/`limit`-style
  contract), not a WebSocket payload type — pagination and retry semantics fit HTTP's
  request/response model much better than the event-based WS protocol. `messages.message_id`
  is a Postgres `SERIAL`, specifically so it can serve as a chronological cursor.
- A client dedupes by `message_id` (idempotent consumer) to handle the rare case where a live
  delivery and a backlog replay race around the same reconnect.

### Cleanup *(not yet built)*

- The 30-day rule is **per (user, channel)**, not global user activity and not flat message age:
  `channel_membership.last_connected_at` — updated whenever a user connects to that specific
  channel — is what ages out. A user active elsewhere in the app but absent from one channel
  for 30+ days has that channel's backlog purged; an active member never ages out.

---

## Connection Lifecycle

### Auth (userManagement)

1. `POST /api/signup` — argon2id-hashes the password, creates the user.
2. `POST /api/login` — verifies password, issues a JWT access token (HS256, shared secret,
   30 min TTL) and a refresh token (random hex, stored in `refresh_token`, 24h TTL).
3. `POST /api/refresh` — exchanges a valid, unrevoked, unexpired refresh token for a new access token.
4. `POST /api/revoke` — marks a refresh token's `revoked_at`, idempotently (same response whether
   the token existed or not, so as not to leak which refresh tokens are valid).

### WebSocket connect (wsManagement)

1. Client opens `GET /ws?token=<access-jwt>`.
2. `wsManagement` validates the JWT **locally** against the shared secret (`internal/token`) —
   no network call to `userManagement`.
3. Looks up the user by ID, upgrades the connection, registers the client in its local connection map.

### Disconnect

1. `wsManagement` detects the WebSocket close, removes the client from its local connection map.

---

## Inter-Service Communication

| Path | Protocol | Why |
|---|---|---|
| Client ↔ userManagement | HTTPS / JSON | Standard request/response auth flows |
| Client ↔ wsManagement | WSS | Full-duplex real-time connection |
| wsManagement → msgDelivery | RabbitMQ, direct exchange | Ingestion — exactly one consumer should process a given message |
| msgDelivery → wsManagement (all instances) | RabbitMQ, topic exchange, per-instance exclusive queues | Fan-out — every instance needs its own copy to check its own local connections |
| Either service → Postgres | SQL via sqlc | Durable persistence |

---

## Infrastructure (local dev)

RabbitMQ and all three Go processes run via `scripts/chatserver.sh` (`up`, `down`, `status`,
and `logs`). RabbitMQ uses Docker container `chat_rabbitmq`; its management UI is on `:15672`.
Postgres remains externally managed, and Redis is not started because it is unused. The process
entry points are `cmd/user-management`, `cmd/ws-management`, and `cmd/message-delivery`.

---

## Deferred / Out of Scope

- **gRPC** — originally planned for inter-service calls; dropped in favor of RabbitMQ for
  everything. One message-passing paradigm to reason about instead of two, and it's a better fit
  for the fan-out-to-every-instance requirement than a unary RPC would have been.
- **Redis-backed `userID → gatewayID` routing table** — dropped. Per-instance exclusive queues
  on the fan-out exchange, plus local filtering by channel membership, replace the need for a
  centralized routing lookup.
- **Gated channel membership** (invites/approval) — deliberately not built. `channel_membership`
  exists only to track who should receive the offline backlog, not to control who may join.
- **In-process retry/supervision of a crashed server** — each service fails fast (error channel
  → cancel → graceful shutdown → process exit) and relies on the external process
  manager/orchestrator (systemd, Docker restart policy, eventually k8s) to restart it, rather
  than hand-rolled backoff/retry logic.
- **Refresh-token rotation on every use** — kept to issue/verify/revoke; no rotation scheme yet.
- **TLS on the internal-only health/readiness port.**
- **AI agent as a permanent room member** (original idea, still deferred).
