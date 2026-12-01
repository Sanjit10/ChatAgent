# Integration tests

[Testing and verification](README.md) · [Go conventions and placement](go.md)

## Explicit execution

- Keep package-level integration tests beside their package. Use
  `tests/integration/<feature>/` when testing across packages or processes.
- Gate external-service tests with `//go:build integration`. Routine test runs must not
  contact external services; the tag is a project opt-in policy, not a Go requirement.
- Use explicit test-only configuration. Never fall back to the application's `.env`,
  development database, or `RABBITMQ_CON_URL` for test writes.
- An explicitly selected integration run must fail clearly if required configuration or
  dependencies are missing. Do not skip prerequisites and report the suite as passing.
- Exercise the actual boundary: broker routing/queue lifecycle, database writes/transactions,
  or WebSocket exchange as relevant. Compilation and fake-backed unit tests are not
  integration verification.

## Managed dependencies

- Use only an approved, documented test setup. If no suitable setup exists, report the check
  as blocked and ask before provisioning services. Do not improvise background daemons or
  run the application's startup script as a disposable test fixture.
- Establish ownership and isolation before writes: use dedicated test containers, databases,
  schemas, or RabbitMQ vhosts as appropriate. Shared developer resources and their persistent
  volumes are not disposable test resources.
- Register cleanup immediately when creating a resource, using `t.Cleanup` where possible.
  Close connections, cancel and join goroutines, stop owned processes/containers, and remove
  only owned test data, including on assertion failure. Report cleanup failures.
- Bound startup, readiness polling, operations, and shutdown with deadlines. A sleep alone
  does not establish readiness; retain useful failure diagnostics.
- Never reset shared broker state, drop non-test data, change certificate trust, use elevated
  privileges, or alter machine configuration merely to make a test pass.
- Report what was exercised, any skipped/blocked checks, cleanup outcomes, and any resources
  left behind. Do not claim delivery guarantees from topology checks alone.
