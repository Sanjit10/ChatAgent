# RabbitMQ topology

[Messaging](README.md) · [Source](../../../server/internal/shared/rabbitmq/topology.go)

`ws-gateway` and `message-delivery` both declare static topology on connect. Incompatible
existing exchanges or queues prevent startup.

| Durable exchange | Type | Queue and binding |
| --- | --- | --- |
| `chat.message.commands` | Direct | Durable `message_delivery.persist_message`, key `message.submit`; durable `message_delivery.confirm_delivery`, key `message.delivered` |
| `chat.message.events` | Topic | One broker-named, exclusive, auto-delete queue per gateway, key `message.persisted` |
| `chat.message.dead_letters` | Topic | Durable `operations.chat_message_dead_letters`, binding `#` |

Ingestion consumers compete for deliveries; redelivery is possible. Gateways must **not**
share one queue: each needs its own copy. A fixed exclusive name instead collides across
connections. Both command queues dead-letter to `chat.message.dead_letters`; there is no
automatic dead-letter replay. Deploy the delivery consumer before upgrading gateways that
publish receipts. See [delivery lifecycle](delivery.md) for acknowledgment and retry boundaries.

## Renaming a durable queue

Publishers address exchanges and routing keys, not queue names. Coordinate both declaring
services: an older instance can recreate the old queue. A new queue does not inherit old
messages. If both ingestion queues stay bound, both receive copies and publisher confirms can
succeed even when one queue has no consumer. Deduplication prevents duplicate saved rows, not
repeat live events. Plan for queued work and check external readers, policies, and dashboards.
