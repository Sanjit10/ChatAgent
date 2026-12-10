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
