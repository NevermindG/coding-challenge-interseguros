.PHONY: up down test fmt
up:
	docker compose up --build
down:
	docker compose down -v
test:
	cd go-api && go test ./...
	cd node-api && npm test --silent
