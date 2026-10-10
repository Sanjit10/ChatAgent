# Message-delivery lifecycle

[Messaging](README.md) · [Contracts](contracts.md)

## Implemented live path

```mermaid
flowchart LR
    Client[Authenticated client] -->|content only| Gateway[[Gateway service]]
    Gateway -->|message.submit: persistent, mandatory, confirmed| Commands{{Command exchange}}
    Commands --> IngestionQueue[(Durable ingestion queue)]
    IngestionQueue --> Worker[[One synchronous delivery worker]]
    Worker -->|message + eligible backlog transaction| PostgreSQL[(PostgreSQL)]
    Worker -->|ack only after commit| IngestionQueue
    Worker -->|message.persisted: transient, best effort after ack| Events{{Event exchange}}
    Events --> GatewayQueues[/Per-instance transient queues/]
    GatewayQueues --> Gateways[[Every gateway service]]
    Gateways -->|new_message: channel filter / bounded egress| Sockets[Local socket writers]
```

## Ingestion and persistence

1. The client joins by name; the gateway resolves a durable channel and refreshes membership.
2. A content-only `send_message` becomes a submitted event with a gateway-generated UUID,
   authenticated sender ID, and resolved channel ID.
3. A long-lived publisher sends persistent JSON with mandatory routing and waits for a
   positive publisher confirmation before emitting `message_accepted`.
4. One delivery worker with **prefetch one** validates input and database references, then
   saves the message and eligible-recipient backlog in one PostgreSQL transaction.
5. Unique `event_id` deduplicates ingestion redelivery. Existing saved facts are returned
   without inserting another message or recreating backlog.
6. The consumer acknowledges only after commit. Malformed/permanently invalid input is
   rejected without requeue into dead letters. Temporary database/transaction failures
   leave/requeue the delivery and terminate intake rather than hot-looping. Settlement
   failure is terminal; shutdown closes the channel and requeues unfinished work.

[Channel semantics](../data/channels.md) define recipients; the
[durable model](../data/model.md) defines saved identity. Broker confirmation is acceptance
into ingestion, not proof of commit or delivery; a lost response leaves acceptance uncertain.

## Live delivery and ordering limits

After commit **and ingestion acknowledgment**, delivery attempts transient, nonmandatory
fan-out through its owned long-lived channel. Failures are observable but do not undo
commit or retry committed ingestion solely to recover the live hint. A crash between ack
and fan-out can lose that hint while the durable backlog remains.

Every gateway receives its own copy, filters local channel state, and enqueues browser
`new_message` events without blocking on a slow socket. The browser deduplicates by saved
message ID. Duplicate ingestion can emit the same saved message again.

V1 runs one message-delivery process and one synchronous ingestion worker. PostgreSQL
`message_id` is the canonical saved order, not a gap-free or per-channel sequence. Redelivery
may repeat older IDs, and best-effort transport does not guarantee a globally ordered live
stream. Multiple workers/instances and per-channel sequence allocation are deferred.

## Planned receipts

Receipts and backlog deletion are **not implemented by T01–T08**. The intended later
boundary is a successful socket write: the gateway publishes a recipient/message receipt,
and delivery idempotently removes that recipient's backlog row. This proves neither browser
rendering nor reading. Receipt routing and contract details still require decisions.

## Recovery boundary

Live delivery is not guaranteed, and successful socket writes currently leave backlog intact.
Reconnect replay and retention remain future work under [recovery and retention](../data/recovery.md).
See [implementation status](../implementation/messaging.md) for completed checks and gaps.
