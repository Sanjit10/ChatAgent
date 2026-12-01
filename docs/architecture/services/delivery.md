# Message-delivery service (`message-delivery`)

[Service boundaries](README.md)

Entry point: `server/cmd/message-delivery/`. Implementation: `server/internal/services/delivery/`
(`processor.go`, `repo.go`) and `server/internal/services/delivery/broker/`.

This service owns durable message processing and recipient delivery bookkeeping. It does
not hold client WebSocket connections.

## Layering

- `processor.go`: domain validation, repository orchestration, and best-effort live fan-out triggering (no SQL or AMQP imports).
- `repo.go`: transactional PostgreSQL persistence and `pq.Error` classification into `ErrInvalidSubmission` vs retryable errors.
- `broker/worker.go`: RabbitMQ intake, settlement (`Ack` / `NackDiscard` / `NackRequeue`), and fan-out publication (no SQL imports).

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
