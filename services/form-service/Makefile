.PHONY: help test test-unit test-integration test-coverage test-clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ====================
# Test Targets
# ====================

test: ## Run all tests (unit + integration)
	@echo "Running all tests..."
	go test -v ./... -timeout 30s

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	go test -v ./internal/... -timeout 30s -short

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	@echo "Make sure database is running and INTEGRATION_TEST=true is set"
	INTEGRATION_TEST=true go test -v ./integration/... -timeout 300s

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"
	@echo "Open with: open coverage.html"

test-coverage-text: ## Run tests and show coverage in terminal
	@echo "Running tests with coverage (text)..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

test-clean: ## Clean test artifacts
	@echo "Cleaning test artifacts..."
	rm -f coverage.out coverage.html
	rm -rf test-results/
	@echo "Cleaned!"

test-race: ## Run tests with race detector
	@echo "Running tests with race detector..."
	go test -v -race ./... -timeout 60s

test-bench: ## Run benchmark tests
	@echo "Running benchmark tests..."
	go test -v -bench=. -benchmem ./...

# ====================
# Form Service Tests
# ====================

test-form-unit: ## Run form service unit tests
	@echo "Running form service unit tests..."
	cd services/form-service && go test -v ./internal/repository/... ./internal/service/... -timeout 30s

test-form-integration: ## Run form service integration tests
	@echo "Running form service integration tests..."
	cd services/form-service && INTEGRATION_TEST=true go test -v ./integration/... -timeout 300s

test-form-coverage: ## Run form service tests with coverage
	@echo "Running form service tests with coverage..."
	cd services/form-service && \
	go test -v -coverprofile=coverage.out ./... && \
	go tool cover -html=coverage.out -o coverage.html && \
	go tool cover -func=coverage.out

# ====================
# Reporting Service Tests
# ====================

test-reporting-unit: ## Run reporting service unit tests
	@echo "Running reporting service unit tests..."
	cd services/reporting-service && go test -v ./internal/... -timeout 30s

test-reporting-integration: ## Run reporting service integration tests
	@echo "Running reporting service integration tests..."
	cd services/reporting-service && INTEGRATION_TEST=true go test -v ./integration/... -timeout 300s

# ====================
# API Gateway Tests
# ====================

test-gateway-unit: ## Run API gateway unit tests
	@echo "Running API gateway unit tests..."
	cd services/api-gateway && go test -v ./internal/... -timeout 30s

test-gateway-integration: ## Run API gateway integration tests
	@echo "Running API gateway integration tests..."
	cd services/api-gateway && INTEGRATION_TEST=true go test -v ./integration/... -timeout 300s

# ====================
# CI/CD Targets
# ====================

ci-test: test-unit test-integration test-coverage ## Run all CI tests
	@echo "CI tests completed successfully!"

ci-lint: ## Run linters
	@echo "Running linters..."
	golangci-lint run ./...

ci-check: ci-lint ci-test ## Run all CI checks
	@echo "All CI checks passed!"

# ====================
# Development Helpers
# ====================

test-watch: ## Watch and run tests on file changes
	@echo "Installing air..."
	go install github.com/cosmtrek/air@latest
	@echo "Starting test watcher..."
	air -c .air.test.toml

test-fast: ## Run fast tests only (skip integration)
	@echo "Running fast tests..."
	go test -v -short -timeout 30s ./...

test-slow: ## Run slow tests (integration only)
	@echo "Running slow tests..."
	INTEGRATION_TEST=true go test -v -timeout 300s ./integration/...

# ====================
# Mock Generation
# ====================

mocks: ## Generate mocks for testing
	@echo "Installing mockgen..."
	go install github.com/golang/mock/mockgen@latest
	@echo "Generating mocks..."
	mockgen -source=internal/repository/form_repository.go -destination=internal/repository/mocks/form_repository_mock.go
	mockgen -source=internal/repository/submission_repository.go -destination=internal/repository/mocks/submission_repository_mock.go
	@echo "Mocks generated!"

# ====================
# Examples
# ====================

test-example: ## Run example test
	@echo "Running example test..."
	go test -v -run Example ./...

test-specific: ## Run specific test by name (usage: make test-specific TEST_NAME=TestFormService_CreateForm)
	@echo "Running specific test: $(TEST_NAME)"
	go test -v -run $(TEST_NAME) ./...

test-package: ## Run tests in specific package (usage: make test-package PKG=./internal/repository)
	@echo "Running tests in package: $(PKG)"
	go test -v $(PKG)
