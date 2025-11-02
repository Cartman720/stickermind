.PHONY: dev swag run dbup dbdown tidy

dev:
	air

swag:
	swag init -g cmd/api/main.go -o docs

run:
	go run ./cmd/api

dbup:
	docker compose up -d

dbdown:
	docker compose down -v

tidy:
	go mod tidy
