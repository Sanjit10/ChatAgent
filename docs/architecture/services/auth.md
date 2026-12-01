# Authentication service

[Service boundaries](README.md)

Entry point: `cmd/user-management/`. Implementation: `internal/auth/`, `internal/token/`,
`internal/password/`, and `internal/httpjson/`.

## API and token lifecycle

| Route | Contract |
| --- | --- |
| `POST /api/signup` | Argon2id-hash the password and create a user |
| `POST /api/login` | Verify credentials and issue access and refresh tokens |
| `POST /api/refresh` | Exchange a valid, unexpired, unrevoked refresh token for an access token |
| `POST /api/revoke` | Mark the refresh token revoked; intended to return the same response whether the token exists or not |

Access tokens use HS256 with a shared secret and a 30-minute TTL. Refresh tokens are random
hex strings stored in PostgreSQL with a 24-hour TTL. Refresh and revoke receive the refresh
token in the `Authorization: Bearer ...` header.

The public API uses HTTPS. A separate internal HTTP server exposes `GET /health` for
health/readiness. Dependency-aware readiness is part of the [runtime design](../runtime/lifecycle.md).

## Boundary

Gateways validate access tokens locally rather than calling this service on each connection.
See [gateway lifecycle](gateway.md). Token rotation is outside the current
[scope](../context/scope.md).

For observed behavior and remaining fixes, see [auth implementation status](../implementation/auth.md).
