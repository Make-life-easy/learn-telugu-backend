.PHONY: run build test vet up down course-check course-load

# Load .env (if present) into the environment of the command that follows.
LOAD_ENV = set -a; if [ -f .env ]; then . ./.env; fi; set +a;

run:
	@$(LOAD_ENV) go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

vet:
	go vet ./...

up:
	docker compose up -d --build

down:
	docker compose down

course-check:
	go run ./cmd/loadcourse -check

course-load:
	@$(LOAD_ENV) go run ./cmd/loadcourse
