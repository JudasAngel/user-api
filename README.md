# User API

A RESTful API written in Go that manages users (name, surname and email). Users are stored in PostgreSQL. The project runs with Docker Compose and includes per-IP rate limiting.

## Purpose

This project was built as a technical challenge. It covers:

- A CRUD API (GET, POST, PUT, DELETE) over a `User` resource.
- A layered MVC-style architecture with a repository interface.
- Persistence in PostgreSQL, started together with the API by Docker Compose.
- Basic protection against common risks: SQL injection, request flooding (DoS), information leakage and over-privileged containers.
- A security analysis with mitigations and open risks, in [docs/SECURITY.md](docs/SECURITY.md).

## Tech stack

| Component | Choice | Why |
|-----------|--------|-----|
| Language | Go | Compiled, fast, and well suited to network services |
| HTTP framework | Gin | Routing, JSON binding and validation with small, readable code |
| Database | PostgreSQL 16 | A real database server that runs as its own service in Docker Compose |
| DB driver | pgx v5 | Mature, fast PostgreSQL driver with a connection pool |
| Rate limiting | `golang.org/x/time/rate` | Token bucket algorithm from the Go team |
| Containers | Docker, Docker Compose | Starts the API and the database with one command |

SQLite was discarded because the database would live inside the API container, so the two services could not be separated. MySQL would have worked equally well.

## Architecture

```
HTTP request
    │
    ▼
routes         → maps URLs to controller methods, applies the rate limiter
    │
    ▼
controllers    → reads the request, validates it, calls the repository, builds the response
    │
    ▼
repository     → interface (UserRepository) with two implementations:
                 PostgresUserRepository (production) and MemoryUserRepository (tests)
    │
    ▼
models         → the User struct, shared by all layers
```

- The controllers never know which database is used. They depend only on the `UserRepository` interface.
- Changing the storage means writing a new implementation of that interface. The controllers do not change.
- Repository errors are translated into HTTP status codes in one place (`respondRepoError`). Unexpected errors are logged on the server and the client only gets a generic message.

## Project structure

```
user-api/
├── cmd/server/main.go                   # Entry point: config, DB pool, router
├── internal/
│   ├── config/config.go                 # Reads configuration from environment variables
│   ├── controllers/                     # HTTP handlers (+ tests)
│   ├── middleware/ratelimit.go          # Per-IP rate limiter (+ tests)
│   ├── models/user.go                   # User model and validation rules
│   ├── repository/                      # Interface, PostgreSQL and in-memory implementations
│   └── routes/routes.go                 # URL routes
├── db/init.sql                          # Table definition, run on first start
├── docs/SECURITY.md                     # Security analysis
├── Dockerfile                           # Two-stage build, non-root user
├── docker-compose.yml                   # API + PostgreSQL with healthcheck
└── .env.example                         # Template for environment variables
```

## Running the project

Requirements: Docker and Docker Compose. Go is only needed to run the tests locally.

```bash
# 1. Create your local environment file and set a password
cp .env.example .env

# 2. Build and start the API and the database
docker compose up -d --build

# 3. Check that the API is running
curl http://localhost:8080/health
```

To stop everything, run `docker compose down`. To also delete the stored data, run `docker compose down -v`.

The database port is not published to your machine. Only the API is reachable from outside Docker. This is intentional (see [docs/SECURITY.md](docs/SECURITY.md)).

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | `8080` | Port the API listens on |
| `DB_HOST` | `localhost` | Database host (Docker Compose sets it to `db`) |
| `DB_PORT` | `5432` | Database port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | empty | Database password. Set it in `.env`, never in the code |
| `DB_NAME` | `users` | Database name |

## Endpoints

| Method | Path | Description | Success | Errors |
|--------|------|-------------|---------|--------|
| GET | `/health` | Health check (not rate limited) | 200 | — |
| GET | `/users` | List all users | 200 | 429 |
| GET | `/users/:id` | Get one user | 200 | 400, 404, 429 |
| POST | `/users` | Create a user | 201 | 400, 409, 429 |
| PUT | `/users/:id` | Replace a user's data | 200 | 400, 404, 409, 429 |
| DELETE | `/users/:id` | Delete a user | 204 | 400, 404, 429 |

Validation rules: `name`, `surname` and `email` are required, and `email` must be a valid address. A `409` means the email is already registered.

### Examples

Create a user:

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ana","surname":"García","email":"ana@example.com"}'
```

```json
{"id":1,"name":"Ana","surname":"García","email":"ana@example.com"}
```

List users:

```bash
curl http://localhost:8080/users
```

Update a user:

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Ana","surname":"López","email":"ana@example.com"}'
```

Delete a user:

```bash
curl -X DELETE http://localhost:8080/users/1
```

Error response example:

```json
{"error":"user not found"}
```

## Rate limiting

Each client IP can make 10 requests per second, with bursts of up to 20. Requests above that limit get `429 Too Many Requests`. The limit applies to `/users`. `/health` is excluded so the Docker healthcheck never fails because of it.

The client IP comes from the TCP connection. Proxy headers such as `X-Forwarded-For` are ignored, so clients cannot bypass the limit by spoofing them.

Limits of this approach:

- Counters are stored in memory, so they are not shared between several API instances. A shared store such as Redis would solve this.
- Clients behind the same proxy or NAT share one limit.

## Tests

```bash
go vet ./...
go test ./... -v
```

- `internal/controllers`: tests every endpoint with `httptest`, checking status codes and the data returned. They use the in-memory repository, so no database is needed.
- `internal/middleware`: checks that requests above the burst are rejected.

Duplicate-email detection is not covered by these tests, because the in-memory repository does not enforce it. It is checked manually against PostgreSQL, where a `UNIQUE` constraint enforces it.

## Known limitations

- No authentication or authorization. Anyone who can reach the API can read, change or delete any user.
- `GET /users` has no pagination.
- The API serves plain HTTP. TLS would be added by a reverse proxy in production.
- Database queries do not yet use the request context, so they are not cancelled when a client disconnects.

Each limitation, with the planned solution, is described in [docs/SECURITY.md](docs/SECURITY.md).