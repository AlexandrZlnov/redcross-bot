# Makefile

format:
	@echo "Fixing file endings (CRLF -> LF) for all Go files in the project..."
	@find . -name "*.go" -type f -exec dos2unix {} \; 2>/dev/null || echo "dos2unix not found, skipping line ending conversion"
	@echo "Formatting all Go files in the project..."
	@gofmt -l -w .
	@echo "All files formatted successfully!"

tidy:
	go mod tidy

dcb:
	docker-compose build

dcu:
	docker-compose up

dcd:
	docker-compose down

dcr:
	docker-compose restart

dcl:
	docker-compose logs -f


test:
	@echo "Running tests..."
	@go test -v $(TEST_DIRS)

lint:
	@echo "Start linters..."
	@golangci-lint run ./... && echo "All linters have run successfully"

# Путь к папке с миграциями
MIGRATIONS_FOLDER=./migrations

.PHONY: create-migration
create-migration:
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is not set. Usage: make create-migration NAME=short_description"; \
		exit 1; \
	else \
		goose -dir $(MIGRATIONS_FOLDER) create $(NAME) sql; \
	fi

# Database configuration
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= postgres
DB_SSLMODE ?= disable

# Goose configuration
MIGRATIONS_DIR ?= ./migrations
GOOSE_DRIVER ?= postgres
GOOSE_DBSTRING ?= "host=$(DB_HOST) port=$(DB_PORT) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=$(DB_SSLMODE)"

# Check if goose is installed
check-goose:
	@which goose > /dev/null || (echo "goose is not installed. Install it with: go install github.com/pressly/goose/v3/cmd/goose@latest" && exit 1)

# Create database if not exists
create-db:
	@echo "Creating database $(DB_NAME)..."
	@PGPASSWORD=$(DB_PASSWORD) createdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME) 2>/dev/null || echo "Database $(DB_NAME) already exists"

# Drop database
drop-db:
	@echo "Dropping database $(DB_NAME)..."
	@PGPASSWORD=$(DB_PASSWORD) dropdb -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) $(DB_NAME) --if-exists

# Run migrations up
migrate-up: check-goose create-db
	@echo "Running migrations up..."
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) up

# Run migrations down
migrate-down: check-goose
	@echo "Running migrations down..."
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) down

# Reset database (down all migrations and up again)
migrate-reset: check-goose
	@echo "Resetting database..."
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) reset
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) up

# Check migration status
migrate-status: check-goose
	@echo "Migration status:"
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) status

# Create new migration
migrate-create: check-goose
	@read -p "Enter migration name: " name; \
	goose -dir $(MIGRATIONS_DIR) create $$name sql

# Migrate to specific version
migrate-to: check-goose
	@read -p "Enter version number: " version; \
	goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) up-to $$version

# Show migration version
migrate-version: check-goose
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) version

# Validate migrations
migrate-validate: check-goose
	@echo "Validating migrations..."
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(GOOSE_DBSTRING) validate

# Setup local development database (create db + run migrations)
db-setup: create-db migrate-up
	@echo "Local database setup complete!"

# Teardown local development database
db-teardown: migrate-down drop-db
	@echo "Local database teardown complete!"

# Install goose
install-goose:
	@echo "Installing goose..."
	@go install github.com/pressly/goose/v3/cmd/goose@latest

# Help target
migrate-help:
	@echo "Available migration commands:"
	@echo "  make migrate-up          - Run all pending migrations"
	@echo "  make migrate-down        - Roll back the most recent migration"
	@echo "  make migrate-reset       - Roll back all migrations and re-run them"
	@echo "  make migrate-status      - Show migration status"
	@echo "  make migrate-create      - Create a new migration file"
	@echo "  make migrate-to          - Migrate to a specific version"
	@echo "  make migrate-version     - Show current migration version"
	@echo "  make migrate-validate    - Validate migration files"
	@echo "  make db-setup           - Create database and run migrations"
	@echo "  make db-teardown        - Roll back migrations and drop database"
	@echo "  make create-db          - Create database only"
	@echo "  make drop-db            - Drop database only"
	@echo "  make install-goose      - Install goose migration tool"

.PHONY: check-goose create-db drop-db migrate-up migrate-down migrate-reset migrate-status migrate-create migrate-to migrate-version migrate-validate db-setup db-teardown install-goose migrate-help
