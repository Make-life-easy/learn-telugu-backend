.PHONY: run build test vet up down

run:
	go run ./cmd/api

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
