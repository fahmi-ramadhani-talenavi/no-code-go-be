# 🧪 Testing Guide

## 📋 Overview

This project uses a comprehensive testing strategy with:
- **Unit Tests** - Test individual components in isolation
- **Integration Tests** - Test components working together
- **End-to-End Tests** - Test complete workflows
- **Performance Tests** - Test system performance under load

---

## 🚀 Quick Start

### Run All Tests

```bash
# From project root
make test

# Or from form-service
cd services/form-service
make test
```

### Run Unit Tests Only

```bash
make test-unit
```

### Run Integration Tests

```bash
# Set environment variable
export INTEGRATION_TEST=true

# Run integration tests
make test-integration
```

### Run Tests with Coverage

```bash
make test-coverage

# View coverage report
open coverage.html
```

---

## 📁 Test Structure

```
services/form-service/
├── internal/
│   ├── repository/
│   │   ├── form_repository.go
│   │   ├── form_repository_test.go      # Unit tests
│   │   ├── submission_repository.go
│   │   └── submission_repository_test.go
│   ├── service/
│   │   ├── form_service.go
│   │   ├── form_service_test.go         # Unit tests
│   │   └── submission_service.go
│   └── testutil/
│       └── testutil.go                  # Test helpers
├── integration/
│   └── integration_test.go              # Integration tests
└── Makefile                             # Test commands
```

---

## 🧪 Unit Tests

### Example: Repository Test

```go
func TestFormRepository_Create(t *testing.T) {
    // Setup
    db, mock, err := sqlmock.New()
    defer db.Close()
    
    repo := NewFormRepository(db)
    
    // Mock expectations
    mock.ExpectExec("INSERT INTO forms").
        WithArgs(sqlmock.AnyArg(), "Test Form", ...).
        WillReturnResult(sqlmock.NewResult(1, 1))
    
    // Execute
    err = repo.Create(context.Background(), &pb.Form{...})
    
    // Assert
    assert.NoError(t, err)
    assert.NoError(t, mock.ExpectationsWereMet())
}
```

### Example: Service Test

```go
func TestFormService_CreateForm(t *testing.T) {
    // Setup with test service
    service, mock, cleanup := setupTestService(t)
    defer cleanup()
    
    // Mock expectations
    mock.ExpectExec("INSERT INTO forms").WillReturnResult(...)
    
    // Execute
    resp, err := service.CreateForm(ctx, &pb.CreateFormRequest{...})
    
    // Assert
    assert.True(t, resp.Success)
    assert.NotNil(t, resp.Form)
}
```

### Test Helpers

```go
// Use test builders for easy test data creation
form := testutil.NewTestFormBuilder().
    WithName("Contact Form").
    WithField("name", "Full Name", pb.FieldType_FIELD_TYPE_TEXT, true).
    WithField("email", "Email", pb.FieldType_FIELD_TYPE_EMAIL, true).
    Build()

submission := testutil.NewTestSubmissionBuilder().
    WithFormID(form.Id).
    WithData("name", "John Doe").
    WithData("email", "john@example.com").
    Build()
```

---

## 🔗 Integration Tests

### Setup

Integration tests require a running database:

```bash
# Start database
docker run -d --name remake-postgres \
  -e POSTGRES_DB=remake \
  -e POSTGRES_USER=remake \
  -e POSTGRES_PASSWORD=remake \
  -p 5432:5432 postgres:15

# Set environment variable
export INTEGRATION_TEST=true

# Run integration tests
make test-integration
```

### Example: Complete Workflow Test

```go
func TestFormService_Integration(t *testing.T) {
    // Connect to real database
    db, err := database.New(cfg.Database)
    
    // Create service with real dependencies
    service := service.NewFormService(...)
    
    // Test complete workflow
    t.Run("CreateForm", func(t *testing.T) {
        resp := service.CreateForm(ctx, req)
        formID := resp.Form.Id
        
        t.Run("GetForm", func(t *testing.T) {
            // Test get
        })
        
        t.Run("UpdateForm", func(t *testing.T) {
            // Test update
        })
        
        t.Run("PublishForm", func(t *testing.T) {
            // Test publish
        })
    })
}
```

---

## 📊 Test Coverage

### Generate Coverage Report

```bash
# HTML report
make test-coverage
open coverage.html

# Text report
make test-coverage-text
```

### Coverage Goals

| Component | Goal | Current |
|-----------|------|---------|
| Repository Layer | 80% | - |
| Service Layer | 75% | - |
| Handler Layer | 70% | - |
| Overall | 75% | - |

### Check Coverage by Package

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

---

## ⚡ Performance Tests

### Run Performance Tests

```bash
# Run benchmark tests
make test-bench

# Run with race detector
make test-race
```

### Example: Bulk Operation Performance

```go
func TestBulkOperations_Performance(t *testing.T) {
    start := time.Now()
    
    // Create 1000 submissions
    resp := service.BulkCreateSubmissions(ctx, &pb.BulkSubmissionsRequest{
        Submissions: make([]*pb.CreateSubmissionRequest, 1000),
    })
    
    elapsed := time.Since(start)
    
    // Assert performance
    assert.Less(t, elapsed, 10*time.Second)
    assert.Equal(t, 1000, resp.CreatedCount)
    
    t.Logf("Created 1000 submissions in %v", elapsed)
}
```

---

## 🎯 Test Commands

### Basic Commands

```bash
# Run all tests
make test

# Run unit tests
make test-unit

# Run integration tests
make test-integration

# Run with coverage
make test-coverage

# Clean test artifacts
make test-clean
```

### Service-Specific

```bash
# Form service tests
make test-form-unit
make test-form-integration
make test-form-coverage

# Reporting service tests
make test-reporting-unit

# API gateway tests
make test-gateway-unit
```

### Advanced

```bash
# Run specific test
make test-specific TEST_NAME=TestFormService_CreateForm

# Run tests in package
make test-package PKG=./internal/repository

# Run with race detector
make test-race

# Run benchmarks
make test-bench
```

---

## 🧩 Mocking

### Generate Mocks

```bash
# Install mockgen
go install github.com/golang/mock/mockgen@latest

# Generate mocks
make mocks
```

### Use Mocks in Tests

```go
// Create mock repository
mockRepo := mocks.NewMockFormRepository(ctrl)

// Setup expectations
mockRepo.EXPECT().
    Create(gomock.Any(), gomock.Any()).
    Return(nil)

// Use in service
service := service.NewFormService(mockRepo, ...)
```

---

## 📝 Best Practices

### ✅ DO

1. **Name tests clearly**
   ```go
   func TestFormService_CreateForm_WithValidData(t *testing.T)
   func TestFormService_CreateForm_WithInvalidData_ReturnsError(t *testing.T)
   ```

2. **Use test helpers**
   ```go
   form := testutil.CreateTestContactForm()
   ```

3. **Test edge cases**
   ```go
   t.Run("WithEmptyFields", ...)
   t.Run("WithInvalidTypes", ...)
   t.Run("WithMissingRequiredFields", ...)
   ```

4. **Use table-driven tests**
   ```go
   tests := []struct {
       name     string
       input    string
       expected error
   }{
       {"valid", "test", nil},
       {"invalid", "", errRequired},
   }
   ```

5. **Clean up resources**
   ```go
   defer cleanup()
   defer db.Close()
   ```

### ❌ DON'T

1. **Don't test implementation details**
   ```go
   // Bad: Tests internal state
   assert.Equal(t, 5, service.internalCounter)
   
   // Good: Tests behavior
   assert.Equal(t, expected, service.DoSomething())
   ```

2. **Don't skip error checking**
   ```go
   // Bad: Ignores errors
   resp, _ := service.CreateForm(ctx, req)
   
   // Good: Checks errors
   resp, err := service.CreateForm(ctx, req)
   require.NoError(t, err)
   ```

3. **Don't use magic numbers**
   ```go
   // Bad
   time.Sleep(1000000000)
   
   // Good
   time.Sleep(1 * time.Second)
   ```

---

## 🐛 Debugging Tests

### Verbose Output

```bash
go test -v ./...
```

### Run Specific Test

```bash
go test -v -run TestFormService_CreateForm ./...
```

### Show Logs

```bash
# Set log level in test
logger.SetLevel(logrus.DebugLevel)
```

### Debug Database Tests

```bash
# Keep database after test
export KEEP_DB=true

# Check test data
docker exec -it remake-postgres psql -U remake -c "SELECT * FROM forms;"
```

---

## 📈 CI/CD Integration

### GitHub Actions Example

```yaml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_DB: remake
          POSTGRES_USER: remake
          POSTGRES_PASSWORD: remake
        ports:
          - 5432:5432
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v2
        with:
          go-version: 1.21
      - run: make ci-test
      - uses: codecov/codecov-action@v2
```

### GitLab CI Example

```yaml
test:
  image: golang:1.21
  services:
    - postgres:15
  variables:
    POSTGRES_DB: remake
    POSTGRES_USER: remake
    POSTGRES_PASSWORD: remake
  script:
    - make ci-test
  coverage: '/TOTAL.*\s+(\d+\.\d+%)/'
```

---

## 📚 References

- [Go Testing Package](https://golang.org/pkg/testing/)
- [Testify Assertions](https://github.com/stretchr/testify)
- [sqlmock](https://github.com/DATA-DOG/go-sqlmock)
- [Go Mock](https://github.com/golang/mock)
- [Table Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)

---

## 🆘 Troubleshooting

### Test Fails with "connection refused"

```bash
# Check if database is running
docker ps | grep postgres

# Start database
docker-compose up -d postgres
```

### Test Timeout

```bash
# Increase timeout
go test -timeout 300s ./integration/...
```

### Race Condition Detected

```bash
# Run with race detector
go test -race ./...

# Fix data races in code
```

### Mock Expectations Not Met

```go
// Debug: Print expected vs actual calls
mock.ExpectationsWereMet() // Returns detailed error
```

---

**Happy Testing! 🧪**
