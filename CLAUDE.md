# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run Commands

```bash
# Infrastructure (Postgres, Redis, Kafka, Zookeeper)
make infra-up
make infra-down

# Database migrations (requires golang-migrate CLI)
make ensure-migrate
make migrate-up          # all services
make migrate-up-betting  # per-service variant

# Run services
make run-all             # all services in background
make run-identity        # single service
make stop-all

# Build
make build               # all services → bin/

# Proto code generation
make proto-gen           # buf lint + buf generate → gen/go/

# Seed initial data
make seed
```

## Testing

```bash
# Unit tests
make test
go test ./internal/identity/... -v
go test ./internal/identity/usecase -v -run TestRegister_ValidationErrors

# Integration tests (require Docker)
make test-integration
go test -tags=integration ./internal/wallet/repository/postgres -count=1 -v
```

**Note:** If Go module resolution fails in the IDE, prefix with:
```bash
env GOMODCACHE="$(go env GOPATH)/pkg/mod" GOCACHE="$(go env GOPATH)/pkg/cache/go-build" go test ./...
```

## Architecture

Four gRPC microservices + one HTTP API Gateway:

```
HTTP Client → API Gateway (:8080) → Identity (:50051)
                                  → Wallet   (:50052)
                                  → Odds     (:50053)
                                  → Betting  (:50054)
```

The API Gateway uses **gRPC-Gateway** to proxy HTTP/JSON to the underlying gRPC services.

**Async events via Kafka topics:** `bet.placed`, `bet.settled`, `match.event`
- Betting service consumes `match.event` to grade and settle bets.
- Services publish events after state changes.

**Inter-service calls (synchronous):**
- Betting → Odds: validates selections and fetches current odds
- Betting → Wallet: reserves / debits funds
- JWT tokens are forwarded via gRPC metadata interceptors

## Clean Architecture (per service)

Every service follows the same four-layer structure. Dependencies point inward only:

```
Handler → UseCase → Domain ← Repository
```

| Layer | Path | Constraint |
|---|---|---|
| Domain | `internal/<svc>/domain/` | stdlib only; pure Go structs + repository interfaces |
| UseCase | `internal/<svc>/usecase/` | depends on domain interfaces + `pkg/*` |
| Repository | `internal/<svc>/repository/postgres/` | implements domain interfaces via GORM |
| Handler | `internal/<svc>/handler/grpc/` | proto ↔ domain translation; calls `apperr.ToGRPCStatus` |

**Wiring** happens in `cmd/<svc>/main.go`:
```go
repo := postgres.NewUserRepository(db, log)
uc   := usecase.New(repo, authMgr, log)
srv  := grpchandler.NewServer(uc)
```

## Shared Packages (`pkg/`)

| Package | Purpose |
|---|---|
| `pkg/config` | Viper YAML + env var loading (prefix `APP_`) |
| `pkg/auth` | JWT generation & validation (`auth.Manager`) |
| `pkg/database` | GORM connect + AutoMigrate + zapgorm2 |
| `pkg/errors` | Typed app errors with gRPC mapping (`apperr.*`) |
| `pkg/id` | UUID generation/validation |
| `pkg/logger` | Zap + request-ID context propagation |
| `pkg/interceptor` | gRPC unary interceptors: recovery → logging → auth |

## Error Handling

Use typed constructors from `pkg/errors` (imported as `apperr`). Never return raw `fmt.Errorf` from use cases or handlers.

```go
apperr.NotFound("identity.GetUser", "user not found")
apperr.Validation("identity.Register", "email is required")
apperr.Conflict("identity.Register", "email already exists")
apperr.Internal("identity.Register", err)
apperr.Wrap("identity.Register", err)  // preserves Kind if already *apperr.Error
```

Op string format: `"<layer>.<Method>"` (e.g., `"postgres.GetByID"`, `"wallet.ReserveFunds"`).

In repositories, map GORM errors:
```go
if errors.Is(err, gorm.ErrRecordNotFound) {
    return nil, apperr.NotFound("postgres.GetByID", "not found")
}
// Postgres unique constraint violation pgconn.PgError code 23505 → apperr.Conflict
```

## Naming Conventions

| Thing | Convention |
|---|---|
| Repository interface | `<Entity>Repository` |
| UseCase struct | `UseCase` (one per service); constructor `New` |
| gRPC handler struct | `Server`; constructor `NewServer` |
| Repo constructor | `New<Entity>Repository`, returns domain interface |

## Database Conventions

- Schema managed by GORM AutoMigrate at startup (GORM tags on domain structs).
- `db.WithContext(ctx)` on every query.
- Table names set via `TableName()`, `snake_case` plural.
- Primary keys: `gorm:"column:<entity>_id;type:uuid;primaryKey"`.
- Monetary values: `BIGINT` cents — never `float`.
- Enums: `SMALLINT` mapping to Go `iota`; zero value is always `_UNSPECIFIED = 0`.

## Logging

Use **Uber Zap** exclusively. Never use `fmt.Println` or `log.Println`.

```go
log.Info("user registered", zap.String("user_id", user.ID))
```

Log levels: `Error` = internal failures, `Warn` = expected failures (validation, not-found), `Info` = successful business events, `Debug` = read-path operations.

Retrieve request-scoped logger via `logger.FromContext(ctx)`.

## Protobuf

- Sources: `api/proto/<svc>/v1/<svc>.proto`
- Generated: `gen/go/<svc>/v1/` (do not edit manually)
- Import alias pattern: `identityv1`, `walletv1`, `oddsv1`, `bettingv1`

## Testing Requirements

Every new feature must include unit tests AND integration tests (where applicable).

- **Use case tests**: manual mock struct implementing the domain repository interface
- **Handler tests**: manual mock implementing the use case interface (define `<Svc>UseCase` interface for testability)
- **Repository integration tests**: use `testcontainers-go` Postgres; tag with `//go:build integration`
- Use `zap.NewNop()` or `zaptest.NewLogger(t)` for test loggers
- Table-driven tests with `t.Parallel()` where safe

## Key Design Patterns

- **Optimistic locking**: wallet balance uses a `version` column; concurrent updates retry on mismatch.
- **Idempotency keys**: `PlaceBet` accepts `idempotency_key` to prevent duplicate bets.
- **Saga / compensating transactions**: bet placement uses fund reservations released on failure.
- **skipMethods**: unauthenticated RPCs (Register, Login) are excluded from the auth interceptor.
