# Link Go

[![CI](https://github.com/codinomello/link-go/actions/workflows/ci.yml/badge.svg)](https://github.com/codinomello/link-go/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/codinomello/link-go)](https://go.dev/dl/)
[![License](https://img.shields.io/github/license/codinomello/link-go)](LICENSE)

A URL shortener built with Go, PostgreSQL, and Redis. Link Go creates short links, retrieves their metadata, and redirects visitors to the original URL.

The HTTP API uses the Go standard library. PostgreSQL stores links and Redis caches recently resolved URLs.

## Requirements

- Docker with Docker Compose
- Go 1.27.5 or later for local development and tests
- Make (optional)

## Quick start

Clone the repository and start the services:

```sh
git clone https://github.com/codinomello/link-go.git
cd link-go
cp .env.example .env  # optional
make dev
```

The API is available at http://localhost:8080. The application applies pending SQL migrations on startup.

Without Make, run:

```sh
docker compose up --build -d --wait
docker compose logs -f api
```

## API

### Create a link

```sh
curl -X POST http://localhost:8080/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com"}'
```

Example response:

```json
{
  "code": "aZ8mP2kL",
  "original_url": "https://example.com"
}
```

The response status is 201 Created. The code is generated randomly.

### Retrieve link metadata

```sh
curl http://localhost:8080/links/aZ8mP2kL
```

Example response:

```json
{
  "id": 1,
  "code": "aZ8mP2kL",
  "original_url": "https://example.com",
  "created_at": "2026-12-24T21:00:00Z"
}
```

### Redirect

```sh
curl -i http://localhost:8080/aZ8mP2kL
```

The API returns 302 Found with the original URL in the Location header. Use `curl -L` to follow the redirect.

### Endpoints

| Method | Path | Description |
| --- | --- | --- |
| POST | /links | Create a short link |
| GET | /links/{code} | Retrieve link metadata |
| GET | /{code} | Redirect to the original URL |
| GET | /health | Check that the HTTP process is running |
| GET | /ready | Check PostgreSQL availability |
| GET | /metrics | Read aggregate HTTP request metrics |

## Configuration

Copy `.env.example` to `.env` to customize local settings. The defaults work with Docker Compose.

| Variable | Default |
| --- | --- |
| PORT | 8080 |
| DB_HOST | localhost |
| DB_PORT | 5432 |
| DB_USER | linkgo |
| DB_PASSWORD | linkgo |
| DB_NAME | linkgo |
| REDIS_ADDR | localhost:6379 |

Compose sets the API container's database host to `db` and Redis address to `redis:6379`. When running Go directly, export the variables in your shell. Go does not load `.env` automatically.

## Development

```sh
make up           # Build and start all services
make dev          # Start services and follow API logs
make logs         # Follow all service logs
make down         # Stop services
make fmt          # Format Go code
make test         # Run unit tests
make integration  # Run integration tests against running services
```

Run additional checks:

```sh
go test -race ./...
go vet ./...
```

Integration tests use PostgreSQL and Redis. Start the services with `make up` first.

## Migrations

SQL migrations live in `migrations/` and are embedded in the binary. On startup, the API applies pending files in filename order and records them in `schema_migrations`.

Add a new numbered SQL file for each schema change. Existing installations with a manually created `links` table should verify that it matches the initial migration.

## Project structure

```text
cmd/api/             HTTP server entry point
internal/cache/      Redis cache
internal/config/     Environment configuration
internal/database/   PostgreSQL connection
internal/domain/     Link entity
internal/handler/    HTTP handlers and metrics
internal/repository/ SQL queries
internal/service/   Business logic
integration/        Integration tests
migrations/         SQL migrations
```

## Caching

The redirect endpoint checks Redis first. On a cache miss, it reads the link from PostgreSQL and caches its URL for one hour. If Redis is unavailable, the API falls back to PostgreSQL.

## License

MIT. See [LICENSE](LICENSE).
