# SkyVoucher — developer command reference.
# Run `make help` to list all available targets.

BACKEND_DIR  := backend
FRONTEND_DIR := frontend

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

## ---- Setup ----

.PHONY: setup
setup: env install ## Create .env files then install all dependencies

.PHONY: env
env: ## Create .env files from .env.example (skips existing)
	@test -f $(BACKEND_DIR)/.env || cp $(BACKEND_DIR)/.env.example $(BACKEND_DIR)/.env
	@test -f $(FRONTEND_DIR)/.env || cp $(FRONTEND_DIR)/.env.example $(FRONTEND_DIR)/.env
	@echo "Backend and frontend .env files ready."

.PHONY: install
install: ## Install backend and frontend dependencies
	cd $(BACKEND_DIR) && go mod download
	cd $(FRONTEND_DIR) && pnpm install

## ---- Local development ----

.PHONY: backend
backend: ## Run the Go backend (:8080)
	cd $(BACKEND_DIR) && go run .

.PHONY: frontend
frontend: ## Run the Vite dev server (:5173)
	cd $(FRONTEND_DIR) && pnpm dev

## ---- Quality checks ----

.PHONY: lint
lint: ## Lint backend (go vet) and frontend (eslint)
	cd $(BACKEND_DIR) && go vet ./...
	cd $(FRONTEND_DIR) && pnpm lint

.PHONY: format
format: ## Format backend (gofmt) and frontend (prettier)
	cd $(BACKEND_DIR) && gofmt -w .
	cd $(FRONTEND_DIR) && pnpm format

.PHONY: format-check
format-check: ## Check formatting without writing
	cd $(BACKEND_DIR) && test -z "$$(gofmt -l .)"
	cd $(FRONTEND_DIR) && pnpm format:check

.PHONY: typecheck
typecheck: ## Type-check the frontend
	cd $(FRONTEND_DIR) && pnpm typecheck

## ---- Tests ----

.PHONY: test
test: test-backend ## Run all backend unit tests

.PHONY: test-backend
test-backend: ## Run Go unit tests
	cd $(BACKEND_DIR) && go test ./...

.PHONY: test-e2e
test-e2e: ## Run Playwright end-to-end tests
	cd $(FRONTEND_DIR) && pnpm exec playwright install chromium && pnpm test:e2e

## ---- Build ----

.PHONY: build
build: ## Build backend binary and frontend bundle
	cd $(BACKEND_DIR) && go build -o bin/server .
	cd $(FRONTEND_DIR) && pnpm build

## ---- Docker ----

.PHONY: up
up: ## Build and start the full stack (http://localhost:3000)
	docker compose up --build -d

.PHONY: down
down: ## Stop the stack (keeps the database volume)
	docker compose down

.PHONY: down-clean
down-clean: ## Stop the stack and remove the database volume
	docker compose down -v

.PHONY: logs
logs: ## Tail container logs
	docker compose logs -f

.PHONY: ps
ps: ## Show container status
	docker compose ps

## ---- Housekeeping ----

.PHONY: clean
clean: ## Remove build artifacts and local SQLite files
	rm -rf $(BACKEND_DIR)/bin $(FRONTEND_DIR)/dist
	rm -f $(BACKEND_DIR)/*.db $(BACKEND_DIR)/*.db-shm $(BACKEND_DIR)/*.db-wal
