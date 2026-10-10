# ChatServer

A Go group-chat learning project built as a monorepo with three independently runnable processes, RabbitMQ messaging, PostgreSQL persistence, and WebSocket delivery.

Explore the [system-design index](docs/system-design.md) for architecture, feature design,
and implementation status. Agent development instructions start at [AGENTS.md](AGENTS.md).

## Repository layout

```text
cmd/
  user-management/       Auth HTTP process
  ws-management/         WebSocket gateway process
  message-delivery/      Persistence and fan-out process
internal/
  auth/                   Authentication implementation
  gateway/                WebSocket connection management
  delivery/               Message persistence and routing
  message/                Shared broker contracts and validation
  testsupport/            Integration-only owned dependency fixtures
  config/                 Typed runtime configuration
  platform/rabbitmq/      RabbitMQ adapter and topology
  platform/redis/         Unused Redis adapter
  store/                  sqlc-generated PostgreSQL code
  token/                  Access and refresh token helpers
db/
  migrations/             PostgreSQL migrations
  queries/                sqlc queries
web/test-client/          Browser development client and rendering tests
tests/integration/        Cross-service HTTP/WebSocket proofs
scripts/                  Local process orchestration
```

## Local development

### Prerequisites

- [mise](https://mise.jdx.dev/getting-started.html) for the pinned development tools
- Docker
- An externally managed PostgreSQL instance matching `MUSAK_DB_URL` in `.env`
- A local development TLS certificate (generate it below)

Trust the repository's mise configuration, install the tools, and install the Git hook:

```bash
mise trust
make setup
make versions
make hooks
```

[`mise.toml`](mise.toml) pins Go **1.27.2**, golangci-lint, pre-commit, sqlc, and Node to exact
versions. `go.mod` requires the same Go patch release. `GOTOOLCHAIN=local` prevents Go from
silently switching toolchains. Make targets, Git hooks, and service builds use `mise exec`,
so they do not depend on globally installed tools or shell activation. For other Go commands,
use `mise exec -- go ...`.

The hook checks whitespace and YAML, verifies `go mod tidy`, formats Go code, and runs the
standard golangci-lint suite. Run the same checks across the whole repository at any time:

```bash
make pre-commit
```

For module tidiness, formatting, lint, vet, Go tests, and browser-script tests without pre-commit:

```bash
make check
make build
```

Use `make fmt` to apply formatting and `make tidy` to update module files.

### Testing

Package tests live beside their Go source files. Default test runs are dependency-free;
external-service tests require the `integration` build tag. Lint also checks the tagged code
without starting services.

```bash
make test                 # Go package tests; no external services
make test-browser         # Real browser script with a Node DOM fixture; no services
make test-integration     # Browser tests plus owned PostgreSQL/RabbitMQ integration flows
```

Integration tests require the mise-managed tools and an accessible local Linux Docker daemon.
`internal/testsupport/` provisions owned `rabbitmq:3.13-management` and `postgres:16-alpine`
containers as needed (pulling images if absent), with random names, loopback-only dynamic
ports, test credentials, and tmpfs storage. PostgreSQL fixtures apply the migration Up sections.
No application `.env`, `RABBITMQ_TEST_URL`, development container/database, or persistent
volume is used. Startup/readiness failures fail clearly rather than skip.

Tests cover broker topology/routing, transactional rollback/idempotency, settlement and
cancellation, atomic channel joins, and the HTTPS/WSS live path across two gateways.
Replayed live frames pass through the actual browser script in a Node DOM fixture; this is
not a full graphical-browser or load test. For race-sensitive verification:

```bash
mise exec -- go test -race ./...
mise exec -- go test -race -tags=integration -count=1 -timeout=5m ./...
```

Connections, servers, workers, and owned containers are cleaned up with `t.Cleanup`, including
on setup/assertion failure; cleanup errors are reported. Forced termination cannot run cleanup.
In that case, remove only the logged `chatserver-test-rabbitmq-...` or
`chatserver-test-postgres-...` container with `docker rm -fv <exact-name>`.

### Local services

Generate a certificate for `localhost` and trust its development CA in Chromium/Chrome:

```bash
./scripts/generate-dev-cert.sh --trust
```

Restart the browser after first trusting the CA. Generated keys and certificates stay ignored under
`secrets/`. Firefox uses its own certificate store and may require importing `secrets/dev-ca.crt`.

RabbitMQ and the Go processes are managed together:

```bash
./scripts/chatserver.sh up
./scripts/chatserver.sh status
./scripts/chatserver.sh logs
./scripts/chatserver.sh down
```

Follow one process:

```bash
./scripts/chatserver.sh logs ws-management
./scripts/chatserver.sh logs user-management
./scripts/chatserver.sh logs message-delivery
./scripts/chatserver.sh logs rabbitmq
```

PostgreSQL is deliberately external. Redis is not started because it is not currently used.
RabbitMQ's management UI is available at <http://localhost:15672>.

### RabbitMQ only

```bash
./scripts/rabbitmq.sh up
./scripts/rabbitmq.sh status
./scripts/rabbitmq.sh logs
./scripts/rabbitmq.sh down
```

New RabbitMQ containers store broker state in the named Docker volume
`chat_rabbitmq_data`, so a normal `down`/`up` preserves topology, queues, and messages.
To intentionally delete all local broker state and recreate RabbitMQ:

```bash
./scripts/rabbitmq.sh reset
# Non-interactive use requires: ./scripts/rabbitmq.sh reset --force
```

## Database code generation

Apply the Goose-format migrations in `db/migrations/` to the external PostgreSQL database
before starting the services. Startup scripts do not provision PostgreSQL or run migrations.
The `20261010000000_message_event_id.sql` migration is required for the durable message path:
it backfills legacy rows with synthetic event UUIDs and requires explicit unique event IDs for
new inserts. Stop old writers before applying it; they do not supply the new required column.
Reload the development client after upgrading the content-only WebSocket contract.

A migration runner such as [Goose](https://github.com/pressly/goose) is a separate prerequisite;
a scripted bootstrap workflow is still pending.

The pinned [sqlc](https://docs.sqlc.dev/en/latest/) is installed by `make setup`.
Its configuration reads from `db/` and writes generated Go code to `internal/store/`:

```bash
make generate
```

## Runtime configuration

Services load `.env` without overriding existing environment variables. Required names
(preserve the legacy `PROT` spelling):

| Services | Variables |
| --- | --- |
| All | `MUSAK_DB_URL` |
| Auth and gateway | `JWT_SECRET` |
| Gateway and delivery | `RABBITMQ_CON_URL` |
| Auth | `EXTERNAL_USR_MGMT_PROT`, `INTERNAL_USR_MGMT_PROT` |
| Gateway | `WS_PORT` |

The browser defaults to auth at `https://localhost:8060`; gateway origin and auth CORS rules
expect `https://localhost:8080`. Changing local ports requires reconciling those settings.

These path overrides are optional:

- `TLS_CERT_FILE` (default `./secrets/server.crt`)
- `TLS_KEY_FILE` (default `./secrets/server.key`)
- `TEST_FRONTEND_DIR` (default `./web/test-client`)
