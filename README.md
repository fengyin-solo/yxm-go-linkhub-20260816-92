# linkhub — URL Shortener

A self-contained URL shortener service written in pure Go (standard library only).

## Features

- Shorten URLs with auto-generated Base62 codes (e.g., `Ab3x9z`)
- Custom short codes (3–16 alphanumeric characters)
- Click tracking and aggregate statistics
- Link expiration (`expires_at` field)
- Soft deactivation (links disappear from the public API)
- Bearer token authentication
- Sliding-window rate limiting per client IP
- Atomic JSON file persistence with background flush
- Full test suite with race detector

## Architecture

```
cmd/linkhub/main.go          — entry point, signal handling, graceful shutdown
internal/httpapi/            — HTTP handlers, routing, JSON responses
internal/service/            — business logic, code generation
internal/store/              — in-memory store with atomic JSON persistence
internal/model/              — domain entities
internal/config/             — environment-based configuration
internal/auth/               — Bearer token authentication
internal/middleware/         — request ID, logging, recovery, rate limiting, timeout
internal/logger/             — leveled structured logger
internal/validator/          — request validation
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/healthz` | Health check |
| POST | `/api/v1/links` | Create a short link |
| GET | `/api/v1/links` | List links (supports `?active=true`, `?q=`, `?code=`) |
| GET | `/api/v1/links/{code}` | Get link details |
| PUT | `/api/v1/links/{code}` | Update a link |
| DELETE | `/api/v1/links/{code}` | Delete a link |
| POST | `/api/v1/links/{id}/deactivate` | Deactivate a link |
| GET | `/api/v1/links/stats` | Aggregate statistics |
| GET | `/r/{code}` | Redirect to target URL |

## Configuration

All settings are read from environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `LINKHUB_ADDR` | `:8080` | Listen address |
| `LINKHUB_AUTH_TOKEN` | _(empty)_ | Bearer token for API auth (empty = disabled) |
| `LINKHUB_DATA_FILE` | _(empty)_ | Path for JSON persistence (empty = in-memory only) |
| `LINKHUB_SAVE_INTERVAL` | `30s` | Background flush interval |
| `LINKHUB_RATE_LIMIT` | `100` | Max requests per minute per IP (0 = disabled) |
| `LINKHUB_MAX_BODY` | `65536` | Max request body size in bytes |
| `LINKHUB_BASE62_LENGTH` | `6` | Length of auto-generated short codes |

## Build & Run

```bash
# Build
go build ./cmd/linkhub

# Run (in-memory, no auth)
./linkhub

# Run with persistence and auth
LINKHUB_DATA_FILE=/var/lib/linkhub/links.json \
LINKHUB_AUTH_TOKEN=my-secret-token \
LINKHUB_RATE_LIMIT=60 \
./linkhub
```

## Testing

```bash
go test -race ./...
go vet ./...
```
