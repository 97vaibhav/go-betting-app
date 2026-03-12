.PHONY: proto-gen proto-lint proto-breaking build test clean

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
