.PHONY: build run test clean deps migrate

GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=feature-flags
BINARY_PATH=./cmd/server

build:
	$(GOBUILD) -o $(BINARY_NAME) $(BINARY_PATH)

run:
	$(GOCMD) run $(BINARY_PATH)/main.go

deps:
	$(GOMOD) download
	$(GOMOD) tidy

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

migrate-up:
	go run ./cmd/migrate/main.go up

migrate-down:
	go run ./cmd/migrate/main.go down

migrate-status:
	go run ./cmd/migrate/main.go status

migrate-version:
	go run ./cmd/migrate/main.go version

migrate-reset:
	go run ./cmd/migrate/main.go reset

migrate-create:
	@echo "Usage: make migrate-create NAME=migration_name"
	go run ./cmd/migrate/main.go create $(NAME)

install-goose:
	go install github.com/pressly/goose/v3/cmd/goose@latest

migrate-help:
	@echo "🦆 Goose Migration Commands:"
	@echo ""
	@echo "Basic commands:"
	@echo "  make migrate-up         # Apply all pending migrations"
	@echo "  make migrate-down       # Roll back latest migration"
	@echo "  make migrate-status     # Show migration status"
	@echo "  make migrate-version    # Show current version"
	@echo ""
	@echo "Advanced commands:"
	@echo "  make migrate-reset      # Roll back ALL migrations"
	@echo "  make migrate-create NAME=add_something  # Create new migration"
	@echo ""
	@echo "Database utilities:"
	@echo "  make db-clean          # Clean all tables (dangerous!)"
	@echo "  make docker-up         # Start PostgreSQL + Redis"
	@echo ""
	@echo "Environment:"
	@echo "  DATABASE_URL - Connection string (default: local postgres)"