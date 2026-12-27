-include .env

.PHONY: migrate-up migrate-down seed curriculum-test

migrate-up:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set. Copy .env.example to .env and fill in your connection string." && exit 1)
	goose -dir sql/schema postgres "$(DATABASE_URL)" up

migrate-down:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set. Copy .env.example to .env and fill in your connection string." && exit 1)
	goose -dir sql/schema postgres "$(DATABASE_URL)" down

seed:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set. Copy .env.example to .env and fill in your connection string." && exit 1)
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/seed

curriculum-test:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set. Copy .env.example to .env and fill in your connection string." && exit 1)
	@mkdir -p bin
	go build -o bin/srl-server ./cmd/server
	go build -o bin/curriculum-test ./cmd/curriculumtest
	DATABASE_URL="$(DATABASE_URL)" bin/curriculum-test -server bin/srl-server
