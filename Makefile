.PHONY: build build-api build-worker migrate-up migrate-down \
        test-unit test-integration lint tidy docker-up docker-down

# ── Build ──────────────────────────────────────────────────────────────────────
build: build-api build-worker

build-api:
	go build -o bin/api ./cmd/api

build-worker:
	go build -o bin/worker ./cmd/worker

build-migrate:
	go build -o bin/migrate ./cmd/migrate

# ── Database ───────────────────────────────────────────────────────────────────
migrate-up: build-migrate
	./bin/migrate up

migrate-down: build-migrate
	./bin/migrate down

migrate-version: build-migrate
	./bin/migrate version

# ── Testing ────────────────────────────────────────────────────────────────────
test-unit:
	go test ./internal/... -short -race -count=1 -timeout 60s

test-integration:
	go test ./internal/... -tags integration -race -count=1 -timeout 120s

test-e2e:
	go test ./test/e2e/... -tags e2e -timeout 300s

# ── Code quality ───────────────────────────────────────────────────────────────
lint:
	golangci-lint run ./...

tidy:
	go mod tidy

vet:
	go vet ./...

# ── Docker ─────────────────────────────────────────────────────────────────────
docker-up:
	docker compose -f docker/docker-compose.yml up -d

docker-down:
	docker compose -f docker/docker-compose.yml down

# ── Dev helpers ────────────────────────────────────────────────────────────────
gen-key:
	@openssl rand -base64 32

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker
