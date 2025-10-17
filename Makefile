# Makefile automated build and run

include .env
export

# Variables
NAME=go-backend-nba
BUILD_PATH=./build
MAIN_DIR=./cmd/
MAIN_FILE=main.go
SEEDER_FILE=cmd/seeder/main.go
MIGRATE_PATH=./db/migrations
MIGRATE_DB_URL=postgresql://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

DOCKER_APP_NAME=ams-be
DOCKER_COMPOSE_FILE=docker-compose.yml

COVER_PROFILE=coverage
COVER_HTML=coverage.html

# Help command cross-platform
.PHONY: help
help:
ifeq ($(OS),Windows_NT)
	@echo Available commands:
	@powershell -Command "Get-Content Makefile | ForEach-Object { if ($$_ -match '^[a-zA-Z0-9_-]+:') { ($$_ -split ':')[0] } }"
else
	@echo "Available commands:"
	@grep -E '^[a-zA-Z0-9_-]+:' Makefile | cut -d: -f1
endif

# Build commands
.PHONY: build
build: ## Build the application
	@echo "🚀 Building the application..."
	@mkdir -p $(BUILD_PATH)
	@go build -o $(BUILD_PATH)/$(NAME) $(MAIN_DIR)$(MAIN_FILE)
	@echo "✅ Build completed at $(BUILD_PATH)/$(NAME)"

.PHONY: run
run: ## Run the application without building
	@echo "🚀 Running the application without building..."
	@go run $(MAIN_DIR)$(MAIN_FILE)

.PHONY: start
start: ## Run the compiled binary
	@echo "🚀 Running the application from build file..."
	@$(BUILD_PATH)/$(NAME)

.PHONY: build-run
build-run: ## Build and run the application
	@echo "🚀 Building and running the application..."
	@$(MAKE) build
	@$(MAKE) start
	@echo "✅ Build and run completed"

# Migration commands
.PHONY: migrate-create
migrate-create: ## Create a new migration file
	@echo "📦 Creating new migration..."
	@migrate create -ext sql -dir $(MIGRATE_PATH) $(name)

.PHONY: migrate-up
migrate-up: ## Run all up migrations
	@echo "🔼 Running up migrations..."
	@migrate -path $(MIGRATE_PATH) -database "$(MIGRATE_DB_URL)" up

.PHONY: migrate-down
migrate-down: ## Rollback N migrations (default: 1)
	@echo "🔽 Rolling back migrations..."
	@migrate -path $(MIGRATE_PATH) -database "$(MIGRATE_DB_URL)" down $(n)

.PHONY: migrate-seed
migrate-seed: ## Run the seeder script
	@echo "🌱 Starting seeder..."
	@go run $(SEEDER_FILE) --gseed

# Docker commands
.PHONY: build-docker
build-docker: ## Build Docker image
	@echo "🐳 Building Docker image for $(DOCKER_APP_NAME)..."
	@docker compose -f $(DOCKER_COMPOSE_FILE) build
	@echo "✅ Docker build completed"

.PHONY: run-docker
run-docker: ## Run Docker container
	@echo "🐳 Starting Docker container for $(DOCKER_APP_NAME)..."
	@docker compose -f $(DOCKER_COMPOSE_FILE) up -d
	@echo "✅ Docker container running"

.PHONY: stop-docker
stop-docker: ## Stop Docker container
	@echo "🛑 Stopping Docker container for $(DOCKER_APP_NAME)..."
	@docker compose -f $(DOCKER_COMPOSE_FILE) down

.PHONY: logs-docker
logs-docker: ## Show Docker logs
	@echo "📜 Showing logs for $(DOCKER_APP_NAME)... (Ctrl+C to stop viewing)"
	@docker compose -f $(DOCKER_COMPOSE_FILE) logs -f $(DOCKER_APP_NAME)

# Swagger commands
.PHONY: swag
swag: ## Generate Swagger documentation
	@echo "🚀 Generating Swagger documentation..."
	@swag init -g cmd/main.go
	@echo "Swagger documentation generated in ./docs"

# Testing commands
.PHONY: test
test: ## Run all tests with coverage
	@echo "🧪 Running tests with coverage..."
	@go test -v -cover -coverprofile=$(COVER_PROFILE) ./...

.PHONY: test-cover
test-cover: ## Show coverage summary in terminal
	@echo "📊 Coverage summary:"
	@go tool cover -func=$(COVER_PROFILE)

.PHONY: test-cover-open
test-cover-open: ## Open coverage report in browser
	@echo "🌐 Opening coverage report in browser..."
	@go tool cover -html=$(COVER_PROFILE)

.PHONY: test-cover-html
test-cover-html: ## Generate coverage report as HTML file
	@echo "📄 Generating coverage HTML file: $(COVER_HTML)"
	@go tool cover -html=$(COVER_PROFILE) -o $(COVER_HTML)

.PHONY: test-coverage
test-coverage: test test-cover test-cover-html ## Run full coverage pipeline
	@echo "✅ Coverage pipeline done. Open $(COVER_HTML) to view."

.PHONY: migrate-fix
migrate-fix: ## Force fix dirty migration version manually
	@if [ -z "$(version)" ]; then \
		echo "⚠️  Usage: make migrate-fix version=<migration_version>"; \
		echo "   Example: make migrate-fix version=20251016074519"; \
		exit 1; \
	fi
	@echo "🧹 Forcing migration version $(version) to clean state..."
	@migrate -path $(MIGRATE_PATH) -database "$(MIGRATE_DB_URL)" force $(version)
	@echo "✅ Database migration version $(version) set to clean."


# Catch-all rule for unknown targets
%:
	@echo "❌ Unknown command: '$@'"
	@echo "👉 Run 'make help' to see available commands."
