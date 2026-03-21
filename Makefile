# ── Variables ─────────────────────────────────────────────────────────────────
APP       := api
MODULE    := github.com/psavelis/digital-eca
CMD       := ./cmd/api
BIN       := ./bin/$(APP)

COMPOSE   := docker compose
GO        := go
TF        := terraform

# Inherit DB_DSN from the environment; fall back to the local dev default
# (postgres exposed on localhost:5432 by "make db-up").
DB_DSN    ?= postgres://eca_user:changeme@localhost:5432/digital_eca?sslmode=disable

# Terraform working directory for terraform targets.
TF_ENV    ?= prod
TF_DIR    := terraform/environments/$(TF_ENV)

# Image tag passed to tf-push and tf-deploy (default: git short SHA).
TAG       ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "latest")

# ── Default target ─────────────────────────────────────────────────────────────
.DEFAULT_GOAL := help

# ── Phony targets ─────────────────────────────────────────────────────────────
.PHONY: help env build run test test-v lint vet tidy \
        up up-db down logs ps clean \
        tf-bootstrap tf-init tf-validate tf-fmt tf-plan tf-apply \
        tf-push tf-deploy ecr-login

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
test: ## Run all unit tests (short mode)
	$(GO) test -count=1 ./...

test-v: ## Run all unit tests with verbose output
	$(GO) test -v -count=1 ./...

test-integration: ## Run PostgreSQL integration tests (requires DB_DSN / up-db)
	$(GO) test -tags integration -race -v -timeout 120s -count=1 ./internal/infrastructure/postgres/...

test-e2e: ## Run E2E HTTP tests (no external services needed)
	$(GO) test -tags e2e -race -v -timeout 60s -count=1 ./test/e2e/...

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

# ── Terraform ─────────────────────────────────────────────────────────────────
tf-bootstrap: ## Create the S3 state bucket and DynamoDB lock table (run once)
	cd terraform/bootstrap && $(TF) init && $(TF) apply

tf-init: ## Initialise Terraform for the current TF_ENV (default: prod)
	@echo "Initialising Terraform for env=$(TF_ENV) ..."
	cd $(TF_DIR) && $(TF) init

tf-fmt: ## Format all Terraform files
	$(TF) fmt -recursive terraform/

tf-validate: ## Validate Terraform configuration for TF_ENV
	cd $(TF_DIR) && $(TF) validate

tf-plan: ## Generate a Terraform execution plan for TF_ENV
	@[ -f $(TF_DIR)/terraform.tfvars ] || { \
		echo "ERROR: $(TF_DIR)/terraform.tfvars not found."; \
		echo "Copy terraform.tfvars.example → terraform.tfvars and fill in required values."; \
		exit 1; \
	}
	cd $(TF_DIR) && $(TF) plan -out=tfplan

tf-apply: ## Apply the saved Terraform plan for TF_ENV
	cd $(TF_DIR) && $(TF) apply tfplan

# ── ECR helpers ───────────────────────────────────────────────────────────────
ecr-login: ## Authenticate Docker to ECR (requires AWS credentials in environment)
	@AWS_REGION=$${AWS_DEFAULT_REGION:-us-east-1}; \
	AWS_ACCOUNT=$$(aws sts get-caller-identity --query Account --output text); \
	aws ecr get-login-password --region "$$AWS_REGION" \
		| docker login --username AWS --password-stdin \
		  "$${AWS_ACCOUNT}.dkr.ecr.$${AWS_REGION}.amazonaws.com"

tf-push: ## Build and push a Docker image to ECR  (usage: make tf-push TAG=v1.2.3)
	@ECR_URL=$$(cd $(TF_DIR) && $(TF) output -raw ecr_repository_url 2>/dev/null); \
	if [ -z "$$ECR_URL" ]; then echo "Run 'make tf-apply' first to create the ECR repository."; exit 1; fi; \
	docker build -t "$$ECR_URL:$(TAG)" .; \
	docker push "$$ECR_URL:$(TAG)"; \
	echo "Pushed: $$ECR_URL:$(TAG)"

tf-deploy: ## Force a new ECS deployment with the current task definition
	@CLUSTER=$$(cd $(TF_DIR) && $(TF) output -raw ecs_cluster_name 2>/dev/null); \
	SERVICE=$$(cd $(TF_DIR) && $(TF) output -raw ecs_service_name 2>/dev/null); \
	aws ecs update-service --cluster "$$CLUSTER" --service "$$SERVICE" --force-new-deployment --no-cli-pager; \
	echo "Deployment triggered for $$SERVICE on $$CLUSTER"
