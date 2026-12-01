# Testing and verification

[Development instructions](../README.md)

Read this page when implementing or verifying work, then only the relevant leaf.

| Need | Read |
| --- | --- |
| Test placement, Go conventions, or unit tests | [Go tests](go.md) |
| PostgreSQL, RabbitMQ, WebSocket, or other dependency-backed tests | [Integration tests](integration.md) |

## Verification

- Add behavior-focused tests for changed behavior, including failure cases, following the
  [Go conventions](go.md). For dependency changes, also follow the
  [integration guidance](integration.md); unit tests alone do not verify a real dependency.
- Run focused tests and repository checks using the
  [project README](../../../../README.md#local-development) and
  [Makefile](../../../../Makefile). Keep command definitions there, not in agent guidance.
- Report the exact checks run and distinguish passed, failed, skipped, and blocked results.
  A package with no test files has only compiled; a skipped integration suite is not a pass.
- For documentation-only changes, validate local links and whitespace. Do not start services,
  mutate external data, or alter machine configuration merely to validate documentation.

Historical verification and remaining gaps belong in
[operational implementation status](../../../architecture/implementation/operations.md).
