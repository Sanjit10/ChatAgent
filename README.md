# ChatAgent

Monorepo for the Musak group-chat platform: Go backend services (`server/`), web client (`clients/web/`), terminal client (`clients/tui/`), shared wire contracts (`contracts/`), and local infrastructure scripts (`infra/`).

Explore the [system-design index](docs/system-design.md) for architecture and implementation status, and [contracts](contracts/http-api.md) for wire specifications. Agent instructions start at [AGENTS.md](AGENTS.md).

## Monorepo layout

```text
ChatAgent/
├── contracts/                   # Shared HTTP & WebSocket wire contracts
├── server/                      # Go backend module
│   ├── cmd/                     # Thin service entrypoints
│   │   ├── chat-api/            # HTTP API: auth, channels, membership (PostgreSQL)
│   │   ├── ws-gateway/          # Real-time WebSocket gateway (DB-free, RabbitMQ)
│   │   └── message-delivery/    # Durable persistence & fan-out worker (PostgreSQL + RabbitMQ)
│   ├── internal/
│   │   ├── services/            # Isolated service verticals (chatapi, gateway, delivery)
│   │   ├── shared/              # Cross-cutting packages (events, store, rabbitmq, authkit, httpx, env, runtime)
│   │   └── testsupport/         # Owned Docker PostgreSQL/RabbitMQ test fixtures
│   ├── db/                      # Goose migrations & sqlc queries
│   └── tests/integration/       # Cross-service livechat proofs
├── clients/
│   ├── web/                     # TypeScript + Vite Web UI
│   └── tui/                     # Go Bubble Tea terminal UI
├── infra/
│   ├── scripts/                 # dev-stack.sh, rabbitmq.sh, generate-dev-cert.sh
│   └── secrets/                 # Gitignored local TLS certs
└── docs/                        # Architecture & agent documentation
```

## Local development

### Configuration

Copy `.env.example` to `.env` at the repository root and set your PostgreSQL URL and JWT secret:

```bash
cp .env.example .env
```

Standardized environment variables:

| Services | Variables |
| --- | --- |
| `chat-api`, `message-delivery` | `DATABASE_URL` |
| `ws-gateway`, `message-delivery` | `RABBITMQ_URL` |
| `chat-api`, `ws-gateway` | `JWT_SECRET`, `TLS_CERT_FILE`, `TLS_KEY_FILE`, `ALLOWED_ORIGINS` |
| `chat-api` | `API_PUBLIC_ADDR`, `API_INTERNAL_ADDR` |
| `ws-gateway` | `WS_PUBLIC_ADDR` *(optional `WS_INTERNAL_ADDR`)* |

Generate a local TLS certificate (stored in `infra/secrets/`):

```bash
./infra/scripts/generate-dev-cert.sh --trust
```

### Commands

```bash
make build              # Build Go server binaries, TUI, and Web UI
make test               # Run server, TUI, and Web UI unit tests
make test-integration   # Run Docker-backed Go integration suite
make vet                # Run go vet across server and TUI
make check              # Run vet, unit tests, and go mod tidy -diff
make dev-up             # Start RabbitMQ + chat-api + ws-gateway + message-delivery
make dev-down           # Stop backend processes and RabbitMQ
make dev-status         # Check local process status
make dev-logs           # Tail local logs
```
