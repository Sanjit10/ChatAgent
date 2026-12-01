.DEFAULT_GOAL := check

.PHONY: build test test-server test-integration test-tui test-web vet check generate dev-up dev-down dev-status dev-logs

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

check: vet test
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
