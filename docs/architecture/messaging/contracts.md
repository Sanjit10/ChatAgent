# Broker message contracts

[Messaging](README.md) · [WebSocket wire contract](../../../contracts/ws-events.md)

Source: [`server/internal/shared/events`](../../../server/internal/shared/events/contracts.go).

| Type | Payload |
| --- | --- |
| `message.submit` | `event_id`, `sender_id`, `channel_id`, `content` |
| `message.persisted` | Submission fields plus `message_id`, `sender_name`, `sent_at` |

Both use a `{ "type": "...", "payload": { ... } }` envelope. Unknown fields, trailing JSON,
and unexpected event types are rejected. IDs must be nonzero UUIDs except for `message_id`,
a positive PostgreSQL `SERIAL`. Content must be nonblank and at most **4096 UTF-8 bytes**;
`message.persisted` also requires a nonblank sender name and nonzero saved timestamp.

The gateway generates `event_id`, takes `sender_id` from the authenticated session, and uses
its current subscription for `channel_id`. Delivery takes message fields from the saved row
and resolves `sender_name` from PostgreSQL, not from the submitted payload.
