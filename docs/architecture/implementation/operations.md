# Operational implementation status

[Implementation status](README.md) · [Intended runtime lifecycle](../runtime/lifecycle.md)

## Present and remaining

- All three processes handle SIGINT/SIGTERM. `ws-gateway` also closes and joins upgraded
  WebSockets. Listener, consumer, and ingestion-publisher failures reach the owning process;
  a live-only publisher failure is logged without retrying committed ingestion for fan-out.
- `chat-api` and `message-delivery` ping PostgreSQL on startup; `ws-gateway` is DB-free.
  `chat-api` and the optional gateway internal listener serve static `200` on `/health`, not
  dependency-aware readiness. Startup does not create or migrate the database.
- See [local development](../../../README.md#local-development) for tooling, PostgreSQL setup
  requirements, and [test fixture ownership](../../../README.md#testing).

## T02–T08 completion verification

Historical, **before the service split**. The record reports `make check`, integration and race
suites with owned PostgreSQL/RabbitMQ fixtures, builds, `sqlc compile`, and pre-commit passing.
It checked cross-gateway HTTPS/WSS, durable persistence, broker failure handling, and fixture
cleanup. The older Node DOM replay fixture was part of that run, not the
[current test split](messaging.md#test-coverage).

Standalone process shutdown and TLS-file startup, load/chaos, and production migrations were
not exercised by that run. The full historical record is in this file at `e2d6b5c`.
