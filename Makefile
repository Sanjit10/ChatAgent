.DEFAULT_GOAL := check

MISE ?= mise
MISE_EXEC := $(MISE) exec --

.PHONY: setup versions build check fmt fmt-check generate hooks lint pre-commit test test-browser test-integration tidy tidy-check vet

setup:
	$(MISE) install go golangci-lint pre-commit sqlc node

versions:
	$(MISE_EXEC) go version
	$(MISE_EXEC) golangci-lint version
	$(MISE_EXEC) pre-commit --version
	$(MISE_EXEC) sqlc version
	$(MISE_EXEC) node --version

build:
	$(MISE_EXEC) go build ./cmd/...

fmt:
	$(MISE_EXEC) golangci-lint fmt

fmt-check:
	$(MISE_EXEC) golangci-lint fmt --diff

lint:
	$(MISE_EXEC) golangci-lint run

test:
	$(MISE_EXEC) go test ./...

test-browser:
	$(MISE_EXEC) node --test web/test-client/app_test.cjs

test-integration: test-browser
	$(MISE_EXEC) go test -tags=integration -count=1 -timeout=5m -v ./...

vet:
	$(MISE_EXEC) go vet ./...

tidy:
	$(MISE_EXEC) go mod tidy

tidy-check:
	$(MISE_EXEC) go mod tidy -diff

check: tidy-check fmt-check lint vet test test-browser

generate:
	$(MISE_EXEC) sqlc generate

hooks:
	$(MISE_EXEC) pre-commit install

pre-commit:
	$(MISE_EXEC) pre-commit run --all-files
