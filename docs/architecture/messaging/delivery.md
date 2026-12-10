# Message-delivery lifecycle

[Messaging](README.md) · [Broker contracts](contracts.md) · [Implementation status](../implementation/messaging.md)

## Ingestion and persistence

- One delivery process runs one synchronous worker with **prefetch one**. The gateway publishes
  persistent, mandatory submissions; there is no direct local broadcast on send.
- The worker acknowledges only after the [message/backlog transaction](../data/model.md) commits.
- Malformed or permanently invalid submissions dead-letter. Temporary persistence failures
  requeue (or remain unsettled on shutdown) and stop intake rather than hot-looping.
  Settlement failure is terminal; closing the channel requeues unfinished work.

## Live delivery and ordering limits

Delivery attempts transient, nonmandatory fan-out **after commit and ingestion acknowledgment**.
A crash in that gap can lose the live event without losing the backlog. Publish failures are
logged; committed ingestion isn't retried just to recover fan-out.

Each gateway filters its copy by local channel and acknowledges after dispatch to local queues,
not after socket writes. Redelivery can emit the same saved message again; the browser deduplicates
by `message_id`. Saved order is not a guarantee of live arrival order.

## Planned receipts

The intended receipt boundary is a successful socket write, not browser rendering or reading.
Delivery would remove that recipient's backlog row idempotently. Receipt routing and payload
are undecided; [reconnect replay](../data/recovery.md) is separate.
