# ChatServer — System Design

## Learning Goals

This server is a CV capstone and learning project. The primary goals are:

- Build a pseudo-production multi-process architecture for a group chat system
- Learn **gRPC** for typed service-to-service communication
- Learn **RabbitMQ** for message fan-out across service instances
- Learn **WebSocket** in Go for real-time client connections
- Understand how production chat systems handle routing, session management, and offline delivery

---

## Services

| Service | Role | Process |
|---|---|---|
| Gateway | Holds WebSocket connections from clients, forwards inbound messages to Session Manager via gRPC, delivers outbound messages received from RabbitMQ | Separate process |
| Session Manager | Receives inbound messages, resolves recipients via Group lookup (in-process), looks up recipient gateways in Redis, publishes to RabbitMQ routing keys | Separate process |
| Postgres | Persistent message storage; used for offline delivery on reconnect | External |
| Redis | Hot key-value store for `userID → gatewayID` routing table | External |
| RabbitMQ | Message broker; Session Manager publishes to `gateway.<pod-id>` exchanges, each Gateway subscribes to its own exchange | External |

**Group Service** is not a separate process — it is an in-process function called by Session Manager to resolve which users belong to a group.

---

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                          CLIENT (TUI)                           │
└───────────────────────────┬─────────────────────────────────────┘
                            │ WebSocket
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│                    GATEWAY  (pod-1 … pod-N)                     │
│                                                                 │
│  ┌─────────────────┐     ┌───────────────────────────────────┐  │
│  │ WS Connection   │     │ RabbitMQ Consumer                 │  │
│  │ Map             │     │ queue: gateway.<pod-id>           │  │
│  │ userID → conn   │     │                                   │  │
│  └────────┬────────┘     └──────────────┬────────────────────┘  │
│           │ inbound msg                 │ outbound msg           │
│           │ (gRPC)                      │ deliver over WS        │
└───────────┼─────────────────────────────┼────────────────────────┘
            │                             │
            ▼                             │
┌─────────────────────────────────────────────────────────────────┐
│               SESSION MANAGER  (pod-1 … pod-N)                  │
│                                                                 │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ gRPC Server                                              │   │
│  │  RouteMessage(msg) → looks up group members              │   │
│  │                    → looks up gateway per user (Redis)   │   │
│  │                    → publishes to RabbitMQ               │   │
│  │                    → persists to Postgres                │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                 │
│  Group lookup: in-process function (no separate service)        │
└──────────┬───────────────────────┬──────────────────────────────┘
           │                       │
           ▼                       ▼
┌──────────────────┐   ┌───────────────────────────────────────┐
│      REDIS       │   │              RABBITMQ                 │
│                  │   │                                       │
│  userID →        │   │  exchange: gateway.pod-1              │
│  gatewayID       │   │  exchange: gateway.pod-2              │
│  (hot lookup)    │   │  …                                    │
└──────────────────┘   └───────────────────────────────────────┘
                                       │
                          (subscribed by each Gateway pod)
           ┌───────────────────────────┘
           ▼
┌──────────────────┐
│    POSTGRES      │
│                  │
│  messages table  │
│  (persistence +  │
│  offline delivery│
└──────────────────┘
```

---

## Message Flow

### Inbound (client sends a message)

1. Client sends message over WebSocket to **Gateway**
2. Gateway forwards to **Session Manager** via gRPC (`RouteMessage` RPC)
3. Session Manager calls in-process Group lookup → resolves recipient user IDs
4. Session Manager queries **Redis** → resolves `userID → gatewayID` for each recipient
5. Session Manager publishes message to `gateway.<pod-id>` on **RabbitMQ** for each recipient gateway
6. Session Manager persists message to **Postgres**

### Outbound (gateway delivers to client)

7. Each Gateway consumes from its own RabbitMQ queue (`gateway.<pod-id>`)
8. Gateway looks up the WebSocket connection for the recipient user in its local connection map
9. Gateway delivers the message over WebSocket

### Offline delivery

- On user reconnect, Gateway registers the new session with Session Manager
- Session Manager queries Postgres for undelivered messages and replays them

---

## Connection Lifecycle

### User connects

1. Client POSTs credentials to `POST /auth` on Gateway
2. Gateway validates credentials, returns a signed JWT (username claim, signed with `JWT_SECRET` from env)
3. Client opens WebSocket to `GET /ws?token=<jwt>`
4. Gateway validates JWT on upgrade, registers `userID → gatewayID` in Redis
5. Gateway stores `userID → conn` in its local connection map

### User disconnects

1. Gateway detects WebSocket close
2. Gateway removes `userID` from Redis and local connection map

---

## Inter-Service Communication

| Path | Protocol | Why |
|---|---|---|
| Client ↔ Gateway | WebSocket | Full-duplex real-time connection |
| Gateway → Session Manager | gRPC (unary RPC) | Typed contract, HTTP/2 connection reuse |
| Session Manager → Gateway | RabbitMQ | Decoupled fan-out; works across multiple Session Manager pods |
| Session Manager → Redis | Redis client | Hot key-value lookup |
| Session Manager → Postgres | SQL | Durable message persistence |

---

## Infrastructure (local dev)

Each service runs as a separate process. A `scripts/init.sh` script starts all processes and writes a `pid` → service map for process management.

Services: `gateway`, `session-manager`  
External: `redis`, `rabbitmq`, `postgres` (run via Docker Compose)

---

## Deferred / Out of Scope

- AI agent as a permanent room member (planned, deferred)
- Multi-room support in TUI (TUI currently has one chat screen)
- Token refresh / JWT expiry enforcement
- TLS between services
- Real load balancer (round-robin in init.sh for local multi-pod simulation)
