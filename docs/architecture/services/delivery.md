# Message-delivery service (`message-delivery`)

[Service boundaries](README.md) · [Delivery lifecycle](../messaging/delivery.md)

Delivery saves messages, creates recipient backlog, and clears matching rows on
[live receipts](../messaging/delivery.md#live-delivery-receipts). `chat-api` owns
[replay and its acknowledgment](../data/recovery.md#reconnect-replay).
Within [`server/internal/services/delivery/`](../../../server/internal/services/delivery/),
`repo.go` owns SQL and classifies permanent persistence errors; `broker/worker.go` owns AMQP
intake and settlement. The processor does not import either transport's dependencies.

See [implementation status](../implementation/messaging.md) for test coverage and remaining work.
