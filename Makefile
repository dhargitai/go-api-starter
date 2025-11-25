.PHONY: run build test test-coverage lint clean swagger swagger-fmt migrate-up migrate-down migrate-create docker-up docker-down docker-build dev tidy

# Load .env file if it exists
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Development
run:
	go run ./cmd/api

build:
	go build -o bin/server ./cmd/api

tidy:
	go mod tidy

# Testing
test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Linting
lint:
	go vet ./...
	gofmt -s -w .

clean:
	rm -rf bin/ coverage.out coverage.html

# Swagger/OpenAPI
swagger:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

swagger-fmt:
	swag fmt

# Database migrations (requires golang-migrate CLI)
# Install: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate-up:
	migrate -path migrations -database "$${DATABASE_URL}" up

migrate-down:
	migrate -path migrations -database "$${DATABASE_URL}" down 1

migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

# Docker
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker-compose build

docker-logs:
	docker-compose logs -f

docker-full:
	docker-compose --profile full up -d

# All-in-one development
dev: docker-up
	@echo "Waiting for database..."
	@sleep 3
	$(MAKE) run

# Install development tools
tools:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Help
help:
	@echo "Available targets:"
	@echo "  run            - Run the application locally"
	@echo "  build          - Build the application binary"
	@echo "  tidy           - Run go mod tidy"
	@echo "  test           - Run all tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  lint           - Run linters"
	@echo "  clean          - Remove build artifacts"
	@echo "  swagger        - Generate Swagger documentation"
	@echo "  swagger-fmt    - Format Swagger comments"
	@echo "  migrate-up     - Run database migrations"
	@echo "  migrate-down   - Rollback last migration"
	@echo "  migrate-create - Create new migration (use: make migrate-create name=migration_name)"
	@echo "  docker-up      - Start Docker containers"
	@echo "  docker-down    - Stop Docker containers"
	@echo "  docker-build   - Build Docker images"
	@echo "  docker-logs    - View Docker logs"
	@echo "  docker-full    - Start all Docker containers (db + app)"
	@echo "  dev            - Start database and run application locally"
	@echo "  tools          - Install development tools (swag, migrate)"
	@echo "  help           - Show this help message"
