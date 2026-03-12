.PHONY: proto-gen proto-lint proto-breaking build test clean \
       migrate-up migrate-down migrate-up-% migrate-down-%

# Database connection defaults (override via env vars)
DB_HOST     ?= localhost
DB_PORT     ?= 5432
DB_USER     ?= betting
DB_PASSWORD ?= betting_secret
DB_SSLMODE  ?= disable

SERVICES := identity wallet odds betting

proto-gen:
	@bash scripts/proto-gen.sh

proto-lint:
	@buf lint

proto-breaking:
	@buf breaking --against '.git#branch=main'

build:
	@echo "Building all services..."
	@go build ./...

test:
	@go test ./... -v

clean:
	@rm -rf gen/go

# --- Migrations ---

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
