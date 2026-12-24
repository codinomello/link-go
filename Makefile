.PHONY: dev up down logs test integration fmt run

dev: up
	docker compose logs -f api

up:
	docker compose up --build -d --wait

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

integration:
	go test -tags=integration -count=1 ./integration
