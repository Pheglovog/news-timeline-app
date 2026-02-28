.PHONY: help run build test clean worker dev prod

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the API server
	@echo "Starting API server..."
	go run cmd/server/main.go

worker: ## Run the background worker
	@echo "Starting worker..."
	go run cmd/worker/main.go

build: ## Build binaries
	@echo "Building server..."
	go build -o bin/server cmd/server/main.go
	@echo "Building worker..."
	go build -o bin/worker cmd/worker/main.go
	@echo "Build complete!"

dev: ## Run in development mode (both server and worker)
	@echo "Starting development environment..."
	@make -j2 run worker

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

deps: ## Install dependencies
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...

lint: ## Run linter
	@echo "Running linter..."
	golangci-lint run

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t news-timeline-backend:latest .

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	docker run -p 8080:8080 news-timeline-backend:latest

migrate-up: ## Run database migrations
	@echo "Running migrations..."
	@migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/news_timeline?sslmode=disable" up

migrate-down: ## Rollback database migrations
	@echo "Rolling back migrations..."
	@migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/news_timeline?sslmode=disable" down

db-reset: ## Reset database
	@echo "Resetting database..."
	@make migrate-down
	@make migrate-up

install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/migrate/migrate/v4/cmd/migrate@latest

setup: install-tools deps ## Initial project setup
	@echo "Setup complete! Copy .env.example to .env and configure your environment variables."
	@echo "Then run 'make dev' to start the development environment."
