.PHONY: check fmt fmt-check hooks lint pre-commit test

fmt:
	golangci-lint fmt

fmt-check:
	golangci-lint fmt --diff

lint:
	golangci-lint run

test:
	go test ./...

check: fmt-check lint test

hooks:
	pre-commit install

pre-commit:
	pre-commit run --all-files
