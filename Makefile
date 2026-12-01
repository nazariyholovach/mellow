.DEFAULT_GOAL := help

.PHONY: help dev build test lint format stop down clean logs shell api

dev:
	docker compose up --build $(filter-out $@,$(MAKECMDGOALS))

build:
	docker compose build $(filter-out $@,$(MAKECMDGOALS))

test:
	docker compose run --rm --no-deps $(filter-out $@,$(MAKECMDGOALS)) go test ./...

lint:
	docker compose run --rm --no-deps $(filter-out $@,$(MAKECMDGOALS)) golangci-lint run

format:
	docker compose run --rm --no-deps $(filter-out $@,$(MAKECMDGOALS)) go fmt ./...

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

help:
	@echo "Usage: make <command> [service]"
	@echo "Example: make dev api"

api:
	@:
