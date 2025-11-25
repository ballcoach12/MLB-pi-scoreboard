# MLB LED Scoreboard Makefile
.PHONY: build test clean run lint fmt help install-deps cross-compile

# Variables
BINARY_NAME=mlb-scoreboard
CMD_DIR=./cmd/scoreboard
BUILD_DIR=./bin
VERSION?=$(shell git describe --tags --abbrev=0 2>/dev/null || echo "dev")
COMMIT=$(shell git rev-parse --short HEAD)
DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt

# Build flags
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.Date=$(DATE)"

# Default target
all: fmt lint test build

# Help target
help: ## Display this help message
	@echo "MLB LED Scoreboard Build System"
	@echo ""
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development targets
fmt: ## Format Go code
	$(GOFMT) ./...

lint: ## Run linting (requires golangci-lint)
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run ./...

install-deps: ## Install project dependencies
	$(GOMOD) tidy
	$(GOMOD) download

# Build targets
build: ## Build the application
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)

build-debug: ## Build with debug symbols
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -gcflags="all=-N -l" -o $(BUILD_DIR)/$(BINARY_NAME)-debug $(CMD_DIR)

# Cross-compilation targets for Raspberry Pi
cross-compile: cross-compile-arm64 cross-compile-armv7 ## Cross-compile for all ARM architectures

cross-compile-arm64: ## Cross-compile for ARM64 (Raspberry Pi 4+)
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 $(CMD_DIR)

cross-compile-armv7: ## Cross-compile for ARMv7 (Raspberry Pi 3)
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm GOARM=7 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-armv7 $(CMD_DIR)

# Test targets
test: ## Run tests
	$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-race: ## Run tests with race detection
	$(GOTEST) -race -v ./...

# Runtime targets
run: ## Run the application
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR) && $(BUILD_DIR)/$(BINARY_NAME)

run-dev: ## Run in development mode with hot reload (requires air)
	@which air > /dev/null || (echo "air not installed. Run: go install github.com/cosmtrek/air@latest" && exit 1)
	air

# Emulation mode for development without hardware
run-emulation: ## Run in emulation mode for development
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR) && EMULATION_MODE=true $(BUILD_DIR)/$(BINARY_NAME) --emulate --demo

# Deployment targets
install: build ## Install to system (requires sudo)
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "Installed $(BINARY_NAME) to /usr/local/bin/"

uninstall: ## Uninstall from system (requires sudo)
	sudo rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "Uninstalled $(BINARY_NAME)"

# Docker targets
docker-build: ## Build Docker image
	docker build -t mlb-scoreboard:$(VERSION) -f docker/Dockerfile .

docker-run: ## Run in Docker container
	docker run --rm -it mlb-scoreboard:$(VERSION)

docker-compose-up: ## Start services with docker-compose
	cd docker && docker-compose up -d

docker-compose-down: ## Stop services with docker-compose
	cd docker && docker-compose down

# Deployment scripts (new)
build-all: ## Build for all platforms using build.sh
	./scripts/build.sh all

build-arm64: ## Build for ARM64 (Pi 4+) using build.sh
	./scripts/build.sh arm64

build-armv7: ## Build for ARMv7 (Pi 2/3) using build.sh
	./scripts/build.sh armv7

build-armv6: ## Build for ARMv6 (Pi Zero/1) using build.sh
	./scripts/build.sh armv6

build-release: ## Build release packages using build.sh
	./scripts/build.sh release

deploy: ## Deploy to Raspberry Pi (requires REMOTE_HOST env var)
	@if [ -z "$(REMOTE_HOST)" ]; then \
		echo "Error: REMOTE_HOST environment variable is required"; \
		echo "Usage: REMOTE_HOST=raspberrypi.local make deploy"; \
		exit 1; \
	fi
	./scripts/deploy.sh deploy

deploy-status: ## Check deployment status (requires REMOTE_HOST)
	@if [ -z "$(REMOTE_HOST)" ]; then \
		echo "Error: REMOTE_HOST environment variable is required"; \
		exit 1; \
	fi
	./scripts/deploy.sh status

deploy-logs: ## View deployment logs (requires REMOTE_HOST)
	@if [ -z "$(REMOTE_HOST)" ]; then \
		echo "Error: REMOTE_HOST environment variable is required"; \
		exit 1; \
	fi
	./scripts/deploy.sh logs

create-pi-image: ## Create Raspberry Pi SD card image (requires sudo)
	sudo ./scripts/create-pi-image.sh

# Maintenance targets
clean: ## Clean build artifacts
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

deps-update: ## Update dependencies
	$(GOGET) -u ./...
	$(GOMOD) tidy

security-scan: ## Run security scan (requires gosec)
	@which gosec > /dev/null || (echo "gosec not installed. Run: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest" && exit 1)
	gosec ./...

# Development setup
dev-setup: ## Set up development environment
	$(GOMOD) tidy
	@echo "Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest || echo "Failed to install golangci-lint"
	@go install github.com/cosmtrek/air@latest || echo "Failed to install air"
	@go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest || echo "Failed to install gosec"
	@echo "Development environment setup complete!"

# Release targets
release: clean ## Build release artifacts with build.sh
	./scripts/build.sh release
	@echo "Release $(VERSION) built successfully"
	@ls -la $(BUILD_DIR)/

.DEFAULT_GOAL := help