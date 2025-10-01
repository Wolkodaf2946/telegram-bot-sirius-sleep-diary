MIGRATION_DIR := migrations

.PHONY: migrate-generate
migrate-generate:
	goose -s -dir $(MIGRATION_DIR) create $(name) sql

build:
	docker build -t telegram-bot-sleep .

run: build
	docker run -d --name telegram-bot-sleep-runner -p 8086:8086 telegram-bot-sleep:latest