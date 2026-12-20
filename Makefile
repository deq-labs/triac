.PHONY: dev down test-go test-py lint fmt hooks

hooks:
	git config core.hooksPath .githooks
	
fmt:
	go fmt github.com/deq-labs/triac/...
	uv run --directory tools ruff format .

dev:
	docker compose up -d --wait

down:
	docker compose down

test-go:
	go test github.com/deq-labs/triac/...

test-py:
	uv run --directory tools pytest

lint:
	go vet github.com/deq-labs/triac/...
	uv run --directory tools ruff check .
	uv run --directory tools ruff format --check .
