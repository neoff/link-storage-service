# Link Storage Service

URL shortener service with caching and visit statistics.

## Requirements

- Go 1.22+
- PostgreSQL

## Getting Started

### 1. Create the database

```sql
CREATE DATABASE lss;
```

### 2. Configure environment variables

Copy `env.example` to `.env` and edit if needed:

```
SERVER_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=lss
DB_SSLMODE=disable
CACHE_TTL=10m
LOG_LEVEL=DEBUG
```

Export from `.env`:

```bash
export $(cat .env | xargs)
```

### 3. Compile and run the service

```bash
go build -o app cmd/app
./app
```
or
```bash
go run cmd/app/main.go
```

Migrations run automatically on startup (GORM AutoMigrate).

### 4. Run tests

```bash
go test ./... -v
```

## API

### Create a short link

```
POST /links
Content-Type: application/json

{"url": "https://example.com/some/very/long/url"}
```

Response `201`:
```json
{"short_code": "abc123"}
```

### Get original link

```
GET /links/{short_code}
```

Response `200`:
```json
{"url": "https://example.com/some/very/long/url", "visits": 15}
```

Each request increments the `visits` counter.

### List links (with pagination)

```
GET /links?limit=20&offset=0
```

### Delete a link

```
DELETE /links/{short_code}
```

Response `204 No Content`.

### Statistics

```
GET /links/{short_code}/stats
```

Response `200`:
```json
{
  "short_code": "abc123",
  "url": "https://example.com",
  "visits": 15,
  "created_at": "2025-01-15T10:30:00Z"
}
```

## Stack

- **Go** — standard library (`net/http`, `encoding/json`, `crypto/rand`)
- **GORM** — ORM with auto migration
- **PostgreSQL** — data storage
- **BigCache** — in-memory cache (zero GC, sharding)
- **glogi** — structured logger
