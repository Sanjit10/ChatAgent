# Message contracts

[Messaging](README.md) · [Topology](topology.md) · [Delivery lifecycle](delivery.md)

`internal/message/` owns broker event names, JSON envelopes, payload structures, and
structural validation. RabbitMQ operations, WebSocket handling, database access, and
membership rules remain in their owning modules.

## Payload stages

| Stage | Envelope type | Payload fields |
| --- | --- | --- |
| Browser command | `send_message` | `message` only |
| Gateway submission | `message.submit` | `event_id`, `sender_id`, `channel_id`, `content` |
| Persisted fact | `message.persisted` | Submission fields plus `message_id`, `sender_name`, `sent_at` |
| Browser live event | `new_message` | The persisted-fact payload |

Envelopes use `{ "type": "...", "payload": { ... } }`. IDs in broker contracts are
nonzero UUIDs, except `message_id`, which is the positive PostgreSQL `SERIAL` integer.
Content must be nonblank, valid UTF-8, and at most **4096 UTF-8 bytes**. Unknown fields,
trailing JSON values, malformed IDs, and unsupported broker event types are rejected.
A persisted event also requires a sender display name and a nonzero saved timestamp.

The gateway generates `event_id` once before publishing, derives `sender_id` from the
authenticated connection, and uses its resolved channel UUID. Browser-provided identity,
channel UUID, and timestamps are not accepted. Delivery resolves the sender display name
from PostgreSQL and uses the saved message's content, identity, channel, and sent time.

## Browser results

- `room_changed`: `{channel_id, name}` after channel resolution and membership upsert.
  A failed change preserves the previous valid channel.
- `message_accepted`: `{event_id}` only after a positive mandatory publisher confirmation.
  It means broker ingestion acceptance, **not** PostgreSQL commit or recipient delivery.
- `new_message`: authoritative persisted facts; deduplicate display by `message_id`.
- `error`: `{code, message}` for invalid input, unresolved channels, failed joins, or
  unconfirmed acceptance; unconfirmed sends also include `event_id` for correlation.
  A connection loss may prevent even this error from arriving.

An unconfirmed send may already have reached the broker. There is no automatic client
retry contract, version negotiation, client timestamp authority, or Protobuf/schema registry.
