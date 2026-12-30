include .env
export

DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

up:
	docker compose up -d

down:
	docker compose down

ps:
	docker compose ps

reset:
	docker compose down -v
	docker compose up -d --build

postgres-up:
	docker compose up -d salary-postgres

postgres-stop:
	docker compose stop salary-postgres

redis-up:
	docker compose up -d salary-redis

redis-stop:
	docker compose stop salary-redis

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Missing migration name. Example: make migrate-create seq=employees"; \
		exit 1; \
	fi;
	migrate create -ext sql -dir migrations -seq "$(seq)"

migrate-up:
	migrate -path ./migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path ./migrations -database "$(DB_URL)" down

run:
	go run ./cmd/server/main.go

test:
	go test ./...
