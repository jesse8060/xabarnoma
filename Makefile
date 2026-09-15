-include .env
export

APP_NAME=pingo
MAIN_PATH=./cmd/server
BINARY=./bin/$(APP_NAME)
MIGRATIONS_PATH=./migrations

.PHONY: run build start test tidy clean docker-up docker-down logs swagger migrate-up migrate-down migrate-new

# Development
run:
	go run $(MAIN_PATH)

# Regenerate Swagger docs (requires: go install github.com/swaggo/swag/cmd/swag@latest)
swagger:
	swag init -g $(MAIN_PATH)/main.go -o docs

# Database migrations (requires: go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest, built with -tags postgres)
migrate-up:
	migrate -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" down 1

migrate-new:
	migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)

# Build
build:
	mkdir -p bin
	go build -o $(BINARY) $(MAIN_PATH)

# Start compiled binary
start:
	$(BINARY)

# Run tests
test:
	go test ./...

# Test with race detector
test-race:
	go test -race ./...

# Format code
fmt:
	go fmt ./...

# Clean dependencies
tidy:
	go mod tidy

# Clean build files
clean:
	rm -rf bin

# Docker
docker-up:
	docker compose up -d

docker-up-build:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

# All checks
check:
	go fmt ./...
	go vet ./...
	go test ./...

# docs
swag:
	swag init -g cmd/server/main.go --output docs

# Build production binary
build-prod:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
	go build -ldflags="-s -w" -o $(BINARY) $(MAIN_PATH)