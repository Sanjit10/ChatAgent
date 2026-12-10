# Messaging implementation status

[Implementation status](README.md) · [Delivery guarantees](../messaging/delivery.md)

## Present

The live path runs across gateway instances. [Socket-write receipts](../messaging/delivery.md#live-delivery-receipts)
clear the written message from that recipient's backlog.

## Test coverage

- The [two-gateway HTTPS/WSS test](../../../server/tests/integration/livechat/livechat_test.go)
  uses owned PostgreSQL and RabbitMQ fixtures. It correlates accepted and saved IDs and verifies
  that receipts clear only the receiving member's backlog, duplicate submissions do not recreate
  cleared rows, and another channel receives nothing.
- The [repository](../../../server/internal/services/delivery/repo_integration_test.go),
  [worker](../../../server/internal/services/delivery/broker/worker_integration_test.go), and
  [publisher](../../../server/internal/shared/rabbitmq/publisher_integration_test.go) suites cover
  transaction rollback, failure settlement, and broker routing. The worker suite also checks
  receipt requeue on database failure, duplicate receipts, and dead-lettering.
- [Browser deduplication](../../../clients/web/tests/chat-session.test.ts) is tested separately
  in Vitest; the Go test does not run a browser.

See [test commands](../../../README.md#testing) and the
[historical verification record](operations.md#t02t08-completion-verification).

## Remaining

- Client retry UX, broker reconnection, multiple workers, per-channel sequencing, and production
  topology migration are not implemented.
