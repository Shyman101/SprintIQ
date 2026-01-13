.PHONY: build run test clean deps migrate

# Build the application
build:
	go build -o bin/sprintiq main.go

# Run the application
run:
	go run main.go

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run database migrations (auto-migrate on startup in dev mode)
migrate:
	@echo "Migrations run automatically on application startup"

# Install development tools
install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Lint code
lint:
	golangci-lint run

