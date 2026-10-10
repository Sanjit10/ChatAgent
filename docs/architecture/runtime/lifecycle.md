# Runtime lifecycle

[System design](../../system-design.md)

## Intended process behavior

Each service fails fast on unrecoverable listener, connection, or consumer failure, cancels
its work, shuts down cleanly, and exits. An external process manager owns restart policy;
there is no hand-written in-process crash supervisor.

Signal-triggered shutdown should stop new work, release connections, and terminate workers.
The gateway must explicitly clean up upgraded WebSocket connections as well as its HTTP
server; delivery must coordinate consumers and persistence/fan-out work.

Readiness should reflect required dependency availability rather than a static process-only
response. Opening a `database/sql` pool does not itself establish a live database connection.

Observed shutdown/readiness behavior and missing failure propagation are tracked in
[operational implementation status](../implementation/operations.md).

## Local development

The [project README](../../../README.md#local-development) owns prerequisites, TLS setup,
process and broker operations, PostgreSQL bootstrap requirements, and configuration.
Do not copy its runbook here.

See [goals and scope](../context/scope.md) for deferred infrastructure work.
