-include .env

# .env values are exported to the server's environment by make serve,
# so the server never depends on the launching shell having sourced it.
export DATABASE_URL
export OPENROUTER_API_KEY
export OPENCODE_API_KEY
export TEST_USERS

.PHONY: setup serve migrate-up migrate-down seed curriculum-test

setup:
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "created .env from .env.example — fill in DATABASE_URL, then re-run: make setup"; \
		exit 0; \
	fi; \
	test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set in .env." && exit 1); \
	command -v goose >/dev/null || go install github.com/pressly/goose/v3/cmd/goose@latest; \
	mkdir -p bin; \
	go build -o bin/srl-server ./cmd/server; \
	go build -o bin/srl-cli ./cmd/cli; \
	go build -o bin/srl-tui ./cmd/tui; \
	goose -dir sql/schema postgres "$(DATABASE_URL)" up; \
	echo ""; \
	echo "setup complete."; \
	echo "  run the server:  make serve"; \
	echo "  clients:         ./bin/srl-cli, ./bin/srl-tui"; \
	echo "  optional:        make seed (resets content and users)"; \
	echo "                   OPENCODE_API_KEY or OPENROUTER_API_KEY in .env enables generation"
serve:
	@test -x bin/srl-server || (echo "bin/srl-server is missing; run: make setup" && exit 1)
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set. Copy .env.example to .env and fill in your connection string." && exit 1)
	./bin/srl-server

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
