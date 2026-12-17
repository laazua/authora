SHELL := /bin/bash
.DEFAULT_GOAL := help

-include .env
export

COMPOSE := docker compose -f deploy/docker-compose.yml
BACKEND := $(MAKE) -C backend
GO ?= go
PNPM ?= pnpm
PSQL ?= psql

DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= authora
DB_PASSWORD ?= change_me
DB_NAME ?= authora
DB_SSLMODE ?= disable

export PGPASSWORD := $(DB_PASSWORD)
PSQL_CMD := $(PSQL) -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) -d $(DB_NAME)

.PHONY: help dev-up dev-down dev-logs dev-ps dev-up-full dev-down-full fmt fmt-check vet test build run-server bootstrap web-install web-dev web-build web-typecheck spec-validate check db-migrate db-migrate-down

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"; printf "Targets:\n"} /^[a-zA-Z0-9_.-]+:.*##/ {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

dev-up: ## Start postgres/redis via docker compose
	$(COMPOSE) up -d

dev-down: ## Stop postgres/redis
	$(COMPOSE) down

dev-logs: ## Tail docker compose logs
	$(COMPOSE) logs -f

dev-ps: ## Show docker compose status
	$(COMPOSE) ps

dev-up-full: ## Start full stack (postgres/redis/backend/frontend)
	$(COMPOSE) --profile full up -d --build

dev-down-full: ## Stop full stack
	$(COMPOSE) --profile full down

fmt: ## Format Go code
	cd backend && $(GO) fmt ./...

fmt-check: ## Check Go formatting (CI-compatible)
	@cd backend && out="$$(gofmt -l .)" && if [ -n "$$out" ]; then echo "gofmt required on:"; echo "$$out"; exit 1; fi

vet: ## Run go vet
	cd backend && $(GO) vet ./...

test: ## Run Go tests
	cd backend && $(GO) test ./...

build: ## Build Go packages
	cd backend && $(GO) build ./...

run-server: ## Run backend API server
	cd backend && $(GO) run ./cmd/server

# Examples:
#   make bootstrap BOOTSTRAP_ARGS='-username admin -password "YourStrongPass" -display-name Admin'
#   make bootstrap BOOTSTRAP_ARGS='-username admin -seed-rbac-admin'
bootstrap: ## Create/bootstrap admin user (set BOOTSTRAP_ARGS, see examples above)
	@test -n "$(BOOTSTRAP_ARGS)" || (echo "BOOTSTRAP_ARGS is required, e.g. make bootstrap BOOTSTRAP_ARGS='-username admin -password \"YourStrongPass\" -display-name Admin'"; exit 1)
	cd backend && $(GO) run ./cmd/bootstrap $(BOOTSTRAP_ARGS)

web-install: ## Install frontend dependencies
	cd frontend && $(PNPM) install --frozen-lockfile

HOST ?= $(shell ip -4 route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($$i=="src") print $$(i+1)}' | head -1)
HOST := $(if $(HOST),$(HOST),0.0.0.0)

web-dev: ## Run frontend dev server
	cd frontend && $(PNPM) dev --host $(HOST)

web-build: ## Build frontend (includes typecheck)
	cd frontend && $(PNPM) build

spec-validate: ## Validate OpenSpec workspace
	cd docs/specs/openspec && openspec validate --all --strict

db-migrate: ## Apply SQL migrations (*.up.sql) in order via psql (M1, no extra tool)
	@set -euo pipefail; \
	for f in backend/migrations/*.up.sql; do \
		echo "==> applying $$f"; \
		$(PSQL_CMD) -v ON_ERROR_STOP=1 -f "$$f"; \
	done

db-migrate-down: ## Apply SQL migrations (*.down.sql) in reverse order via psql
	@set -euo pipefail; \
	for f in $$(ls -1 backend/migrations/*.down.sql | sort -r); do \
		echo "==> applying $$f"; \
		$(PSQL_CMD) -v ON_ERROR_STOP=1 -f "$$f"; \
	done

check: fmt-check vet test build web-build spec-validate ## Run local checks aligned with CI
