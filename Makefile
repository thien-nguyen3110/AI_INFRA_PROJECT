.PHONY: help up down logs build run test clean

help:
	@echo "AgentOps Lite — Makefile"
	@echo ""
	@echo "Commands:"
	@echo "  make up          Start Docker services (DynamoDB Local + Admin UI)"
	@echo "  make down        Stop Docker services"
	@echo "  make logs        View Docker logs"
	@echo "  make build       Build the Go API binary"
	@echo "  make run         Run the API server locally (go run)"
	@echo "  make test        Run tests"
	@echo "  make clean       Remove build artifacts"
	@echo "  make create-table Create DynamoDB table (local)"

# Docker
up:
	docker compose up -d
	@echo "✓ DynamoDB Local running on http://localhost:8000"
	@echo "✓ DynamoDB Admin UI running on http://localhost:8001"

down:
	docker compose down

logs:
	docker compose logs -f

# Go
build:
	cd apps/api && go build -o bin/api ./cmd/api

run:
	cd apps/api && go run ./cmd/api

test:
	cd apps/api && go test -v ./...

clean:
	cd apps/api && rm -rf bin/

# Setup
create-table:
	cd apps/api && go run ./scripts/create_table.go --local

# Initial setup
setup: up create-table
	@echo "✓ Setup complete!"
	@echo "Next: make run"
