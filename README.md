## go-betting-app

### Dev note: Go modules in Cursor (avoiding `no required module provides package ...`)

In this workspace, `go test` may fail with errors like:

- `no required module provides package google.golang.org/grpc`

even when the dependency exists in `go.mod`. When this happens, running Go
commands with your normal GOPATH-backed module/build caches fixes resolution:

```bash
env \
  GOMODCACHE="$(go env GOPATH)/pkg/mod" \
  GOCACHE="$(go env GOPATH)/pkg/cache/go-build" \
  go test ./...
```

Wallet-specific:

```bash
env \
  GOMODCACHE="$(go env GOPATH)/pkg/mod" \
  GOCACHE="$(go env GOPATH)/pkg/cache/go-build" \
  go test ./internal/wallet/...
```

Wallet Postgres integration tests (requires Docker):

```bash
env \
  GOMODCACHE="$(go env GOPATH)/pkg/mod" \
  GOCACHE="$(go env GOPATH)/pkg/cache/go-build" \
  go test -tags=integration ./internal/wallet/repository/postgres -count=1
```

