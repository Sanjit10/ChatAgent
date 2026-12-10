# Service boundaries

[System design](../../system-design.md)

These are intended ownership boundaries, not a claim that every flow is implemented.

| Process | Owns | Details |
| --- | --- | --- |
| `chat-api` | User authentication, token lifecycle, channels, membership, reconnect backlog API | [HTTP API service](auth.md) |
| `ws-gateway` | DB-free WebSocket client connections and local fan-out routing | [WebSocket gateway](gateway.md) |
| `message-delivery` | Durable message processing and delivery bookkeeping | [Message delivery](delivery.md) |

Shared concerns:

- [Messaging](../messaging/README.md) defines service-to-service transport and flows.
- [Data and recovery](../data/README.md) defines durable entities and membership semantics.
- [Runtime lifecycle](../runtime/lifecycle.md) defines process failure and shutdown behavior.
- [Implementation status](../implementation/README.md) identifies gaps within these boundaries.
