# Durable data model

[Data and recovery](README.md)

PostgreSQL is the durable store. The schema's source of truth is `db/migrations/`;
queries live in `db/queries/`, with sqlc-generated Go access in `internal/store/`.

| Entity | Identity | Stores / relationships |
| --- | --- | --- |
| `Users` | UUID `user_id` | Name, unique email, password hash, timestamps |
| `refresh_token` | Token string | User, expiry, revocation, timestamps |
| `Channels` | UUID `channel_id` | Unique channel name |
| `Messages` | `SERIAL` `message_id`; unique UUID `event_id` | Channel, nullable sender, content, saved timestamp |
| `channel_membership` | `(channel_id, user_id)` | Join time and channel-specific `last_connected_at` |
| `undelivered_messages` | `(message_id, user_id)` | Outstanding delivery for one recipient |

Channel names are resolved to durable channel IDs, not treated as only in-process labels.
Message IDs identify saved messages, define canonical v1 saved order, and support the planned
replay cursor. They are not gap-free or per-channel sequences. Unique gateway-generated
`event_id` deduplicates broker submissions. Message creation and active-member backlog
insertion commit together; duplicate events reuse existing rows without rebuilding backlog.
The undelivered primary key permits only one backlog row per saved message/recipient.
Legacy messages receive synthetic event UUIDs in the event-ID migration; new inserts require
an explicit event ID.

See [membership semantics](channels.md), [recovery](recovery.md), and
[authentication](../services/auth.md) for how these entities are used.
See the [project README](../../../README.md#database-code-generation) for migration/setup
requirements and generation commands.
