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

## Live delivery receipts

A successful `new_message` socket write confirms live delivery for that authenticated recipient.
It does not mean the browser rendered the message or the user read it. The gateway offers a
[`message.delivered` receipt](contracts.md) to a bounded buffer without waiting for RabbitMQ.
The receipt publisher uses mandatory routing and publisher confirms.

Delivery consumes receipts from a [separate durable queue](topology.md). It deletes only the
matching `(message_id, user_id)` backlog row and acknowledges the receipt after the delete
commits. Duplicate receipts are harmless. Malformed receipts dead-letter; temporary database
failures requeue and stop delivery intake until restart.

A failed socket write does not emit a receipt. A full buffer, gateway shutdown before publish,
or a known unroutable receipt can leave the row pending for [reconnect replay](../data/recovery.md).
If confirmation is lost, the receipt may already have been processed. Replay GET never clears
backlog; processed replay messages still use their explicit acknowledgment.
