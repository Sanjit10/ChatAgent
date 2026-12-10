# WebSocket Event Contract (`ws-gateway`)

Endpoint (local dev default): `wss://localhost:8080/ws?token=<access_token>`
Every frame is JSON with `{ "type": string, "payload": object }`. Unknown fields on client-to-gateway payloads are rejected.

## Client -> Gateway

### `subscribe_channel`
Subscribe with the nonzero UUID returned by [HTTP join](http-api.md#post-apichannelsjoin).
Subscription changes socket routing only; the gateway does not verify channel existence or
persist membership. HTTP join is what refreshes membership.
```json
{ "type": "subscribe_channel", "payload": { "channel_id": "<uuid>" } }
```

### `send_message`
Submit a UTF-8 message (`1..4096` bytes, non-whitespace) to the currently subscribed channel.
```json
{ "type": "send_message", "payload": { "message": "hello" } }
```

## Gateway -> Client

### `channel_subscribed`
```json
{ "type": "channel_subscribed", "payload": { "channel_id": "<uuid>" } }
```

### `message_accepted`
Sent after a positive RabbitMQ publisher confirmation with no mandatory return.
This confirms broker acceptance, not database commit or delivery. An unconfirmed send may
already have reached the broker; there is no automatic retry contract.
```json
{ "type": "message_accepted", "payload": { "event_id": "<uuid>" } }
```

### `new_message`
Best-effort live event after commit. Deduplicate by `message_id`; delivery can repeat or be missed.
```json
{
  "type": "new_message",
  "payload": {
    "event_id": "<uuid>",
    "message_id": 42,
    "sender_id": "<uuid>",
    "sender_name": "alice",
    "channel_id": "<uuid>",
    "content": "hello",
    "sent_at": "2026-10-10T12:00:00Z"
  }
}
```

### `error`
```json
{ "type": "error", "payload": { "code": "channel_required", "message": "...", "event_id": "<optional uuid>" } }
```
Error codes: `invalid_event`, `invalid_channel`, `invalid_message`, `channel_required`, `message_not_accepted`.
