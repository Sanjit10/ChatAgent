# Implementation status

[System design](../../system-design.md)

These pages distinguish implemented behavior, remaining work, and recorded verification.
The earlier code-review baseline `9a1a60a` is historical; current messaging verification
supersedes its disconnected-prototype observations.

## Current position

```text
browser -> authenticated gateway -> confirmed RabbitMQ ingestion
        -> transactional PostgreSQL message/backlog -> best-effort persisted fan-out
        -> every gateway -> matching local WebSocket clients
```

The live path is connected and tested with two gateways and owned PostgreSQL/RabbitMQ
fixtures. Receipts, backlog deletion, offline replay, and retention cleanup remain pending.
See [delivery guarantees and ordering limits](../messaging/delivery.md).

## Explore an implementation area

| Area | Detail |
| --- | --- |
| Auth behavior and contract/validation gaps | [Authentication status](auth.md) |
| Membership, ingestion, persistence, cross-gateway delivery, receipts | [Messaging status](messaging.md) |
| Offline replay, client deduplication, activity refresh, cleanup | [Recovery status](recovery.md) |
| Shutdown, failure reporting, readiness, tooling, and verification | [Operations status](operations.md) |

## Remaining sequence

Resolve receipt and replay contracts before backlog deletion/reconnect recovery; then add
long-lived channel activity refresh and retention cleanup. Auth and operational gaps are
tracked separately. This navigation aid does not authorize that remaining work.
