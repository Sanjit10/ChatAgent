# Service boundaries

[System design](../../system-design.md)

These are intended ownership boundaries, not a claim that every flow is implemented.

| Process | Owns | Details |
| --- | --- | --- |
| `userManagement` | User authentication and token lifecycle | [Authentication](auth.md) |
| `wsManagement` | Client connections and gateway-side routing | [WebSocket gateway](gateway.md) |
| `msgDelivery` | Durable message processing and delivery bookkeeping | [Message delivery](delivery.md) |

Shared concerns:

- [Messaging](../messaging/README.md) defines service-to-service transport and flows.
- [Data and recovery](../data/README.md) defines durable entities and membership semantics.
- [Runtime lifecycle](../runtime/lifecycle.md) defines process failure and shutdown behavior.
- [Implementation status](../implementation/README.md) identifies gaps within these boundaries.
