# Messaging implementation status

[Implementation status](README.md) · [Delivery guarantees](../messaging/delivery.md)

## Present

The live path runs across gateway instances. Successful socket writes **do not clear backlog**.

## Test coverage

- The [two-gateway HTTPS/WSS test](../../../server/tests/integration/livechat/livechat_test.go)
  uses owned PostgreSQL and RabbitMQ fixtures. It correlates accepted and saved IDs, checks
  backlog and idempotent redelivery, and verifies that another channel receives nothing.
- The [repository](../../../server/internal/services/delivery/repo_integration_test.go),
  [worker](../../../server/internal/services/delivery/broker/worker_integration_test.go), and
  [publisher](../../../server/internal/shared/rabbitmq/publisher_integration_test.go) suites cover
  transaction rollback, failure settlement, and broker routing at their own boundaries.
- [Browser deduplication](../../../clients/web/tests/chat-session.test.ts) is tested separately
  in Vitest; the Go test does not run a browser.

See [test commands](../../../README.md#testing) and the
[historical verification record](operations.md#t02t08-completion-verification).

## Remaining

- Decide [receipt routing and contract](../messaging/delivery.md#planned-receipts) before adding
  idempotent backlog deletion. [Replay, activity refresh, and cleanup](recovery.md) are also pending.
- Client retry UX, broker reconnection, multiple workers, per-channel sequencing, and production
  topology migration are not implemented.
