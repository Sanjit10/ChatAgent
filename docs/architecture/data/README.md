# Data and recovery

[System design](../../system-design.md)

| Concern | Detail |
| --- | --- |
| Durable entities, identities, and schema ownership | [Data model](model.md) |
| Room joins, recipients, and activity semantics | [Channels and membership](channels.md) |
| Offline replay, deduplication, and 30-day cleanup | [Recovery and retention](recovery.md) |

Persistence processing belongs to the [delivery lifecycle](../messaging/delivery.md).
Unimplemented replay/cleanup work is tracked in [recovery status](../implementation/recovery.md).
