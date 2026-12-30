.PHONY: up down sqlc-gen dev-api dev-worker dev-web build-api build-web test-api

up:
	docker compose -f deploy/docker-compose.yml up -d

down:
	docker compose -f deploy/docker-compose.yml down

sqlc-gen:
	cd apps/api && sqlc generate

dev-api:
	cd apps/api && go run ./cmd/server

dev-worker:
	cd apps/api && go run ./cmd/worker

dev-web:
	pnpm --filter @nomad-port/web dev

build-api:
	cd apps/api && go build -o bin/server ./cmd/server && go build -o bin/worker ./cmd/worker

build-web:
	pnpm --filter @nomad-port/web build

test-api:
	cd apps/api && go test -v ./...
