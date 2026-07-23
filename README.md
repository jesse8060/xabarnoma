# xabarnoma

WebSocket-based messaging server written in Go, backed by PostgreSQL and Redis.

## Stack

- Go 1.26
- [gorilla/websocket](https://github.com/gorilla/websocket) — WebSocket hub/client handling
- PostgreSQL (via [pgx](https://github.com/jackc/pgx))
- Redis (via [go-redis](https://github.com/redis/go-redis))
- [zerolog](https://github.com/rs/zerolog) — structured JSON logging (including per-request HTTP logs)

## Configuration

Config is read from environment variables (a `.env` file in the project root is loaded automatically if present). Create a `.env` file with:

```
PORT=8080
DATABASE_URL=postgres://user:password@localhost:5432/xabarnoma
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
./bin/xabarnoma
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

## Logging

Every HTTP request is logged as a single JSON line (method, path, remote address, status, duration):

```json
{"level":"info","method":"GET","path":"/ws","remote_addr":"[::1]:48338","status":101,"duration_ms":0.15,"time":"2026-07-23T04:47:26Z","message":"http request"}
```

WebSocket upgrade requests hijack the connection, so their logged `status` is `0` — this is expected, not an error.
