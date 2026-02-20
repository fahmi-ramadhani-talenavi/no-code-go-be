.PHONY: help build test run clean proto docker-up docker-down

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build all services
	@echo "Building Form Service..."
	cd services/form-service && go build -o ../../bin/form-service ./cmd/
	@echo "Building Reporting Service..."
	cd services/reporting-service && go build -o ../../bin/reporting-service ./cmd/
	@echo "Building API Gateway..."
	cd services/api-gateway && go build -o ../../bin/api-gateway ./cmd/
	@echo "Build completed!"

test: ## Run tests
	go test ./... -v

run-form: ## Run Form Service locally
	cd services/form-service && go run ./cmd/main.go

run-reporting: ## Run Reporting Service locally
	cd services/reporting-service && go run ./cmd/main.go

run-gateway: ## Run API Gateway locally
	cd services/api-gateway && go run ./cmd/main.go

run-all: ## Run all services locally (requires terminal tabs)
	@echo "Starting all services..."
	@echo "Run in separate terminals:"
	@echo "  make run-form"
	@echo "  make run-reporting"
	@echo "  make run-gateway"

clean: ## Clean build artifacts
	rm -rf bin/
	find . -name "go.sum" -delete

proto: ## Generate protobuf files
	@echo "Generating protobuf files..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/*.proto
	@echo "Protobuf generation completed!"

docker-up: ## Start Docker Compose
	cd deployments/docker && docker-compose up -d
	@echo "Services started! API Gateway available at http://localhost:8080"

docker-down: ## Stop Docker Compose
	cd deployments/docker && docker-compose down
	@echo "Services stopped!"

docker-logs: ## Show Docker logs
	cd deployments/docker && docker-compose logs -f

docker-build: ## Build Docker images
	cd deployments/docker && docker-compose build

migrate: ## Run database migrations
	@echo "Migrations will run automatically when services start"

dev: ## Run in development mode (auto-reload with air)
	@echo "Install air: go install github.com/cosmtrek/air@latest"
	@echo "Then run: air -c .air.toml"

# Database commands
db-create: ## Create database (PostgreSQL)
	docker exec -it remake-postgres psql -U remake -c "CREATE DATABASE remake;" 2>/dev/null || echo "Database may already exist"

db-drop: ## Drop database
	docker exec -it remake-postgres psql -U remake -c "DROP DATABASE IF EXISTS remake;"

db-reset: ## Reset database (WARNING: Deletes all data)
	@echo "WARNING: This will delete all data!"
	make db-drop
	make db-create
