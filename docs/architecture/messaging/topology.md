# RabbitMQ topology

[Messaging](README.md)

Adapter: `internal/platform/rabbitmq/`. Static topology is declared when a connection opens.

| Exchange | Type | Queue / binding | Purpose |
| --- | --- | --- | --- |
| `chat.message.commands` | Durable direct | Durable `message_delivery.persist_message`, key `message.submit` | Commands for delivery instances competing to persist a message |
| `chat.message.events` | Durable topic | Each gateway's own transient, exclusive, server-named queue, key `message.persisted` | A copy of each persisted-message event for every gateway to filter locally |
| `chat.message.dead_letters` | Durable topic | Durable `operations.chat_message_dead_letters`, binding `#` | Ingestion commands rejected without requeue |

Exchange names describe command or event intent. Named queues identify their consumer and
responsibility; RabbitMQ names connection-owned gateway queues. Source constants live in
`internal/platform/rabbitmq/constants.go`.
`DeclareGatewayMessageQueue` provides the per-instance queue primitive; declaring and consuming
these queues is part of gateway startup, not static shared topology.

## Queue semantics

- A shared ingestion queue distributes delivery attempts among consumers. It does **not**
  guarantee exactly-once processing: redelivery requires an idempotency strategy.
- A shared fan-out queue would also distribute work, preventing every gateway from seeing
  every message. Never replace the per-instance queues with one fixed shared queue.
- The persistence queue specifies `chat.message.dead_letters` as its dead-letter exchange.
  Rejecting a submission without requeue sends it there; dead letters are not automatically
  replayed.
- Queue durability alone does not ensure message durability or confirm broker acceptance.
  Publication safety gaps are tracked in [implementation status](../implementation/messaging.md).

Receipt event routing and the retry/idempotency policies still require decisions;
no additional receipt topology is prescribed here.

See [delivery lifecycle](delivery.md) for when acknowledgment is appropriate, and the
[project README](../../../README.md#rabbitmq-only) for local broker operations and persistence.
