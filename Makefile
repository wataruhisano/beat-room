-include .env
export

MIGRATE := go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
SQLC := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

.PHONY: help setup db-up db-down migrate test-db sqlc api web check check-api check-web

help: ## Show available commands
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "} {printf "  %-12s %s\n", $$1, $$2}'

setup: ## Create env files and install web dependencies
	test -f .env || cp .env.example .env
	test -f apps/web/.env.local || cp apps/web/.env.example apps/web/.env.local
	cd apps/web && pnpm install

db-up: ## Start PostgreSQL, the Firebase Auth Emulator, and SeaweedFS
	docker compose up -d --wait

db-down: ## Stop local services (data is kept)
	docker compose down

migrate: ## Apply database migrations
	$(MIGRATE) -path apps/api/migrations -database "$(DATABASE_URL)" up

test-db: ## Create the test database and apply migrations
	docker compose exec -T postgres sh -c 'psql -U "$$POSTGRES_USER" -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname = '"'"'beatroom_test'"'"'" | grep -q 1 || createdb -U "$$POSTGRES_USER" beatroom_test'
	$(MIGRATE) -path apps/api/migrations -database "$(TEST_DATABASE_URL)" up

sqlc: ## Generate Go code from SQL queries
	cd apps/api && $(SQLC) generate

api: ## Run the API on :8080
	cd apps/api && go run .

web: ## Run the web app on :3000
	cd apps/web && pnpm dev

check: check-api check-web  ## Run all checks

check-api: test-db ## Format, vet, lint, and test the API (needs make db-up)
	cd apps/api && test -z "$$(gofmt -l .)"
	cd apps/api && $(SQLC) diff
	cd apps/api && go vet ./...
	cd apps/api && golangci-lint run ./...
	cd apps/api && go test ./...

check-web: ## Format, lint, typecheck, and test the web app
	cd apps/web && pnpm format:check
	cd apps/web && pnpm lint
	cd apps/web && pnpm typecheck
	cd apps/web && pnpm test
