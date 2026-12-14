# Makefile for go-infra-tools
# Cross-platform build, test, and release automation

.PHONY: help build test test-integration cover lint fmt vet clean release docker install uninstall

# Variables
BINARY_NAME := go-infra-tools
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(shell git rev-parse HEAD) -X main.date=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
BIN_DIR := ./bin
DIST_DIR := ./dist

# Default target
help: ## Show this help
	@echo "go-infra-tools - Makefile targets"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"; printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development
fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

lint: ## Run golangci-lint
	golangci-lint run --timeout=10m

# Testing
test: ## Run unit tests
	go test -v -race -coverprofile=coverage.out ./...

test-integration: ## Run integration tests (requires cloud credentials)
	go test -v -tags=integration ./...

test-short: ## Run short tests only
	go test -short ./...

cover: test ## Generate coverage report
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

bench: ## Run benchmarks
	go test -bench=. -benchmem ./...

# Building
build: ## Build for current platform
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY_NAME) ./cmd/$(BINARY_NAME)

build-all: ## Build for all platforms
	@mkdir -p $(DIST_DIR)
	@for os in linux darwin windows; do \
		for arch in amd64 arm64; do \
			if [ "$$os" = "windows" ] && [ "$$arch" = "arm64" ]; then continue; fi; \
			echo "Building for $$os/$$arch..."; \
			GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY_NAME)-$$os-$$arch$${os##windows} ./cmd/$(BINARY_NAME); \
		done; \
	done

# Release
release: build-all ## Create release archives
	@mkdir -p $(DIST_DIR)/release
	@for file in $(DIST_DIR)/$(BINARY_NAME)-*; do \
		if [ -f "$$file" ]; then \
			base=$$(basename "$$file"); \
			tar -czf $(DIST_DIR)/release/$${base}.tar.gz -C $(DIST_DIR) $$base; \
			zip -j $(DIST_DIR)/release/$${base}.zip $$file; \
		fi; \
	done
	@cd $(DIST_DIR)/release && sha256sum * > checksums.txt
	@echo "Release artifacts in $(DIST_DIR)/release/"

# Docker
docker-build: ## Build Docker image
	docker build -t go-infra-tools:$(VERSION) -t go-infra-tools:latest .

docker-push: ## Push Docker image to GHCR
	docker tag go-infra-tools:$(VERSION) ghcr.io/liraa021/go-infra-tools:$(VERSION)
	docker tag go-infra-tools:latest ghcr.io/liraa021/go-infra-tools:latest
	docker push ghcr.io/liraa021/go-infra-tools:$(VERSION)
	docker push ghcr.io/liraa021/go-infra-tools:latest

# Installation
install: build ## Install binary to /usr/local/bin
	sudo cp $(BIN_DIR)/$(BINARY_NAME) /usr/local/bin/

uninstall: ## Remove binary from /usr/local/bin
	sudo rm -f /usr/local/bin/$(BINARY_NAME)

# Code quality
check: fmt vet lint test ## Run all checks

# Cleanup
clean: ## Clean build artifacts
	rm -rf $(BIN_DIR) $(DIST_DIR) coverage.out coverage.html

# Dependencies
deps: ## Download and verify dependencies
	go mod download
	go mod verify

deps-update: ## Update dependencies
	go get -u ./...
	go mod tidy

# Documentation
docs: ## Generate documentation
	@echo "Generating docs..."
	@mkdir -p docs
	./bin/$(BINARY_NAME) --help > docs/cli-help.txt 2>&1 || true

# CI simulation
ci: check build-all ## Simulate CI locally

# Release preparation
prepare-release: check build-all ## Prepare release (run before tagging)
	@echo "Ready to release $(VERSION)"
	@echo "Run: git tag -a v$(VERSION) -m 'Release v$(VERSION)' && git push origin v$(VERSION)"