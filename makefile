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
