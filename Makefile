.PHONY: build run clean deps fmt vet docker-up docker-down docker-logs docker-build docker-restart install help

# Build the application
build:
	@mkdir -p bin
	go build -o bin/salestracker cmd/server/main.go

# Run the application
run:
	go run cmd/server/main.go

# Format code
fmt:
	go fmt ./...

# Run go vet
vet:
	go vet ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Download dependencies
deps:
	go mod download
	go mod tidy

# Docker commands
docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-down-volumes:
	docker compose down -v

docker-logs:
	docker compose logs -f

docker-logs-app:
	docker compose logs -f app

docker-logs-db:
	docker compose logs -f postgres

docker-build:
	docker compose up -d --build

docker-restart:
	docker compose restart

docker-ps:
	docker compose ps

# Install dependencies and setup
install: deps
	@echo "Dependencies installed. Choose one:"
	@echo "1. Docker: make docker-up"
	@echo "2. Local: createdb salestracker && cp .env.example .env && make run"

# Show help
help:
	@echo "Available commands:"
	@echo "  make build              - Build the application"
	@echo "  make run                - Run the application locally"
	@echo "  make fmt                - Format code"
	@echo "  make vet                - Run go vet"
	@echo "  make clean              - Clean build artifacts"
	@echo "  make deps               - Download and tidy dependencies"
	@echo "  make docker-up          - Start Docker services"
	@echo "  make docker-down        - Stop Docker services"
	@echo "  make docker-down-volumes - Stop and remove volumes"
	@echo "  make docker-logs        - View all logs"
	@echo "  make docker-logs-app    - View app logs"
	@echo "  make docker-logs-db     - View database logs"
	@echo "  make docker-build      - Build and start Docker services"
	@echo "  make docker-restart     - Restart Docker services"
	@echo "  make docker-ps          - Show Docker services status"
	@echo "  make install            - Install dependencies"
	@echo "  make help               - Show this help message"

