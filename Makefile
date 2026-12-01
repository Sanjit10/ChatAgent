.DEFAULT_GOAL := check

MISE ?= mise
MISE_EXEC := $(MISE) exec --
GOLANGCI_LINT := $(shell $(MISE) which golangci-lint 2>/dev/null || echo golangci-lint)

.PHONY: setup build test test-server test-integration test-tui test-web vet fmt fmt-check lint check generate dev-up dev-down dev-status dev-logs

setup:
	$(MISE) install

build:
	cd server && go build ./cmd/...
	cd clients/tui && go build -o /dev/null .
	cd clients/web && ./node_modules/.bin/tsc --noEmit && ./node_modules/.bin/vite build

test: test-server test-tui test-web

test-server:
	cd server && go test -race ./...

test-integration:
	cd server && go test -race -tags=integration -count=1 -timeout=5m ./...

test-tui:
	cd clients/tui && go test ./...

test-web:
	cd clients/web && ./node_modules/.bin/vitest run

vet:
	cd server && go vet ./... && go vet -tags=integration ./...
	cd clients/tui && go vet ./...

fmt:
	cd server && $(MISE_EXEC) "$(GOLANGCI_LINT)" fmt

fmt-check:
	cd server && $(MISE_EXEC) "$(GOLANGCI_LINT)" fmt --diff

lint:
	cd server && $(MISE_EXEC) "$(GOLANGCI_LINT)" config verify && $(MISE_EXEC) "$(GOLANGCI_LINT)" run

check: vet fmt-check lint test
	cd server && go mod tidy -diff

generate:
	cd server && sqlc generate

dev-up:
	./infra/scripts/dev-stack.sh up

dev-down:
	./infra/scripts/dev-stack.sh down

dev-status:
	./infra/scripts/dev-stack.sh status

dev-logs:
	./infra/scripts/dev-stack.sh logs
