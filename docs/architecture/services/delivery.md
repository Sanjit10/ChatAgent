# Message-delivery service (`message-delivery`)

[Service boundaries](README.md) · [Delivery lifecycle](../messaging/delivery.md)

Delivery owns durable message processing and recipient backlog, not HTTP or WebSockets.
Within [`server/internal/services/delivery/`](../../../server/internal/services/delivery/),
`repo.go` owns SQL and classifies permanent persistence errors; `broker/worker.go` owns AMQP
intake and settlement. The processor does not import either transport's dependencies.

See [implementation status](../implementation/messaging.md) for coverage and receipt gaps.
