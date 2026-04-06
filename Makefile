# LOGOS - Linked Ontology Governance Open Standard
# Build System

BINARY    := logos
VERSION   := $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.1.0-dev")
COMMIT    := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE      := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS   := -s -w -X github.com/logos-project/logos/internal/version.Version=$(VERSION) \
             -X github.com/logos-project/logos/internal/version.Commit=$(COMMIT) \
             -X github.com/logos-project/logos/internal/version.Date=$(DATE)

.PHONY: all build build-linux test lint fmt vet sec proto ui docker clean help

all: lint test build ## Run lint, test, build

build: ## Build binary for current platform
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY) ./cmd/logos
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-server ./cmd/logos-server

build-linux: ## Cross-compile for linux/amd64
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-linux-amd64 ./cmd/logos
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/$(BINARY)-server-linux-amd64 ./cmd/logos-server

test: ## Run tests with race detector
	go test -race -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | tail -1

test-short: ## Run short tests only
	go test -short -race ./...

lint: ## Run linters
	golangci-lint run ./...

fmt: ## Format code
	gofmt -s -w .
	goimports -w .

vet: ## Run go vet
	go vet ./...

sec: ## Security scanning
	gosec ./...
	govulncheck ./...

fuzz: ## Run fuzz tests
	go test -fuzz=. -fuzztime=30s ./pkg/sparql/parser/...

proto: ## Generate protobuf code
	buf generate

ui: ## Build React UI
	cd ui && npm ci && npm run build

docker: ## Build Docker image
	docker build -t logos:$(VERSION) .

sbom: ## Generate SBOM
	syft logos -o spdx-json > sbom.json

clean: ## Clean build artifacts
	rm -rf bin/ coverage.out ui/dist

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'
