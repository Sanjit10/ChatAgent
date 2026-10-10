# Operational implementation status

[Implementation status](README.md) · [Intended runtime lifecycle](../runtime/lifecycle.md)

## Present and remaining in scope

- Scripts build/start/stop/log the three Go processes and manage RabbitMQ with persistent
  local broker storage. PostgreSQL remains external. The runbook belongs to the
  [project README](../../../README.md#local-development).
- Gateway and message-delivery install SIGINT/SIGTERM handling, cancel and join owned
  consumers/workers, and close AMQP resources with bounded teardown. Gateway also closes
  upgraded WebSockets. Auth still needs signal-aware shutdown.
- Consumer/durable-publisher failures propagate to the owning process. Temporary persistence
  failure stops intake after leaving/requeuing the delivery. Live-only publisher failure is
  observable without retrying committed ingestion solely for fan-out.
- Gateway/delivery verify a live PostgreSQL connection at startup. Auth's `/health` remains
  static 200; dependency-aware readiness endpoints and auth startup verification are pending.
- Startup does not provision/migrate PostgreSQL. Document a repeatable bootstrap workflow.
- Package integration tests live beside production code; the cross-service HTTPS/WSS proof
  lives in `tests/integration/livechat/`. Tagged tests own disposable PostgreSQL/RabbitMQ
  containers; default Go/browser tests are dependency-free. Lint checks tagged code without
  starting dependencies. The [project README](../../../README.md#testing) owns execution,
  isolation, teardown, and forced-termination instructions.
  Remaining gaps live in [auth](auth.md), [messaging](messaging.md), and [recovery](recovery.md).
- Repository-level [mise pins](../../../mise.toml) now align the Go module and development
  tools. Make targets, Git hooks, and service builds invoke tools through mise; the historical
  lint toolchain mismatch below is resolved.

## T02–T08 completion verification

| Check | Result |
| --- | --- |
| `make check` | Module tidiness, formatting, lint (including tagged code), vet, Go unit tests, and browser-script tests passed |
| `make test-integration` | Passed with real owned PostgreSQL/RabbitMQ fixtures, including two authenticated HTTPS/WSS gateway instances |
| `mise exec -- go test -race -tags=integration -count=1 -timeout=5m ./...` | Package and managed integration suites passed with the race detector |
| `make build` and `mise exec -- sqlc compile` | All service commands and SQL schema/queries compiled |
| `bash -n` on the three shell scripts | Passed |
| `git diff --check`, local Markdown links/anchors/whitespace | Passed; 44 documentation files checked |
| `make pre-commit` | All hooks passed |
| Filtered `docker ps -a` for `chatserver-test-` | No owned test containers remained after successful and assertion-failed runs |

Evidence includes atomic rollback on backlog failure, submitted-event idempotency, eligible
recipients, dead-letter routing, prefetch-one/unacked-before-commit, cancellation requeue,
temporary database failure termination, settlement failures, mandatory returns, and transient
fan-out isolation. Publisher nack/cancellation outcomes use focused unit tests; real broker
routing, channel closure, and persistence properties use integration tests.

The live proof compares browser payloads with saved PostgreSQL fields, checks other-channel
exclusion, and feeds captured replayed frames into the actual browser script's Node DOM
fixture to confirm one rendered message. Slow-client queue saturation and concurrent client
state are unit/race-tested; socket write deadlines use the standard WebSocket API.

A new negative assertion initially expected `invalid_content` rather than the handler's
`invalid_message`; the fixture was corrected and the focused/full/race suites rerun green.
Receipt/replay/retention, a graphical browser, load/chaos testing, standalone process signal
and TLS-file startup, and production migrations were not exercised. No developer database,
shared broker state, host certificate trust, or machine permissions were changed.

## T01 completion verification

Checked the implemented topology against T01's scope and acceptance criteria:

| Check | Result |
| --- | --- |
| `make check` | Module tidiness, formatting, lint, vet, and package tests passed |
| `mise exec -- go test -count=1 -race -v ./internal/platform/rabbitmq` | All three topology unit tests passed |
| `make test-integration` | Passed against an isolated Docker broker: shared startup verification, distinct gateway queues, and queue deletion on disconnect |
| Filtered `docker ps -a` for the owned test container | Confirmed removal after the integration run |

Both process entry points use the tested connection startup path. Full application processes,
PostgreSQL, and browser flows were not exercised. Incompatible-resource error wrapping was
verified by unit test and code inspection; live conflicting declarations were not exercised.
No production code or machine configuration changed during this completion check.

## Earlier testing conventions verification

| Check | Result |
| --- | --- |
| `make check`, `make pre-commit`, `make build` | Passed; unit tests ran, and tagged integration code was linted |
| `mise exec -- go test -race ./internal/platform/rabbitmq` | Unit tests passed |
| `mise exec -- go test -tags=integration -run '^$' ./...` | Tagged code compiled only; no tests executed |
| Temporary fake-Docker lifecycle self-check | Default tests never invoked Docker; setup failures triggered owned-resource cleanup, and cleanup errors were reported |
| `make test-integration` | Failed at the Docker access preflight: socket permission denied; live broker verification is blocked |

The blocked integration run created no containers. Live topology behavior and successful
broker teardown were not exercised; fake-Docker checks are not broker integration evidence.

## Earlier toolchain stabilization verification

Recorded after introducing the repository-level tool pins, before the integration test
lifecycle changes above:

| Check | Result |
| --- | --- |
| `make check` | Module tidiness, formatting, lint, vet, and package tests passed |
| `make build` | All three Go commands compiled |
| `make pre-commit` | All hooks passed using the mise-managed tools |
| `mise exec -- sqlc compile` | Schema and queries compiled without regenerating files |
| `bash -n` on the three shell scripts | Passed |
| `mise exec -- go test -race ./internal/platform/rabbitmq` | Unit tests passed; broker integration test skipped without `RABBITMQ_TEST_URL` |

No database, broker, service, or browser flows were exercised for this tooling change.

## Historical verification baseline

Recorded during the code review at base commit `9a1a60a`; not rerun merely by reorganizing docs.

| Check | Recorded result |
| --- | --- |
| `go test ./...` | Compiled all packages; every package reported no test files |
| `bash -n` on the three shell scripts | Passed |
| `make check` | Stopped at formatting: installed golangci-lint was built with Go 1.25, below module target Go 1.27.0; lint was not reached |
| Database, broker, services, and browser flows | Not exercised; services were not started |

Compilation is not evidence of durable-chat behavior. Follow
[agent testing and verification rules](../../agents/development/testing/README.md) when implementing work.
