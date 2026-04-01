# AWS FZF Tool - Makefile
# Go-based TUI wrapper around AWS CLI

.PHONY: help build run test clean lint format deps fake-aws install

# Default target
help:
	@echo "AWS FZF Tool - Available targets:"
	@echo "  build      - Build the main application"
	@echo "  run        - Run the main application"
	@echo "  test       - Run all tests with coverage"
	@echo "  test-race  - Run tests with race detection"
	@echo "  test-bench - Run benchmarks"
	@echo "  lint       - Run linting checks"
	@echo "  format     - Format code with gofmt"
	@echo "  deps       - Tidy dependencies"
	@echo "  fake-aws   - Build fake AWS CLI for testing"
	@echo "  clean      - Clean build artifacts"
	@echo "  install    - Install the application"

# Build the main application
build:
	@echo "Building awx..."
	@go build -o bin/awx ./cmd/awx
	@echo "Build complete: bin/awx"

# Run the main application
run: build
	@echo "Running awx..."
	@./bin/awx

# Run all tests with coverage
test:
	@echo "Running tests with coverage..."
	@go test -race -cover -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out
	@echo "Test coverage report generated: coverage.out"

# Run tests with race detection
test-race:
	@echo "Running tests with race detection..."
	@go test -race ./...

# Run benchmarks
test-bench:
	@echo "Running benchmarks..."
	@go test -bench=. ./...

# Run linting checks
lint:
	@echo "Running linting checks..."
	@go vet ./...
	@echo "Linting complete"

# Format code with gofmt
format:
	@echo "Formatting code..."
	@if [ $$(gofmt -l . | wc -l) -gt 0 ]; then \
		echo "The following files need formatting:"; \
		gofmt -l .; \
		echo "Run 'make format-fix' to fix formatting"; \
		exit 1; \
	else \
		echo "All files are properly formatted"; \
	fi

# Fix formatting issues
format-fix:
	@echo "Fixing formatting issues..."
	@gofmt -w .
	@echo "Formatting fixed"

# Tidy dependencies
deps:
	@echo "Tidying dependencies..."
	@go mod tidy
	@go mod verify
	@echo "Dependencies tidied"

# Build fake AWS CLI for testing
fake-aws:
	@echo "Building fake AWS CLI..."
	@go build -o bin/fake-aws ./cmd/fake-aws
	@echo "Fake AWS CLI built: bin/fake-aws"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out
	@go clean
	@echo "Clean complete"

# Install the application
install: build
	@echo "Installing awx..."
	@cp bin/awx /usr/local/bin/awx
	@echo "Installation complete"

# Development setup
dev-setup: deps
	@echo "Setting up development environment..."
	@mkdir -p bin
	@echo "Development setup complete"

# Quality gates (run all checks)
quality: format lint test
	@echo "All quality gates passed!"

# Pre-commit hook
pre-commit: format-fix lint test
	@echo "Pre-commit checks passed!"

# CI/CD pipeline
ci: deps format lint test
	@echo "CI pipeline passed!"

# Build for multiple platforms
build-all:
	@echo "Building for multiple platforms..."
	@mkdir -p bin
	@GOOS=linux GOARCH=amd64 go build -o bin/awx-linux-amd64 ./cmd/awx
	@GOOS=darwin GOARCH=amd64 go build -o bin/awx-darwin-amd64 ./cmd/awx
	@GOOS=darwin GOARCH=arm64 go build -o bin/awx-darwin-arm64 ./cmd/awx
	@GOOS=windows GOARCH=amd64 go build -o bin/awx-windows-amd64.exe ./cmd/awx
	@echo "Multi-platform build complete"

# Show project info
info:
	@echo "AWS FZF Tool - Project Information"
	@echo "=================================="
	@echo "Go version: $$(go version)"
	@echo "Module: $$(go list -m)"
	@echo "Dependencies:"
	@go list -m all | head -10
	@echo "..."
	@echo "Build targets:"
	@echo "  - awx (main application)"
	@echo "  - fake-aws (testing utility)"