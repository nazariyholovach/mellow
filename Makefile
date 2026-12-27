.DEFAULT_GOAL := help
SERVICES := api web

.PHONY: help up build test lint format stop down clean logs shell exec api web db storybook \
        mocks graphql sqlc migrate-create migrate-status migrate-apply migrate-down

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

exec:
	docker compose exec $(filter-out $@,$(MAKECMDGOALS)) $(cmd)

storybook:
	@set -a; . ./.env; set +a; pnpm --filter web storybook

# --------------------------------------------------
# Code Quality
# --------------------------------------------------

test:
	@services="$(if $(filter-out $@,$(MAKECMDGOALS)),$(filter-out $@,$(MAKECMDGOALS)),$(SERVICES))"; \
	for service in $$services; do \
		case $$service in \
			api) (cd apps/api && go test ./...) ;; \
			web) (cd apps/web && pnpm test) ;; \
			*) echo "Unknown service: $$service"; exit 1 ;; \
		esac || exit $$?; \
	done

lint:
	@services="$(if $(filter-out $@,$(MAKECMDGOALS)),$(filter-out $@,$(MAKECMDGOALS)),$(SERVICES))"; \
	for service in $$services; do \
		case $$service in \
			api) (cd apps/api && golangci-lint run ./...) ;; \
			web) pnpm exec eslint apps/web && pnpm exec stylelint "apps/web/**/*.css" ;; \
			*) echo "Unknown service: $$service"; exit 1 ;; \
		esac || exit $$?; \
	done

format:
	@cd apps/api && go fmt ./...
	@pnpm exec prettier --write .

mocks:
	@cd apps/api && go tool mockery

graphql:
	@services="$(if $(filter-out $@,$(MAKECMDGOALS)),$(filter-out $@,$(MAKECMDGOALS)),$(SERVICES))"; \
	for service in $$services; do \
		case $$service in \
			api) (cd apps/api && go tool gqlgen generate) ;; \
			web) (cd apps/web && pnpm exec graphql-codegen --config codegen.ts) ;; \
			*) echo "Unknown service: $$service"; exit 1 ;; \
		esac || exit $$?; \
	done

# --------------------------------------------------
# Database / SQLC
# --------------------------------------------------

sqlc:
	docker run --rm -v "$(PWD):/src" -w /src sqlc/sqlc generate -f apps/api/sqlc.yaml

migrate-create:
	@test -n "$(name)" || (echo "Usage: make migrate-create name=create_users_table"; exit 1)
	@set -a; . ./.env; set +a; atlas migrate diff "$(name)" --env local
	@basename "$$(ls -t apps/api/sql/migrations/*.sql | head -n 1)"

migrate-status:
	@set -a; . ./.env; set +a; atlas migrate status --env local

migrate-apply:
	@set -a; . ./.env; set +a; atlas migrate apply --env local

migrate-down:
	@set -a; . ./.env; set +a; atlas migrate down --env local

# --------------------------------------------------
# Bootstrap
# --------------------------------------------------

bootstrap:
	@services="$(if $(filter-out $@,$(MAKECMDGOALS)),$(filter-out $@,$(MAKECMDGOALS)),$(SERVICES))"; \
	for service in $$services; do \
		case $$service in \
			api) \
				go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest ;; \
			web) pnpm install ;; \
			*) echo "Unknown service: $$service"; exit 1 ;; \
		esac || exit $$?; \
	done

help:
	@echo "Development:"
	@echo "  make up [service]               Start services"
	@echo "  make build [service]            Build services"
	@echo "  make stop [service]             Stop services"
	@echo "  make down                       Stop and remove containers"
	@echo "  make clean                      Remove containers and orphans"
	@echo "  make logs [service]             Follow service logs"
	@echo "  make shell <service>            Open a shell in a running service"
	@echo "  make exec <service> cmd=\"...\"   Run a command in a running service"
	@echo "  make storybook                  Start Storybook to preview UI components"
	@echo ""
	@echo "Code Quality:"
	@echo "  make test <service>             Run tests"
	@echo "  make lint <service>             Run linter"
	@echo "  make format                     Format all code (go fmt + Prettier)"
	@echo "  make mocks                      Generate API test mocks from interfaces"
	@echo "  make graphql [service]          Generate GraphQL code from the schema"
	@echo ""
	@echo "Database:"
	@echo "  make sqlc                       Generate Go code from SQL queries"
	@echo "  make migrate-create name=<name> Generate a new migration"
	@echo "  make migrate-status 						 Show applied and pending migrations"
	@echo "  make migrate-apply              Apply pending migrations"
	@echo "  make migrate-down               Roll back migrations (undo changes)"

api:
	@:

web:
	@:

db:
	@:
