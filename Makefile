# Common development commands.

.PHONY: run build test migrate docker-up docker-down tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -v

tidy:
	go mod tidy

docker-up:
	docker compose up --build

docker-down:
	docker compose down