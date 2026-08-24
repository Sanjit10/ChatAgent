# ChatServer

A Go group-chat learning project built as a monorepo with three independently runnable processes, RabbitMQ messaging, PostgreSQL persistence, and WebSocket delivery.

See [`docs/system-design.md`](docs/system-design.md) for the architecture and message flows.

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
  config/                 Typed runtime configuration
  platform/rabbitmq/      RabbitMQ adapter and topology
  platform/redis/         Unused Redis adapter
  store/                  sqlc-generated PostgreSQL code
  token/                  Access and refresh token helpers
db/
  migrations/             PostgreSQL migrations
  queries/                sqlc queries
web/test-client/          Browser development client
scripts/                  Local process orchestration
```

## Local development

### Prerequisites

- Go
- Docker
- [golangci-lint](https://golangci-lint.run/docs/welcome/install/) v2.13.1
- [pre-commit](https://pre-commit.com/#install)
- An externally managed PostgreSQL instance matching `MUSAK_DB_URL` in `.env`
- A local development TLS certificate (generate it below)

Install the repository's Git hook after cloning:

```bash
make hooks
```

The hook checks whitespace and YAML, verifies `go mod tidy`, formats Go code, and runs the
standard golangci-lint suite. Run the same checks across the whole repository at any time:

```bash
make pre-commit
```

For the Go checks without pre-commit:

```bash
make check
```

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

The sqlc configuration reads from `db/` and writes generated Go code to `internal/store/`:

```bash
sqlc generate
```

## Optional configuration

The existing `.env` variables remain unchanged. These path overrides are optional:

- `TLS_CERT_FILE` (default `./secrets/server.crt`)
- `TLS_KEY_FILE` (default `./secrets/server.key`)
- `TEST_FRONTEND_DIR` (default `./web/test-client`)
