# Operational implementation status

[Implementation status](README.md) · [Intended runtime lifecycle](../runtime/lifecycle.md)

## Present and remaining

- All three processes handle SIGINT/SIGTERM. `ws-gateway` also closes and joins upgraded
  WebSockets. Listener, consumer, and command-publisher channel failures reach the owning process.
  A command publish timeout can close the gateway's AMQP connection. A live-only publisher failure
  is logged without retrying committed ingestion for fan-out.
- `chat-api` and `message-delivery` ping PostgreSQL on startup; `ws-gateway` is DB-free.
  Startup does not create or migrate the database.
- `chat-api` [probes PostgreSQL](../../../contracts/http-api.md) on its internal `/health`
  route. The optional [gateway readiness route](../services/gateway.md#internal-readiness)
  checks RabbitMQ state. Neither route is public; `message-delivery` remains a background worker.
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
