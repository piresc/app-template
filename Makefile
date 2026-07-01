# app-template Makefile

# Go binary path
GO := /usr/local/go/bin/go
GOFLAGS := -v
MODULE := github.com/piresc/app-template

# Tool binaries
GOLANGCI_LINT := $(shell which golangci-lint 2>/dev/null || echo "golangci-lint")
GOSEC := $(shell which gosec 2>/dev/null || echo "gosec")
GOVULNCHECK := $(shell which govulncheck 2>/dev/null || echo "govulncheck")
K6 := $(shell which k6 2>/dev/null || echo "k6")

# Docker
DOCKER_COMPOSE := docker compose
COMPOSE_FILE := deploy/local/docker-compose.yml

# Migration
MIGRATE := $(shell which migrate 2>/dev/null || echo "migrate")

# Coverage
COVERAGE_DIR := .coverage
COVERAGE_FILE := $(COVERAGE_DIR)/coverage.out
COVERAGE_HTML := $(COVERAGE_DIR)/coverage.html

# Services
SERVICES := users gateway widget

# Build info
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)"

.PHONY: help build test test-coverage bench lint security proto \
        docker-up docker-down migrate-up migrate-down migrate-create \
        ci clean tools fmt vet mod generate

## help: Show this help message
help:
	@echo "app-template - Developer Experience"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /' | sort
	@echo ""
	@echo "Services: $(SERVICES)"

## build: Build all service binaries
build:
	@echo "==> Building all services..."
	@for svc in $(SERVICES); do \
		echo "  Building $$svc..."; \
		$(GO) build $(GOFLAGS) $(LDFLAGS) -o bin/$$svc ./cmd/$$svc; \
	done
	@echo "==> Build complete. Binaries in ./bin/"

## build-service: Build a single service (usage: make build-service SVC=users)
build-service:
	@if [ -z "$(SVC)" ]; then echo "Error: SVC not set. Usage: make build-service SVC=users"; exit 1; fi
	@echo "==> Building $(SVC)..."
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o bin/$(SVC) ./cmd/$(SVC)

## test: Run all tests with race detector (short mode)
test:
	@echo "==> Running tests..."
	$(GO) test -race -short -count=1 ./...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "==> Running tests with coverage..."
	@mkdir -p $(COVERAGE_DIR)
	$(GO) test -race -coverprofile=$(COVERAGE_FILE) -covermode=atomic ./...
	$(GO) tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	$(GO) tool cover -func=$(COVERAGE_FILE) | tail -1
	@echo "==> Coverage report: $(COVERAGE_HTML)"

## test-integration: Run integration tests (requires docker services)
test-integration:
	@echo "==> Running integration tests..."
	$(GO) test -race -count=1 -tags=integration ./...

## bench: Run benchmarks
bench:
	@echo "==> Running benchmarks..."
	$(GO) test -bench=. -benchmem -run=^$$ ./...

## lint: Run golangci-lint
lint:
	@echo "==> Running linter..."
	$(GOLANGCI_LINT) run ./...

## fmt: Format code
fmt:
	@echo "==> Formatting code..."
	$(GO) fmt ./...
	@echo "==> Checking for unformatted files..."
	@test -z "$$(gofmt -l .)" || (echo "Files need formatting:"; gofmt -l .; exit 1)

## vet: Run go vet
vet:
	@echo "==> Running go vet..."
	$(GO) vet ./...

## security: Run security scanners (gosec + govulncheck)
security:
	@echo "==> Running gosec..."
	$(GOSEC) -quiet ./...
	@echo ""
	@echo "==> Running govulncheck..."
	$(GOVULNCHECK) ./...
	@echo ""
	@echo "==> Security scan complete."

## proto: Generate protobuf/gRPC code
proto:
	@echo "==> Generating protobuf code..."
	@buf generate
	@echo "==> Proto generation complete."

## docker-up: Start all services with docker compose
docker-up:
	@echo "==> Starting docker compose services..."
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) up -d
	@echo "==> Waiting for services to be healthy..."
	@sleep 5
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) ps
	@echo ""
	@echo "Services:"
	@echo "  PostgreSQL (gateway): localhost:5432"
	@echo "  PostgreSQL (users):   localhost:5433"
	@echo "  PostgreSQL (widget):  localhost:5434"
	@echo "  Redis (gateway):      localhost:6379"
	@echo "  Redis (users):        localhost:6380"
	@echo "  Redis (widget):       localhost:6381"
	@echo "  NATS:                 localhost:4222 (monitoring: localhost:8222)"

## docker-down: Stop all docker compose services
docker-down:
	@echo "==> Stopping docker compose services..."
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) down -v

## docker-logs: Tail docker compose logs
docker-logs:
	$(DOCKER_COMPOSE) -f $(COMPOSE_FILE) logs -f

## migrate-up: Run migrations for a service (usage: make migrate-up SVC=users DATABASE_URL=...)
migrate-up:
	@if [ -z "$(SVC)" ]; then echo "Error: SVC not set. Usage: make migrate-up SVC=users DATABASE_URL=..."; exit 1; fi
	@echo "==> Running migrations for $(SVC)..."
	$(MIGRATE) -path db/migrations/$(SVC) -database "$(DATABASE_URL)" up
	@echo "==> Migrations complete."

## migrate-down: Rollback last migration for a service (usage: make migrate-down SVC=users DATABASE_URL=...)
migrate-down:
	@if [ -z "$(SVC)" ]; then echo "Error: SVC not set. Usage: make migrate-down SVC=users DATABASE_URL=..."; exit 1; fi
	@echo "==> Rolling back migrations for $(SVC)..."
	$(MIGRATE) -path db/migrations/$(SVC) -database "$(DATABASE_URL)" down 1
	@echo "==> Rollback complete."

## migrate-create: Create a new migration (usage: make migrate-create SVC=widget NAME=add_index)
migrate-create:
	@if [ -z "$(NAME)" ] || [ -z "$(SVC)" ]; then echo "Usage: make migrate-create SVC=widget NAME=add_index"; exit 1; fi
	$(MIGRATE) create -ext sql -dir db/migrations/$(SVC) -seq $(NAME)

## ci: Run all checks locally (mirrors CI pipeline)
ci: fmt vet lint security test-coverage build
	@echo ""
	@echo "============================================"
	@echo "  All CI checks passed!"
	@echo "============================================"

## clean: Remove build artifacts and caches
clean:
	@echo "==> Cleaning..."
	@rm -rf bin/
	@rm -rf $(COVERAGE_DIR)/
	@$(GO) clean -cache -testcache
	@echo "==> Clean complete."

## tools: Install development tools
tools:
	@echo "==> Installing development tools..."
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GO) install github.com/securego/gosec/v2/cmd/gosec@latest
	$(GO) install golang.org/x/vuln/cmd/govulncheck@latest
	$(GO) install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	$(GO) install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	$(GO) install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	$(GO) install github.com/bufbuild/buf/cmd/buf@latest
	@echo "==> Tools installed."

## mod: Tidy and verify go modules
mod:
	@echo "==> Tidying modules..."
	$(GO) mod tidy
	$(GO) mod verify

## generate: Run go generate
generate:
	@echo "==> Running go generate..."
	$(GO) generate ./...
