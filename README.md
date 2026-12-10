# ChatAgent

Group chat with a [Go backend](server/), [web client](clients/web/README.md), and
[terminal client](clients/tui/). See [system design](docs/system-design.md), the
[HTTP](contracts/http-api.md) and [WebSocket](contracts/ws-events.md) contracts, or [AGENTS.md](AGENTS.md).

## Local development

With mise installed, run `make setup` for the [pinned tooling](mise.toml). If mise isn't active
in your shell, run the other targets via `mise exec -- make <target>`. Docker is required for
the local broker and integration fixtures; PostgreSQL for the dev stack is external.

1. Copy [`.env.example`](.env.example) to `.env`; set `DATABASE_URL` and `JWT_SECRET`.
2. [Apply the database migrations](#database-setup-and-code-generation).
3. Run `./infra/scripts/generate-dev-cert.sh` if the TLS files do not exist. Add `--trust`
   only if you want to change local certificate trust.
4. Run `make dev-up` for RabbitMQ and the three Go services. Run the
   [web client](clients/web/README.md#commands) separately.

Use `make dev-status`, `make dev-logs`, and `make dev-down` to manage the stack.
`make dev-down` preserves broker data; `infra/scripts/rabbitmq.sh reset` deletes it.
For other targets, see the [Makefile](Makefile).

### Database setup and code generation

Apply the Goose migrations in [`server/db/migrations/`](server/db/migrations/) to the database
identified by `DATABASE_URL` before starting the stack. Startup does not provision or migrate it.
After changing schema or queries, run `make generate` from the root to regenerate the sqlc store.

### Testing

- `make check` runs format/lint, vet, unit tests, and module tidiness. Install the
  [web dependencies](clients/web/README.md#commands) first.
- `make test-integration` runs the tagged Go suite with disposable Docker fixtures, not the
  developer database or broker. Tests clean up their containers during normal teardown.
  After a forced kill, check for orphaned `chatserver-test-*` containers and remove only
  those owned by the interrupted run.
