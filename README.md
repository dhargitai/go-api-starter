# Go Starter

A production-ready Go API starter template with best practices, structured logging, Swagger documentation, and Docker support.

## Features

- **HTTP Router**: High-performance routing with [httprouter](https://github.com/julienschmidt/httprouter)
- **Structured Logging**: JSON logging with `log/slog` (Go 1.21+)
- **Database**: PostgreSQL with connection pooling via `database/sql`
- **Migrations**: Database migrations with [golang-migrate](https://github.com/golang-migrate/migrate)
- **Swagger UI**: Auto-generated API documentation with [swaggo/swag](https://github.com/swaggo/swag)
- **Docker**: Multi-stage Dockerfile and docker-compose for local development
- **Graceful Shutdown**: Clean shutdown handling for production deployments
- **Middleware**: Request logging, CORS, and request ID tracking
- **Health Checks**: Liveness, readiness, and database health endpoints

## Project Structure

```
go-starter/
├── cmd/
│   └── api/
│       └── main.go           # Application entry point
├── internal/
│   ├── config/               # Configuration loading
│   ├── database/             # Database connection
│   ├── server/               # HTTP server, routes, middleware
│   └── shared/               # Shared utilities (pagination, errors, etc.)
├── migrations/               # Database migrations
├── docs/                     # Generated Swagger documentation
├── docker-compose.yml        # Local development services
├── Dockerfile                # Multi-stage Docker build
└── Makefile                  # Development commands
```

## Quick Start

### Prerequisites

- Go 1.23+
- Docker and Docker Compose
- (Optional) [swag](https://github.com/swaggo/swag) CLI for regenerating docs
- (Optional) [migrate](https://github.com/golang-migrate/migrate) CLI for migrations

### Setup

1. **Clone and enter the directory**
   ```bash
   cd go-starter
   ```

2. **Copy environment file**
   ```bash
   cp .env.example .env
   ```

3. **Install development tools** (optional)
   ```bash
   make tools
   ```

4. **Start the database and run the app**
   ```bash
   make dev
   ```

5. **Open in browser**
   - API: http://localhost:8080/health
   - Swagger UI: http://localhost:8080/swagger/index.html

## Available Commands

```bash
make help          # Show all available commands

# Development
make run           # Run the application locally
make build         # Build the application binary
make tidy          # Run go mod tidy
make dev           # Start database and run application

# Testing
make test          # Run all tests
make test-coverage # Run tests with coverage report

# Code Quality
make lint          # Run linters (go vet, gofmt)

# Swagger
make swagger       # Generate Swagger documentation
make swagger-fmt   # Format Swagger comments

# Database
make migrate-up    # Run database migrations
make migrate-down  # Rollback last migration
make migrate-create name=migration_name  # Create new migration

# Docker
make docker-up     # Start Docker containers
make docker-down   # Stop Docker containers
make docker-build  # Build Docker images
make docker-logs   # View Docker logs
```

## Configuration

Configuration is loaded from environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_NAME` | `go-starter` | Application name |
| `VERSION` | `0.1.0` | Application version |
| `ENVIRONMENT` | `development` | Environment (development/production) |
| `PORT` | `8080` | HTTP server port |
| `DATABASE_URL` | (required) | PostgreSQL connection string |
| `LOG_LEVEL` | `INFO` | Log level (DEBUG/INFO/WARN/ERROR) |
| `ALLOWED_ORIGINS` | `*` | CORS allowed origins (comma-separated) |

## API Endpoints

### Health Checks

| Endpoint | Description |
|----------|-------------|
| `GET /health` | Basic health check |
| `GET /health/db` | Database connectivity check |
| `GET /health/ready` | Readiness check (all dependencies) |

### Documentation

| Endpoint | Description |
|----------|-------------|
| `GET /swagger/*` | Swagger UI |

## Adding New Features

### Adding a New Handler

1. Add the handler function in `internal/server/handlers.go`:
   ```go
   // handleGetItem godoc
   // @Summary      Get item by ID
   // @Description  Retrieves a single item by its ID
   // @Tags         items
   // @Produce      json
   // @Param        id   path      string  true  "Item ID"
   // @Success      200  {object}  Item
   // @Failure      404  {object}  shared.ErrorResponse
   // @Router       /api/v1/items/{id} [get]
   func (s *Server) handleGetItem(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
       id := ps.ByName("id")
       // ... implementation
   }
   ```

2. Register the route in `internal/server/routes.go`:
   ```go
   s.router.GET("/api/v1/items/:id", s.handleGetItem)
   ```

3. Regenerate Swagger docs:
   ```bash
   make swagger
   ```

### Adding a New Migration

```bash
make migrate-create name=add_users_table
```

This creates two files in `migrations/`:
- `XXXXXX_add_users_table.up.sql`
- `XXXXXX_add_users_table.down.sql`

## Deployment

### Docker

Build and run with Docker:

```bash
docker build -t go-starter .
docker run -p 8080:8080 -e DATABASE_URL="postgres://..." go-starter
```

### Docker Compose

For production-like setup:

```bash
docker-compose up -d
```

## Testing

Run all tests:
```bash
make test
```

Run tests with coverage:
```bash
make test-coverage
# Open coverage.html in browser
```

## Project Principles

- **Standard Library First**: Uses stdlib where possible, minimal external dependencies
- **Idiomatic Go**: Follows [Effective Go](https://go.dev/doc/effective_go) guidelines
- **Explicit Over Magic**: Clear, readable code without hidden behavior
- **Production Ready**: Graceful shutdown, health checks, structured logging
- **AI-Friendly**: Consistent patterns for easy code generation and maintenance

## Dependencies

### Runtime
- `github.com/julienschmidt/httprouter` - HTTP router
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/google/uuid` - UUID generation
- `github.com/swaggo/swag` - Swagger generation
- `github.com/swaggo/http-swagger` - Swagger UI

### Development
- `github.com/golang-migrate/migrate/v4` - Database migrations

## License

MIT
