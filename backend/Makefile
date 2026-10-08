GO ?= go
export GOTOOLCHAIN ?= local
BIN := bin
VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo dev)
LDFLAGS := -s -w -X sevinde/internal/server.Version=$(VERSION)

.PHONY: run test seed build lint tidy clean

run:
	$(GO) run ./cmd/server

seed:
	$(GO) run ./cmd/seed

test:
	$(GO) test ./...

build:
	CGO_ENABLED=0 $(GO) build -ldflags "$(LDFLAGS)" -o $(BIN)/server ./cmd/server
	CGO_ENABLED=0 $(GO) build -ldflags "$(LDFLAGS)" -o $(BIN)/seed ./cmd/seed

lint:
	@unformatted="$$(gofmt -l .)"; if [ -n "$$unformatted" ]; then echo "gofmt needed:"; echo "$$unformatted"; exit 1; fi
	$(GO) vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run ./...; fi

tidy:
	$(GO) mod tidy

clean:
	rm -rf $(BIN)
