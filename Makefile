.PHONY: up down logs test fmt run

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

test:
	go test ./...

fmt:
	gofmt -w cmd internal

run:
	go run ./cmd/api