.PHONY: help build test clean install lint fmt run dev

# Default target
help:
	@echo "YAMLANG - Yago's Auxiliary Money Language"
	@echo ""
	@echo "Available targets:"
	@echo "  build      - Build all binaries"
	@echo "  test       - Run all tests"
	@echo "  test-v     - Run tests with verbose output"
	@echo "  coverage   - Run tests with coverage report"
	@echo "  clean      - Remove build artifacts"
	@echo "  install    - Install binaries to GOPATH/bin"
	@echo "  lint       - Run linters (requires golangci-lint)"
	@echo "  fmt        - Format code"
	@echo "  run        - Run CLI with example config"
	@echo "  dev        - Run in development mode with hot reload"

# Build binaries
build:
	@echo "Building yamlang-cli..."
	@go build -o bin/yamlang-cli ./cmd/yamlang-cli
	@echo "Building yamlang-tui..."
	@go build -o bin/yamlang-tui ./cmd/yamlang-tui
	@echo "Done!"

# Run tests
test:
	@go test ./...

test-v:
	@go test -v ./...

# Test coverage
coverage:
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Cleaned build artifacts"

# Install to GOPATH/bin
install:
	@go install ./cmd/yamlang-cli
	@go install ./cmd/yamlang-tui
	@echo "Installed to $(shell go env GOPATH)/bin"

# Run linters
lint:
	@golangci-lint run ./...

# Format code
fmt:
	@go fmt ./...
	@gofmt -s -w .

# Run CLI with example config
run:
	@go run ./cmd/yamlang-cli run examples/configs/minimal.yaml

# Development mode (placeholder for future hot reload)
dev:
	@echo "Development mode not yet implemented"
	@echo "For now, use: make build && ./bin/yamlang-cli"
