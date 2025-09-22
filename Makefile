MIGRATION_DIR := migrations

.PHONY: migrate-generate
migrate-generate:
	goose -s -dir $(MIGRATION_DIR) create $(name) sql

migrate-up:
	goose -dir ./migrations sqlite3 ./data/data.db up

migrate-down:
	goose -dir ./migrations sqlite3 ./data/data.db down