.PHONY: help build run test test-race test-coverage clean docker-up docker-down gen-sql

help:
	@echo "Available commands:"
	@echo "  make build          - Build the ledgerflow binary"
	@echo "  make run            - Build and run the application"
	@echo "  make test           - Run all tests"
	@echo "  make test-race      - Run tests with race detector"
	@echo "  make test-coverage  - Run tests with coverage report"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make docker-up      - Start Docker containers"
	@echo "  make docker-down    - Stop Docker containers"
	@echo "  make gen-sql        - Generate SQL Go files from queries"

build:
	@echo "Building ledgerflow..."
	go build -o bin/ledgerflow ./cmd/ledgerflow

run: build
	@echo "Running ledgerflow..."
	./bin/ledgerflow

test:
	@echo "Running tests..."
	go test -v ./...

test-race:
	@echo "Running tests with race detector..."
	go test -race -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean:
	@echo "Cleaning up..."
	rm -f bin/ledgerflow coverage.out coverage.html

docker-up:
	@echo "Starting Docker containers..."
	docker-compose -f configs/docker-compose.yml up -d

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose -f configs/docker-compose.yml down

gen-sql:
	@echo "Generating SQL Go files..."
	sqlc -f configs/sqlc.yaml generate
