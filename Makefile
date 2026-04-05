SHELL := /bin/sh

.PHONY: up down down-v logs run dev tidy test

up:
	docker compose up -d

down:
	docker compose down

down-v:
	docker compose down -v

logs:
	docker compose logs -f redis

run:
	go run .

dev: up run

tidy:
	go mod tidy

test:
	go test ./...
