# Messaging

[System design](../../system-design.md)

## Communication boundaries

| Path | Protocol |
| --- | --- |
| Client <-> authentication | HTTPS / JSON |
| Client <-> gateway | WSS |
| Gateway -> message delivery | RabbitMQ direct exchange |
| Message delivery -> every gateway | RabbitMQ topic exchange with per-instance queues |
| Services -> PostgreSQL | SQL through sqlc-generated code |

## Choose a detail

- [Broker topology](topology.md): exchanges, bindings, queue ownership, and delivery semantics.
- [Message contracts](contracts.md): payload stages, validation, trusted fields, and browser results.
- [Delivery lifecycle](delivery.md): durable ingestion, best-effort fan-out, ordering limits, and planned receipts.
- [Messaging implementation status](../implementation/messaging.md): the connected live path,
  verification, and remaining receipt/recovery work.
