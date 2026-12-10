# HTTP API Contract (`chat-api`)

Base URL (local dev default): `https://localhost:8060`
Internal readiness: `GET /health` on `API_INTERNAL_ADDR` returns `200 OK` (`OK`) when
PostgreSQL responds to a ping, or `503 Service Unavailable` otherwise. Both responses are
`text/plain`. The ping uses a one-second context deadline.

## Authentication

### `POST /api/signup`
- Request: `{ "user_name": string, "email": string, "password": string }`
- `201 Created`:
  `{ "user_id": uuid, "user_name": string, "email": string, "created_at": timestamp, "updated_at": timestamp }`

### `POST /api/login`
- Request: `{ "email": string, "password": string }`
- `200 OK`:
  `{ "user_id": uuid, "user_name": string, "email": string, "created_at": timestamp, "updated_at": timestamp, "access_token": string, "refresh_token": string }`
- `401 Unauthorized` on invalid password; `404 Not Found` on unknown email.

### `POST /api/refresh`
- Header: `Authorization: Bearer <refresh_token>`
- `200 OK`: `{ "access_token": string }`
- `401 Unauthorized` on missing, expired, revoked, or unknown refresh token.

### `POST /api/revoke`
- Header: `Authorization: Bearer <refresh_token>`
- `204 No Content` on success; `401 Unauthorized` on missing or unknown refresh token.

## Channels

### `POST /api/channels/join`
- Header: `Authorization: Bearer <access_token>`
- Request (unknown fields rejected): `{ "name": string }`
- `200 OK`: `{ "channel_id": uuid, "name": string }`
- `400 Bad Request` on malformed JSON or empty channel name; `401 Unauthorized` on missing/invalid/expired access token.

### `GET /api/channels/{channel_id}/backlog`
- Header: `Authorization: Bearer <access_token>`.
- Query: optional `since_id` (exclusive nonnegative 32-bit message ID; default `0`) and
  `limit` (integer `1..100`; default `50`). Unknown or repeated parameters are rejected.
- `200 OK` (`Cache-Control: no-store`): `{ "messages": [...], "next_since_id": integer | null }`.
  `messages` is an array of [`new_message` payloads](ws-events.md#new_message), ordered by ascending
  `message_id` and restricted to the caller's backlog in the requested channel. A deleted sender
  is represented by `sender_id: null` and `sender_name: "[deleted user]"`.
- `next_since_id` is the last returned ID when more rows are available, or `null` otherwise.
  No matching backlog returns `messages: []` and `next_since_id: null`. Fetching does not acknowledge anything.
- `400 Bad Request` on an invalid or zero channel UUID or invalid query; `401 Unauthorized` on
  missing/invalid/expired access token.

### `POST /api/channels/{channel_id}/backlog/ack`
- Header: `Authorization: Bearer <access_token>`.
- Request: `{ "message_ids": [integer, ...] }` (1–100 positive 32-bit IDs; unknown fields rejected).
- `204 No Content`: removes only the caller's backlog rows matching both the channel and IDs.
  IDs with no matching row are ignored, so retries are safe. Saved messages are not deleted.
- `400 Bad Request` on an invalid or zero channel UUID or malformed body; `401 Unauthorized` on
  missing/invalid/expired access token.
