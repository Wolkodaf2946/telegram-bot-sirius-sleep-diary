MIGRATION_DIR := migrations

.PHONY: migrate-generate
migrate-generate:
	goose -s -dir $(MIGRATION_DIR) create $(name) sql

migrate-up:
	goose -dir ./migrations sqlite3 ./data/data.db up

migrate-down:
	goose -dir ./migrations sqlite3 ./data/data.db down

build:
	docker build -t telegram-bot-sleep .

run: build
	docker run -d --name telegram-bot-sleep-runner -p 8086:8086 telegram-bot-sleep:latest