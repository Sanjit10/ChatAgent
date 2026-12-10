# Durable data model

[Data and recovery](README.md)

[`server/db/migrations/`](../../../server/db/migrations/) owns the PostgreSQL schema;
[`server/db/queries/`](../../../server/db/queries/) is the source for generated store code.

| Entity | Identity | Stores / relationships |
| --- | --- | --- |
| `Users` | UUID `user_id` | Name, unique email, password hash, timestamps |
| `refresh_token` | Token string | User, expiry, revocation, timestamps |
| `Channels` | UUID `channel_id` | Unique channel name |
| `Messages` | `SERIAL` `message_id`; unique UUID `event_id` | Channel, nullable sender, content, saved timestamp |
| `channel_membership` | `(channel_id, user_id)` | Join time and channel-specific `last_connected_at` |
| `undelivered_messages` | `(message_id, user_id)` | Outstanding delivery for one recipient |

`message_id` defines canonical saved order and the planned replay cursor, not a gap-free or
per-channel sequence. Message creation and [eligible backlog](channels.md#activity-and-recipients)
commit together; duplicate `event_id`s reuse the message without rebuilding backlog. The
[event-ID migration](../../../server/db/migrations/20261010000000_message_event_id.sql) backfills
legacy rows; new inserts require an explicit ID.

See [database setup and code generation](../../../README.md#database-setup-and-code-generation).
