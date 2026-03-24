.PHONY: proto-gen proto-lint proto-breaking build test test-integration clean \
       migrate-up migrate-down migrate-up-% migrate-down-% \
       ensure-migrate \
       docker-build docker-build-% \
       infra-up infra-down infra-logs \
       run-% seed stop-all

# Database connection defaults (override via env vars)
DB_HOST     ?= localhost
DB_PORT     ?= 5432
DB_USER     ?= betting
DB_PASSWORD ?= betting_secret
DB_SSLMODE  ?= disable

SERVICES     := identity wallet odds betting api-gateway
DOCKER_REPO  ?= go-betting-app
DOCKER_TAG   ?= latest
COMPOSE_FILE := build/docker-compose.yml

proto-gen:
	@bash scripts/proto-gen.sh

proto-lint:
	@buf lint

proto-breaking:
	@buf breaking --against '.git#branch=main'

build:
	@echo "Building all services..."
	@for svc in $(SERVICES); do \
		echo "  cmd/$$svc"; \
		go build -o bin/$$svc ./cmd/$$svc; \
	done

test:
	@go test ./... -v

# Integration tests (requires Docker, uses testcontainers)
test-integration:
	@go test -tags=integration ./... -v

clean:
	@rm -rf gen/go bin/

# --- Run ---

# Run a single service locally: make run-identity
run-%:
	@go run ./cmd/$* --config configs/$*.yaml

# Run all services locally in the background
run-all:
	@for svc in $(SERVICES); do \
		echo "Starting $$svc..."; \
		go run ./cmd/$$svc --config configs/$$svc.yaml & \
	done; \
	echo "All services started in background. Use 'killall go' to stop (not recommended) or manage PIDs."

# Seed the database with initial data
seed:
	@echo "Seeding databases..."
	@go run cmd/seeder/main.go

# Stop all services by looking up their PIDs via ports
stop-all:
	@echo "Stopping all processes listening on 8080 and 50051-50054..."
	@lsof -ti :50051-50054,8080 | xargs kill 2>/dev/null || true
	@echo "Stopped."

# --- Migrations ---

# Install the `migrate` CLI if missing.
ensure-migrate:
	@command -v migrate >/dev/null 2>&1 || ( \
		echo "Installing golang-migrate CLI (migrate)..." && \
		go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
	)

# Run all migrations for all services
migrate-up:
	@for svc in $(SERVICES); do \
		echo "Migrating up: $${svc}_db"; \
		migrate -path migrations/$$svc -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$${svc}_db?sslmode=$(DB_SSLMODE)" up; \
	done

# Rollback all migrations for all services
migrate-down:
	@for svc in $(SERVICES); do \
		echo "Migrating down: $${svc}_db"; \
		migrate -path migrations/$$svc -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$${svc}_db?sslmode=$(DB_SSLMODE)" down -all; \
	done

# Per-service targets: make migrate-up-identity, make migrate-down-wallet, etc.
migrate-up-%:
	@echo "Migrating up: $*_db"
	@migrate -path migrations/$* -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$*_db?sslmode=$(DB_SSLMODE)" up

migrate-down-%:
	@echo "Migrating down: $*_db"
	@migrate -path migrations/$* -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$*_db?sslmode=$(DB_SSLMODE)" down -all

# --- Docker ---

# Build Docker images for all services
docker-build:
	@for svc in $(SERVICES); do \
		echo "Building image: $(DOCKER_REPO)/$$svc:$(DOCKER_TAG)"; \
		docker build -f build/Dockerfile.$$svc -t $(DOCKER_REPO)/$$svc:$(DOCKER_TAG) .; \
	done

# Build a single service image: make docker-build-identity
docker-build-%:
	@echo "Building image: $(DOCKER_REPO)/$*:$(DOCKER_TAG)"
	@docker build -f build/Dockerfile.$* -t $(DOCKER_REPO)/$*:$(DOCKER_TAG) .

# --- Infrastructure (Docker Compose) ---

infra-up:
	@docker compose -f $(COMPOSE_FILE) up -d

infra-down:
	@docker compose -f $(COMPOSE_FILE) down

infra-logs:
	@docker compose -f $(COMPOSE_FILE) logs -f
