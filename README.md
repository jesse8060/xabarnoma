# pingo

WebSocket-based messaging server written in Go, backed by PostgreSQL and Redis.

## Stack

- Go 1.26
- [Fiber](https://github.com/gofiber/fiber) — HTTP web framework
- [gofiber/contrib/websocket](https://github.com/gofiber/contrib/tree/main/websocket) — WebSocket hub/client handling
- PostgreSQL (via [pgx](https://github.com/jackc/pgx))
- Redis (via [go-redis](https://github.com/redis/go-redis))
- [zerolog](https://github.com/rs/zerolog) — human-readable console logging (including per-request HTTP logs)
- [swaggo/swag](https://github.com/swaggo/swag) + [gofiber/swagger](https://github.com/gofiber/swagger) — OpenAPI docs generated from code comments, served via Swagger UI

## Configuration

Config is read from environment variables (a `.env` file in the project root is loaded automatically if present). Create a `.env` file with:

```
PORT=8080
DATABASE_URL=postgres://user:password@localhost:5432/pingo
REDIS_URL=redis://localhost:6379
JWT_SECRET=change-me
WS_READ_BUFFER_SIZE=1024
WS_WRITE_BUFFER_SIZE=1024
SERVER_READ_TIMEOUT=15s
SERVER_WRITE_TIMEOUT=15s
SERVER_IDLE_TIMEOUT=60s
```

`.env` is git-ignored — never commit real credentials.

## Running locally (without Docker)

Requires a running PostgreSQL and Redis instance reachable at the URLs configured above.

```bash
make run        # go run ./cmd/server
```

Or build and run a binary:

```bash
make build
./bin/pingo
```

## Running with Docker

The `docker-compose.yml` runs only the app container, using `network_mode: host` so it can reach PostgreSQL/Redis running on `localhost` on the host machine — start those separately first.

```bash
make docker-up          # docker compose up -d
make docker-up-build    # rebuild image and start
make docker-logs        # follow logs
make docker-down        # stop and remove the container
```

## Other Makefile targets

```bash
make test        # go test ./...
make test-race    # go test -race ./...
make fmt          # go fmt ./...
make check        # fmt + go vet + test
make tidy         # go mod tidy
make clean        # remove ./bin
```

## Endpoints

- `GET /ws` — upgrades to a WebSocket connection and registers the client with the hub.
- `POST /api/register` — registers a new user (`email`, `password`, `firstname`, `lastname`). Returns `201` with the created user (password never included), `400` on validation errors, `409` if the email is already registered.
- `GET /swagger/*` — Swagger UI (`/swagger/index.html`) and raw OpenAPI spec (`/swagger/doc.json`). `/ws` can't be exercised from the UI since it's a WebSocket upgrade, not a plain REST call, but `/api/register` can.

## Database migrations

Schema migrations live in `migrations/` and are run with the [golang-migrate](https://github.com/golang-migrate/migrate) CLI (not a Go module dependency — install it separately, built with the `postgres` tag):

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest   # one-time
make migrate-up                                                                        # apply all pending migrations
make migrate-down                                                                      # roll back the last migration
make migrate-new name=add_something                                                    # scaffold a new migration pair
```

`make migrate-*` reads `DATABASE_URL` from `.env` automatically.

## API documentation

Docs are generated from `@...` comments in the code (see `cmd/server/main.go` for general API info, and handler functions for per-route annotations) using [swaggo/swag](https://github.com/swaggo/swag). The generated `docs/` package is committed (it's imported by `main.go` to register the spec), so regenerate and commit it whenever routes or annotations change:

```bash
go install github.com/swaggo/swag/cmd/swag@latest   # one-time
make swagger                                         # regenerates docs/
```

## Logging

Logs are written in a human-readable, colored console format (via zerolog's `ConsoleWriter`), similar to what frameworks like FastAPI/uvicorn print — not JSON. Every HTTP request is logged as one line with method, path, remote address, status, and duration:

```
2026-07-24T18:03:49+05:00 INF http request duration_ms=1.72 method=GET path=/ws remote_addr=127.0.0.1:47506 status=101
```

WebSocket upgrade requests are logged with `status` `101` (Switching Protocols), since Fiber/fasthttp sets the response status before handing the connection off to the WebSocket handler.
