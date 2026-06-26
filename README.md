# Mockigo

**Mockigo** is a programmable HTTP mock server written in Go. It lets you define mock API endpoints — with path, method, header matching, and body matching — and serves configurable responses when matching requests arrive. Think of it as a lightweight, self-hosted alternative to WireMock or MockServer.

---

## Table of Contents

- [Features](#features)
- [Project Stack](#project-stack)
- [Project Structure](#project-structure)
- [Quick Start](#quick-start)
- [Make Commands](#make-commands)
- [Configuration](#configuration)
- [API](#api)
- [Request Matching Algorithm](#request-matching-algorithm)
- [Admin Web UI](#admin-web-ui)
- [Building from Source](#building-from-source)
- [License](#license)

---

## Features

- **Define mock endpoints** — path, HTTP method, response status/headers/body
- **Request matching with scoring** — matches by URL, headers, body subset, or body exact
- **Body format support** — JSON, XML, `application/x-www-form-urlencoded`, plain text
- **Admin REST API** — full CRUD for managing mock endpoints
- **Admin Web UI** — browser-based SPA for managing endpoints visually
- **Multiple storage backends** — in-memory, SQLite, MySQL, PostgreSQL, MongoDB
- **Pagination** — search/list endpoints with pagination support
- **Configurable** — via `.properties` files with sensible defaults

---

## Project Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.25.1 |
| HTTP Router | `net/http.ServeMux` (Go 1.22+ pattern matching) |
| Configuration | `magiconair/properties` (.properties files) |
| Logging | `log/slog` (structured logging) |
| Testing | `testify`, `go-sqlmock`, `mongo-test` (mtest) |
| Admin UI | Vanilla HTML/CSS/JS (embedded into binary) |

### Supported Databases

| Backend | Config Value | Driver |
|---------|-------------|--------|
| In-Memory | `inmemory` | `sync.Map` (no deps) |
| SQLite | `sqlite` | `mattn/go-sqlite3` |
| MySQL | `mysql` | `go-sql-driver/mysql` |
| PostgreSQL | `postgres` | `lib/pq` |
| MongoDB | `mongodb` | `mongo-driver` |

---

## Project Structure

```
mockigo/
├── Makefile                          # Build, test, lint targets
├── go.mod / go.sum                   # Go module dependencies
├── mockigo                           # Pre-compiled binary
├── cmd/mockigo/
│   ├── main.go                       # Entry point
│   └── app.go                        # App lifecycle & repo initialization
├── configs/
│   ├── configs.properties            # Default bundled configuration
│   ├── configManager.go              # Configuration loader (singleton)
│   └── constants.go                  # Config key constants
├── frontend/
│   ├── initiator.go                  # Embeds web/ and registers SPA routes
│   └── web/
│       ├── index.html                # Admin SPA dashboard
│       ├── 404.html                  # 404 error page
│       ├── app.js                    # Admin SPA logic
│       └── style.css                 # Admin SPA styling
└── internal/
    ├── api/
    │   ├── admin_handler.go          # Admin CRUD endpoints
    │   ├── mock_request_handler.go   # Mock response serving
    │   ├── error_handler.go          # Error-to-HTTP mapping
    │   ├── middleware.go             # Panic recovery middleware
    │   ├── validation.go             # Request validation
    │   ├── validation_test.go
    │   ├── mapper.go                 # DTO ↔ Service model mappers
    │   └── spec.go                   # Request/Response DTOs
    ├── entity/
    │   └── entities.go               # Domain entities
    ├── error/
    │   └── errors.go                 # Custom error types
    ├── repository/
    │   ├── repository.go             # Repository interface
    │   ├── inmemory_repository.go    # In-memory implementation
    │   ├── inmemory_repository_test.go
    │   ├── sql_repository.go         # SQL (SQLite/MySQL/PostgreSQL)
    │   ├── sql_repository_test.go
    │   ├── mongo_repository.go       # MongoDB implementation
    │   └── mongo_repository_test.go
    ├── service/
    │   ├── models.go                 # Service-layer models & matching levels
    │   ├── mock_service.go           # Core business logic & matching algorithm
    │   └── mapper.go                 # Entity ↔ Service model mappers
    └── util/
        ├── string.go                 # String utilities
        ├── slice.go                  # Generic slice utilities
        ├── uid.go                    # UID generation
        ├── json.go / json_test.go    # JSON matching
        ├── xml.go / xml_test.go      # XML matching
        └── url_encode.go / url_encode_test.go  # Form-urlencoded matching
```

---

## Quick Start

### Prerequisites

- Go 1.25+ (for building from source)
- No external database required (defaults to in-memory)

### Run

```bash
# Using the pre-compiled binary
./mockigo

# Or build & run from source
make run

# Or run directly with Go
go run ./cmd/mockigo/
```

The server starts on `http://localhost:8080` by default. Open the admin UI at `http://localhost:8080/`.

### Run with Custom Configuration

```bash
./mockigo /path/to/custom-config.properties
```

---

## Make Commands

| Target | Description |
|--------|-------------|
| `all` | Run `fmt` → `vet` → `test` → `build` |
| `build` | Build the binary (`go build -o mockigo ./cmd/mockigo/`) |
| `run` | Run directly (`go run ./cmd/mockigo/`) |
| `test` | Run all tests with verbose output |
| `test-cover` | Run tests with coverage and open HTML report |
| `vet` | Run `go vet` |
| `fmt` | Run `go fmt` |
| `lint` | Run `fmt` + `vet` |
| `tidy` | Run `go mod tidy` |
| `deps` | Download module dependencies |
| `clean` | Remove binary and coverage output |

---

## Configuration

Mockigo uses `.properties` files for configuration. The loading order is:

1. **CLI argument** — if provided, path to a `.properties` file
2. **Working directory** — `configs.properties` in the current directory
3. **Embedded defaults** — compiled into the binary

### All Configuration Keys

| Key | Default | Description |
|-----|---------|-------------|
| `database.type` | `inmemory` | Database backend: `inmemory`, `sqlite`, `mysql`, `postgres`, `mongodb` |
| `server.port` | `8080` | HTTP server listen port |
| `log.level` | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `sqlite.urlfile-path` | `mockigo.db` | SQLite database file path |
| `sqldb.host` | `localhost` | SQL database host (MySQL/PostgreSQL) |
| `sqldb.port` | `3306` | SQL database port (3306 MySQL / 5432 PostgreSQL) |
| `sqldb.name` | `mockigo` | SQL database name |
| `sqldb.username` | `root` | SQL database username |
| `sqldb.password` | *(empty)* | SQL database password |
| `sqldb.sslmode` | `disable` | PostgreSQL SSL mode |
| `sqldb.maxopenconns` | *(empty)* | Max open connections |
| `sqldb.maxidleconns` | *(empty)* | Max idle connections |
| `sqldb.connmaxlifetime` | *(empty)* | Connection max lifetime |
| `mongodb.host` | `localhost` | MongoDB host |
| `mongodb.port` | `27017` | MongoDB port |
| `mongodb.username` | *(empty)* | MongoDB username |
| `mongodb.password` | *(empty)* | MongoDB password |
| `mongodb.database` | `mockigo` | MongoDB database name |
| `mongodb.authsource` | *(empty)* | MongoDB auth source |
| `mongodb.replicaset` | *(empty)* | MongoDB replica set |
| `mongodb.tls.enabled` | *(empty)* | MongoDB TLS enabled |
| `mongodb.tls.insecure` | *(empty)* | MongoDB TLS insecure |
| `mongodb.connecttimeout` | *(empty)* | MongoDB connection timeout |

### Example Properties File

```properties
database.type=sqlite
sqlite.url=/data/mockigo.db
server.port=9090
log.level=debug
```

```properties
database.type=postgres
sqldb.host=localhost
sqldb.port=5432
sqldb.name=mockigo
sqldb.username=postgres
sqldb.password=secret
sqldb.sslmode=disable
```

```properties
database.type=mongodb
mongodb.host=localhost
mongodb.port=27017
mongodb.database=mockigo
```

---

## API

### Admin Endpoints

All admin endpoints accept and return `Content-Type: application/json`.

#### List / Search Mock Endpoints

```http
GET /admin/search?path=/api/users&method=GET&page=1&size=20
```

**Query Parameters:** (all optional)

| Parameter | Type | Description |
|-----------|------|-------------|
| `path` | string | Filter by path (LIKE match) |
| `method` | string | Filter by HTTP method |
| `page` | integer | Page number (default: 1) |
| `size` | integer | Page size (default: 20) |

**Response:**
```json
{
  "data": [
    {
      "id": "1719000000123456-a1b2c3d4e5f6a7b8c9d0e1f2",
      "path": "/api/users",
      "method": "GET",
      "request": {
        "headers": { "Content-Type": ["application/json"] },
        "body": {
          "type": "json",
          "content": "{\"name\": \"John\"}",
          "matchesExact": false
        }
      },
      "response": {
        "status": 200,
        "headers": { "Content-Type": ["application/json"] },
        "body": "{\"id\": 1, \"name\": \"John\"}"
      }
    }
  ],
  "page": 1,
  "size": 20,
  "total": 1
}
```

#### Create Mock Endpoint

```http
POST /admin/add
Content-Type: application/json

{
  "path": "/api/users",
  "method": "GET",
  "request": {
    "headers": { "Content-Type": ["application/json"] },
    "body": {
      "type": "json",
      "content": "{\"name\": \"John\"}",
      "matchesExact": false
    }
  },
  "response": {
    "status": 200,
    "headers": { "Content-Type": ["application/json"] },
    "body": "{\"id\": 1, \"name\": \"John\"}"
  }
}
```

**Response (201 Created):**
```json
{
  "id": "1719000000123456-a1b2c3d4e5f6a7b8c9d0e1f2",
  "path": "/api/users",
  "method": "GET",
  "request": { ... },
  "response": { ... }
}
```

#### Update Mock Endpoint

```http
PUT /admin/update/{id}
Content-Type: application/json

{
  "path": "/api/users",
  "method": "POST",
  "response": {
    "status": 201,
    "headers": { "Content-Type": ["application/json"] },
    "body": "{\"id\": 2}"
  }
}
```

**Response (200 OK):** Returns the updated endpoint.

#### Delete Mock Endpoint

```http
DELETE /admin/delete/{id}
```

**Response (204 No Content)**

### Mock Response Endpoint

Send any HTTP request to the mock endpoint:

```http
GET /mock/api/users?page=1
Content-Type: application/json

{"name": "John"}
```

The server matches the request against stored mock endpoints using a scoring algorithm and returns the best matching response.

### Error Response Format

```json
{
  "message": "Invalid Request Body",
  "errors": ["path: must be a valid URL path"]
}
```

### Validation Rules

| Field | Rule |
|-------|------|
| `path` | Must be a valid URL path (RFC 3986) |
| `method` | One of: GET, HEAD, POST, PUT, PATCH, DELETE, CONNECT, OPTIONS, TRACE |
| `response.status` | Must be between 100–599 |
| `request.body.type` | One of: `json`, `xml`, `form-urlencoded`, `text` |
| `request.body.content` | Must be valid for the specified type (JSON validated, XML validated) |

---

## Request Matching Algorithm

When a request hits `/mock/{path...}`, the server scores all matching endpoints:

| Level | Score | Criteria |
|-------|-------|----------|
| Not Matched | 0 | No match |
| URL | 1 | Path and method matched |
| Headers | 2 | URL + all mock headers present in request |
| Body Subset | 3 | URL + headers + request body contains all mock body keys |
| Body Exact | 4 | URL + headers + exact body match |

The response from the highest-scoring match is returned. This allows you to define fallback mocks (URL-only) and override them with more specific mocks (with headers and body matching).

---

## Admin Web UI

The admin UI is served at `http://localhost:8080/` and provides:

- Table view of all registered mock endpoints
- Search/filter by path and method
- Add new endpoints via a modal form
- Edit existing endpoints
- Delete endpoints
- Pagination for large datasets

All UI interactions call the admin REST API under the hood.

---

## Building from Source

```bash
# Clone and build
git clone <repo-url> && cd mockigo
make build

# Or build with options
go build -o mockigo ./cmd/mockigo/
```

---

## License

No license needed. This project is free to use, modify, and distribute.
