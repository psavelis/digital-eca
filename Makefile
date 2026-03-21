# ── Variables ─────────────────────────────────────────────────────────────────
APP       := api
MODULE    := github.com/psavelis/digital-eca
CMD       := ./cmd/api
BIN       := ./bin/$(APP)

COMPOSE   := docker compose
GO        := go

# Inherit DB_DSN from the environment; fall back to the local dev default
# (postgres exposed on localhost:5432 by "make db-up").
DB_DSN    ?= postgres://eca_user:changeme@localhost:5432/digital_eca?sslmode=disable

# ── Default target ─────────────────────────────────────────────────────────────
.DEFAULT_GOAL := help

# ── Phony targets ─────────────────────────────────────────────────────────────
.PHONY: help env build run test test-v lint vet tidy \
        up up-db down logs ps clean

# ── Help ───────────────────────────────────────────────────────────────────────
help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}' \
		| sort

# ── Environment setup ─────────────────────────────────────────────────────────
env: ## Copy .env.example → .env (skips if .env already exists)
	@if [ -f .env ]; then \
		echo ".env already exists – skipping."; \
	else \
		cp .env.example .env; \
		echo "Created .env from .env.example. Fill in AWS credentials before running."; \
	fi

# ── Local build and run ───────────────────────────────────────────────────────
build: ## Build a local binary to ./bin/api
	@mkdir -p bin
	$(GO) build -ldflags="-s -w" -o $(BIN) $(CMD)

run: ## Run the API locally (requires postgres reachable at DB_DSN)
	@[ -f .env ] && export $$(grep -v '^#' .env | xargs) || true
	DB_DSN="$(DB_DSN)" $(GO) run $(CMD)

# ── Testing ───────────────────────────────────────────────────────────────────
test: ## Run all tests (short mode)
	$(GO) test -count=1 ./...

test-v: ## Run all tests with verbose output
	$(GO) test -v -count=1 ./...

# ── Code quality ──────────────────────────────────────────────────────────────
vet: ## Run go vet
	$(GO) vet ./...

lint: ## Run golangci-lint (falls back to go vet if not installed)
	@if command -v golangci-lint > /dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not found – running go vet instead."; \
		$(GO) vet ./...; \
	fi

tidy: ## Run go mod tidy
	$(GO) mod tidy

# ── Docker Compose ────────────────────────────────────────────────────────────
up: ## Build image and start all services (api + postgres) — requires AWS creds
	$(COMPOSE) up --build -d

up-db: ## Start only the postgres service (for local Go development)
	$(COMPOSE) up -d postgres

dev-up: ## Start offline dev stack (postgres + api-dev with MOCK_AWS=true)
	$(COMPOSE) --profile dev up --build -d

dev: ## Run API locally in offline mode (MOCK_AWS=true, postgres via up-db first)
	MOCK_AWS=true MOCK_DOB=$${MOCK_DOB:-1990-06-15} \
		DB_DSN="$(DB_DSN)" $(GO) run $(CMD)

down: ## Stop and remove containers (preserves volumes)
	$(COMPOSE) down

logs: ## Follow logs for all services (Ctrl-C to quit)
	$(COMPOSE) logs -f

ps: ## Show running compose services
	$(COMPOSE) ps

# ── Cleanup ───────────────────────────────────────────────────────────────────
clean: ## Remove containers, volumes, and local binary
	$(COMPOSE) down -v --remove-orphans
	rm -rf bin/
