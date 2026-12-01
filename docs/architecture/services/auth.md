# HTTP API service (`chat-api`)

[Service boundaries](README.md)

Entry point: `server/cmd/chat-api/`. Implementation: `server/internal/services/chatapi/`,
`server/internal/shared/authkit/`, and `server/internal/shared/httpx/`.

## API and token lifecycle

| Route | Contract |
| --- | --- |
| `POST /api/signup` | Argon2id-hash the password and create a user |
| `POST /api/login` | Verify credentials and issue access and refresh tokens |
| `POST /api/refresh` | Exchange a valid, unexpired, unrevoked refresh token for an access token |
| `POST /api/revoke` | Mark the refresh token revoked |
| `POST /api/channels/join` | Bearer-authenticated channel resolution (`GetOrCreateChannel`) and `channel_membership` upsert |

Access tokens use HS256 with a shared secret and a 30-minute TTL. Refresh tokens are random
hex strings stored in PostgreSQL with a 24-hour TTL. Refresh and revoke receive the refresh
token in the `Authorization: Bearer ...` header; channel joins receive the access token in
the `Authorization: Bearer ...` header.

The public API uses HTTPS (`API_PUBLIC_ADDR`). A separate internal HTTP server (`API_INTERNAL_ADDR`)
exposes `GET /health` for health/readiness. Dependency-aware readiness is part of the
[runtime design](../runtime/lifecycle.md).

## Boundary

`ws-gateway` validates access tokens locally and keeps no PostgreSQL connection; clients resolve
channel identities and refresh membership via `chat-api` before subscribing on WebSockets.
See [gateway lifecycle](gateway.md). Token rotation is outside the current
[scope](../context/scope.md).

For observed behavior and remaining fixes, see [auth implementation status](../implementation/auth.md).
