# HTTP API service (`chat-api`)

[Service boundaries](README.md) · [HTTP wire contract](../../../contracts/http-api.md)

`chat-api` owns sign-in, tokens, [channel membership](../data/channels.md), and the
[reconnect backlog API](../data/recovery.md#reconnect-replay). The DB-free [gateway](gateway.md)
validates access tokens locally with the same `JWT_SECRET`.

Access tokens use HS256 and expire after 30 minutes. Refresh tokens are random hex strings
stored in PostgreSQL with a 24-hour TTL. Token rotation is [out of scope](../context/scope.md).

The public API uses TLS (`API_PUBLIC_ADDR`); `API_INTERNAL_ADDR` serves internal health checks.
See [runtime design](../runtime/lifecycle.md) and [auth gaps](../implementation/auth.md).
