# Messaging implementation status

[Implementation status](README.md) · [Messaging design](../messaging/README.md)

## Implemented live path — T01–T08

- Shared broker payloads and validation live in `internal/message/`; browser commands remain
  distinct. [Contract meanings and limits](../messaging/contracts.md) have one owner.
- Gateway joins atomically resolve/create a named channel, refresh authenticated membership,
  and store the resolved UUID/name only after success. Frame handling is sequential.
- Gateway sends use trusted connection state and a long-lived persistent, mandatory,
  publisher-confirmed ingestion channel. There is no direct local send broadcast.
- `internal/delivery/service.go` runs one synchronous ingestion worker with prefetch one.
  `internal/delivery/persistence.go` commits message and eligible-recipient backlog together.
- Unique durable `event_id` makes redelivery idempotent: existing saved facts are reused,
  without another message or rebuilding backlog. Apply the event-ID migration before startup.
- Malformed/permanent input dead-letters. Temporary database/transaction failures requeue
  or leave the delivery unsettled and stop intake; settlement failure is terminal.
- After commit and ingestion acknowledgment, an owned transient publisher emits the saved
  facts. Live publication failure is logged and does not retry committed ingestion solely
  for fan-out.
- Each gateway owns an exclusive, auto-delete queue and lifecycle-managed consumer. It
  filters by local channel UUID under locks and uses bounded egress with one socket writer.
  [Gateway policy](../services/gateway.md) defines slow-client handling.
- The browser renders authoritative facts and deduplicates by saved message ID.

## Verification

Package tests cover wire format, validation, failed joins, trusted fields, channel filtering,
slow clients, publisher outcomes, and settlement mapping. Managed integration tests exercise
real PostgreSQL transactions and RabbitMQ routing, dead letters, cancellation, and prefetch.

`tests/integration/livechat/` uses HTTPS signup/login and WSS joins/sends with two gateways.
It checks database/backlog state, duplicate submissions, repeated persisted events, and
other-channel exclusion. The captured replayed WebSocket events also pass through the real
browser script in a Node DOM fixture to prove one displayed message.

Commands and dependency ownership belong to the [test runbook](../../../README.md#testing);
recorded results belong to [operations verification](operations.md#t02t08-completion-verification).

## Remaining outside these tickets

- Receipt contract/routing and idempotent recipient backlog deletion at the
  [planned successful-write boundary](../messaging/delivery.md#planned-receipts).
- Offline replay, long-lived activity refresh, and retention cleanup; see [recovery](recovery.md).
- Client retry UX, automatic broker reconnection, multiple ingestion workers, per-channel
  sequencing, and production topology migration.

Successful live socket writes currently **do not clear backlog rows**. No exactly-once
transport or guaranteed live-delivery claim is made.
