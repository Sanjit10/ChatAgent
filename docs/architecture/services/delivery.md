# Message-delivery service

[Service boundaries](README.md)

Entry point: `cmd/message-delivery/`. Implementation: `internal/delivery/`.

This service owns durable message processing and recipient delivery bookkeeping. It does
not hold client WebSocket connections.

## Follow the relevant feature

- [Delivery lifecycle](../messaging/delivery.md): ingestion, persistence-gated acknowledgment,
  best-effort live fan-out, and delivery receipts.
- [Broker topology](../messaging/topology.md): durable ingestion and transient gateway queues.
- [Message contracts](../messaging/contracts.md): submitted input and authoritative saved facts.
- [Durable model](../data/model.md): messages and per-user undelivered rows.
- [Channel semantics](../data/channels.md): who receives backlog entries.
- [Recovery and retention](../data/recovery.md): replay and backlog aging.

V1 runs one synchronous worker with prefetch one. Transactional persistence and idempotent
redelivery are implemented; receipt handling remains pending. Details and verification are
tracked in [messaging implementation status](../implementation/messaging.md).
Replay endpoint placement remains unresolved; see [recovery implementation status](../implementation/recovery.md).
