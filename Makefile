# SSH Portfolio Makefile

.PHONY: build run test clean dev docker-build docker-run format lint deps

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
BINARY_NAME=ssh-portfolio
BINARY_PATH=./bin/$(BINARY_NAME)
MAIN_PATH=./cmd/server

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p bin
	$(GOBUILD) -o $(BINARY_PATH) $(MAIN_PATH)
	@echo "Build complete: $(BINARY_PATH)"

# Run the application
run: build
	@echo "Starting SSH Portfolio server..."
	$(BINARY_PATH)

# Run in development mode with hot reload (requires air)
dev:
	@echo "Starting development server with hot reload..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not found. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "Falling back to regular run..."; \
		$(MAKE) run; \
	fi

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf bin/
	rm -f coverage.out coverage.html

# Format code
format:
	@echo "Formatting code..."
	$(GOFMT) -s -w .

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found. Install with:"; \
		echo "curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin v1.54.2"; \
	fi

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Generate SSH host key for development
generate-key:
	@echo "Generating SSH host key..."
	@mkdir -p keys
	ssh-keygen -t rsa -b 4096 -f ./keys/ssh_host_key -N "" -C "ssh-portfolio-dev"
	@echo "SSH host key generated: ./keys/ssh_host_key"

# Docker build
docker-build:
	@echo "Building Docker image..."
	docker build -t ssh-portfolio:latest .

# Docker run
docker-run: docker-build
	@echo "Starting Docker container..."
	docker run -p 2222:2222 --name ssh-portfolio ssh-portfolio:latest

# Docker stop and remove
docker-stop:
	@echo "Stopping Docker container..."
	docker stop ssh-portfolio || true
	docker rm ssh-portfolio || true

# Install development tools
install-tools:
	@echo "Installing development tools..."
	$(GOGET) github.com/cosmtrek/air@latest
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin v1.54.2

# Production build with optimizations
build-prod:
	@echo "Building production binary..."
	@mkdir -p bin
	CGO_ENABLED=0 GOOS=linux $(GOBUILD) -a -installsuffix cgo -ldflags '-extldflags "-static"' -o $(BINARY_PATH) $(MAIN_PATH)
	@echo "Production build complete: $(BINARY_PATH)"

# Help
help:
	@echo "Available commands:"
	@echo "  build         - Build the application"
	@echo "  run           - Build and run the application"
	@echo "  dev           - Run with hot reload (requires air)"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  clean         - Clean build artifacts"
	@echo "  format        - Format code with gofmt"
	@echo "  lint          - Lint code with golangci-lint"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  generate-key  - Generate SSH host key for development"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Build and run Docker container"
	@echo "  docker-stop   - Stop and remove Docker container"
	@echo "  install-tools - Install development tools"
	@echo "  build-prod    - Build optimized production binary"
	@echo "  help          - Show this help message"