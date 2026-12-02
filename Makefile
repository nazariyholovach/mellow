.DEFAULT_GOAL := help

.PHONY: help up build test lint format stop down clean logs shell api \
        sqlc migrate-create migrate-status migrate-apply migrate-down

# --------------------------------------------------
# Development
# --------------------------------------------------

up:
	docker compose up --build $(filter-out $@,$(MAKECMDGOALS))

build:
	docker compose build $(filter-out $@,$(MAKECMDGOALS))

stop:
	docker compose stop $(filter-out $@,$(MAKECMDGOALS))

down:
	docker compose down

clean:
	docker compose down --remove-orphans

logs:
	docker compose logs -f $(filter-out $@,$(MAKECMDGOALS))

shell:
	docker compose exec $(filter-out $@,$(MAKECMDGOALS)) sh

# --------------------------------------------------
# Code Quality
# --------------------------------------------------

test:
	docker compose run --rm --no-deps $(filter-out $@,$(MAKECMDGOALS)) go test ./...

lint:
	docker compose run --rm --no-deps $(filter-out $@,$(MAKECMDGOALS)) golangci-lint run

format:
	docker compose run --rm --no-deps $(filter-out $@,$(MAKECMDGOALS)) go fmt ./...

# --------------------------------------------------
# Database / SQLC
# --------------------------------------------------

sqlc:
	docker run --rm -v "$(PWD):/src" -w /src sqlc/sqlc generate -f apps/api/sqlc.yaml

migrate-create:
	@test -n "$(name)" || (echo "Usage: make migrate-create name=create_users_table"; exit 1)
	@set -a; . ./.env; set +a; atlas migrate diff "$(name)" --env local
	@basename "$$(ls -t apps/api/db/migrations/*.sql | head -n 1)"

migrate-status:
	@set -a; . ./.env; set +a; atlas migrate status --env local

migrate-apply:
	@set -a; . ./.env; set +a; atlas migrate apply --env local

migrate-down:
	@set -a; . ./.env; set +a; atlas migrate down --env local

help:
	@echo "Development:"
	@echo "  make up [service]              Start services"
	@echo "  make build [service]            Build services"
	@echo "  make stop [service]             Stop services"
	@echo "  make down                       Stop and remove containers"
	@echo "  make clean                      Remove containers and orphans"
	@echo "  make logs [service]             Follow service logs"
	@echo "  make shell <service>            Open a shell in a running service"
	@echo ""
	@echo "Code Quality:"
	@echo "  make test <service>             Run tests"
	@echo "  make lint <service>             Run linter"
	@echo "  make format <service>           Format Go code"
	@echo ""
	@echo "Database:"
	@echo "  make sqlc                       Generate Go code from SQL queries"
	@echo "  make migrate-create name=<name> Generate a new migration"
	@echo "  make migrate-status 						 Show applied and pending migrations"
	@echo "  make migrate-apply              Apply pending migrations"
	@echo "  make migrate-down               Roll back migrations (undo changes)"

api:
	@:
