.PHONY: dev up down test vet build seed logs

dev: up

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

test:
	cd backend && go test ./...
	cd frontend && npm run build

vet:
	cd backend && go vet ./...

build:
	cd backend && go build ./...
	cd frontend && npm run build

seed:
	cd backend && go run ./cmd/seed
