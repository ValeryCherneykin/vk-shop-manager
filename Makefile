.PHONY: help run build test lint fmt clean docker-build docker-up docker-down deps install

# ============================================
# VK Shop Manager - Makefile
# ============================================

# Default target
.DEFAULT_GOAL := help

# Variables
APP_NAME := vk-shop-manager
MAIN_PATH := ./cmd/main.go
BUILD_DIR := ./bin
DOCKER_COMPOSE := docker-compose.yml

# Go variables
GOBASE := $(shell pwd)
GOBIN := $(GOBASE)/bin
GOCMD := go
GOBUILD := $(GOCMD) build
GORUN := $(GOCMD) run
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

## help: Display this help message
help:
	@echo "VK Shop Manager - Available commands:"
	@echo ""
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## run: Run the application locally
run:
	@echo "Running $(APP_NAME)..."
	@$(GORUN) $(MAIN_PATH)

## build: Build the application binary
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "Binary built: $(BUILD_DIR)/$(APP_NAME)"

## test: Run all tests
test:
	@echo "Running tests..."
	@$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo "Tests completed"

## test-coverage: Run tests with coverage report
test-coverage: test
	@echo "Generating coverage report..."
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## lint: Run golangci-lint
lint:
	@echo "Running linter..."
	@golangci-lint run --config .golangci.yml
	@echo "Linting completed"

## lint-fix: Run golangci-lint with auto-fix
lint-fix:
	@echo "Running linter with auto-fix..."
	@golangci-lint run --config .golangci.yml --fix
	@echo "Linting with fix completed"

## fmt: Format code with gofumpt
fmt:
	@echo "Formatting code..."
	@gofumpt -l -w .
	@echo "Code formatted"

## clean: Remove build artifacts and cache
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@$(GOCMD) clean -cache -testcache
	@echo "Cleaned"

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	@$(GOMOD) download
	@$(GOMOD) verify
	@echo "Dependencies downloaded"

## tidy: Tidy go.mod and go.sum
tidy:
	@echo "Tidying dependencies..."
	@$(GOMOD) tidy
	@echo "Dependencies tidied"

## install: Install required tools (golangci-lint, gofumpt)
install:
	@echo "Installing development tools..."
	@$(GOCMD) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@$(GOCMD) install mvdan.cc/gofumpt@latest
	@echo "Tools installed"

## docker-build: Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):latest .
	@echo "Docker image built: $(APP_NAME):latest"

## docker-up: Start services with docker-compose
docker-up:
	@echo "Starting services with docker-compose..."
	@docker-compose -f $(DOCKER_COMPOSE) up -d
	@echo "Services started"

## docker-down: Stop services with docker-compose
docker-down:
	@echo "Stopping services with docker-compose..."
	@docker-compose -f $(DOCKER_COMPOSE) down
	@echo "Services stopped"

## docker-logs: View docker-compose logs
docker-logs:
	@docker-compose -f $(DOCKER_COMPOSE) logs -f

## docker-restart: Restart docker-compose services
docker-restart: docker-down docker-build docker-up
	@echo "Services restarted"

## check: Run all checks (fmt, lint, test)
check: fmt lint test
	@echo "All checks passed!"

## pre-commit: Run before committing (fmt, lint, test)
pre-commit: check
	@echo "Ready to commit!"
