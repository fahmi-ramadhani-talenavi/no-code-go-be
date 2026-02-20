package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/remake/services/form-service/internal/handler"
	"github.com/remake/services/form-service/internal/repository"
	"github.com/remake/services/form-service/internal/service"
	"github.com/remake/shared/config"
	"github.com/remake/shared/database"
	"github.com/remake/shared/pb"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// TestMain sets up integration test environment
func TestMain(m *testing.M) {
	// Skip if not integration test
	if os.Getenv("INTEGRATION_TEST") != "true" {
		fmt.Println("Skipping integration tests. Set INTEGRATION_TEST=true to run.")
		os.Exit(0)
	}

	// Run tests
	code := m.Run()
	os.Exit(code)
}

// Integration test for complete form workflow
func TestFormService_Integration(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test")
	}

	// Load config
	cfg := config.Load()

	// Setup logger
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	// Connect to database
	db, err := database.New(cfg.Database)
	require.NoError(t, err)
	defer db.Close()

	// Run migrations
	err = db.Migrate(cfg.Database.Driver)
	require.NoError(t, err)

	// Create repositories
	formRepo := repository.NewFormRepository(db.DB)
	submissionRepo := repository.NewSubmissionRepository(db.DB)

	// Create service
	formService := service.NewFormService(formRepo, submissionRepo, db, cfg.Database.Driver, logger)

	// Test 1: Create Form
	t.Run("CreateForm", func(t *testing.T) {
		req := &pb.CreateFormRequest{
			Name:        "Integration Test Form",
			Description: "Form for integration testing",
			IsMultiStep: false,
			Fields: []*pb.Field{
				{
					Name:     "test_field",
					Label:    "Test Field",
					Type:     pb.FieldType_FIELD_TYPE_TEXT,
					Required: true,
					MaxLength: 100,
				},
			},
		}

		resp, err := formService.CreateForm(context.Background(), req)
		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.NotNil(t, resp.Form)
		assert.Equal(t, "Integration Test Form", resp.Form.Name)

		// Save form ID for later tests
		formID := resp.Form.Id
		t.Logf("Created form with ID: %s", formID)

		// Test 2: Get Form
		t.Run("GetForm", func(t *testing.T) {
			getResp, err := formService.GetForm(context.Background(), &pb.GetFormRequest{Id: formID})
			require.NoError(t, err)
			assert.True(t, getResp.Success)
			assert.Equal(t, formID, getResp.Form.Id)
		})

		// Test 3: Update Form
		t.Run("UpdateForm", func(t *testing.T) {
			updateResp, err := formService.UpdateForm(context.Background(), &pb.UpdateFormRequest{
				Id:          formID,
				Name:        "Updated Integration Test Form",
				Description: "Updated description",
			})
			require.NoError(t, err)
			assert.True(t, updateResp.Success)
			assert.Equal(t, "Updated Integration Test Form", updateResp.Form.Name)
		})

		// Test 4: Publish Form
		t.Run("PublishForm", func(t *testing.T) {
			pubResp, err := formService.PublishForm(context.Background(), &pb.PublishFormRequest{
				Id:      formID,
				Version: "1.0.0",
			})
			require.NoError(t, err)
			assert.True(t, pubResp.Success)
			assert.Equal(t, pb.FormStatus_FORM_STATUS_PUBLISHED, pubResp.Form.Status)
		})

		// Test 5: Create Submission
		t.Run("CreateSubmission", func(t *testing.T) {
			submissionService := service.NewSubmissionService(formRepo, submissionRepo, db, cfg.Database.Driver, logger)

			subReq := &pb.CreateSubmissionRequest{
				FormId: formID,
				Data: map[string]string{
					"test_field": "Test Value",
				},
				SubmittedBy: "integration@test.com",
			}

			subResp, err := submissionService.CreateSubmission(context.Background(), subReq)
			require.NoError(t, err)
			assert.True(t, subResp.Success)
			assert.NotNil(t, subResp.Submission)
			t.Logf("Created submission with ID: %s", subResp.Submission.Id)
		})

		// Test 6: List Forms
		t.Run("ListForms", func(t *testing.T) {
			listResp, err := formService.ListForms(context.Background(), &pb.ListFormsRequest{
				Page:     1,
				PageSize: 10,
				Search:   "Integration",
			})
			require.NoError(t, err)
			assert.True(t, listResp.Success)
			assert.GreaterOrEqual(t, listResp.Total, int32(1))
		})

		// Test 7: Get Form Data
		t.Run("GetFormData", func(t *testing.T) {
			dataResp, err := formService.GetFormData(context.Background(), &pb.GetFormRequest{Id: formID})
			require.NoError(t, err)
			assert.True(t, dataResp.Success)
			t.Logf("Form data has %d records", dataResp.TotalRecords)
		})

		// Test 8: Delete Form
		t.Run("DeleteForm", func(t *testing.T) {
			delResp, err := formService.DeleteForm(context.Background(), &pb.DeleteFormRequest{Id: formID})
			require.NoError(t, err)
			assert.True(t, delResp.Success)
		})
	})
}

// Integration test for gRPC server
func TestGRPCServer_Integration(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test")
	}

	// Load config
	cfg := config.Load()

	// Setup logger
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	// Connect to database
	db, err := database.New(cfg.Database)
	require.NoError(t, err)
	defer db.Close()

	// Create repositories
	formRepo := repository.NewFormRepository(db.DB)
	submissionRepo := repository.NewSubmissionRepository(db.DB)

	// Create services
	formService := service.NewFormService(formRepo, submissionRepo, db, cfg.Database.Driver, logger)
	submissionService := service.NewSubmissionService(formRepo, submissionRepo, db, cfg.Database.Driver, logger)

	// Create gRPC server
	grpcServer := handler.NewGRPCServer(logger)

	// Start server on test port
	go func() {
		err := grpcServer.Start(50060, formService, submissionService) // Use different port for tests
		if err != nil && err.Error() != "closed" {
			logger.Errorf("Server error: %v", err)
		}
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Create gRPC client
	conn, err := grpc.Dial("localhost:50060", grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	defer conn.Close()

	client := pb.NewFormServiceClient(conn)

	// Test gRPC call
	t.Run("GRPCCall", func(t *testing.T) {
		resp, err := client.ListForms(context.Background(), &pb.ListFormsRequest{
			Page:     1,
			PageSize: 10,
		})
		require.NoError(t, err)
		assert.NotNil(t, resp)
		t.Logf("Listed %d forms via gRPC", len(resp.Forms))
	})

	// Cleanup
	grpcServer.Stop()
}

// Performance test for bulk operations
func TestBulkOperations_Performance(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test")
	}

	// Load config
	cfg := config.Load()

	// Setup logger
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel)

	// Connect to database
	db, err := database.New(cfg.Database)
	require.NoError(t, err)
	defer db.Close()

	// Create repositories
	formRepo := repository.NewFormRepository(db.DB)
	submissionRepo := repository.NewSubmissionRepository(db.DB)

	// Create service
	submissionService := service.NewSubmissionService(formRepo, submissionRepo, db, cfg.Database.Driver, logger)

	// Create test form
	formReq := &pb.CreateFormRequest{
		Name:   "Performance Test Form",
		Fields: []*pb.Field{{Name: "field1", Type: pb.FieldType_FIELD_TYPE_TEXT}},
	}

	formService := service.NewFormService(formRepo, submissionRepo, db, cfg.Database.Driver, logger)
	formResp, _ := formService.CreateForm(context.Background(), formReq)
	formID := formResp.Form.Id

	defer formService.DeleteForm(context.Background(), &pb.DeleteFormRequest{Id: formID})

	// Test bulk create
	t.Run("BulkCreate1000Submissions", func(t *testing.T) {
		start := time.Now()

		var submissions []*pb.CreateSubmissionRequest
		for i := 0; i < 1000; i++ {
			submissions = append(submissions, &pb.CreateSubmissionRequest{
				FormId: formID,
				Data: map[string]string{
					"field1": fmt.Sprintf("Value %d", i),
				},
				SubmittedBy: fmt.Sprintf("user%d@test.com", i),
			})
		}

		resp, err := submissionService.BulkCreateSubmissions(context.Background(), &pb.BulkSubmissionsRequest{
			FormId:      formID,
			Submissions: submissions,
		})

		elapsed := time.Since(start)

		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.Equal(t, int32(1000), resp.CreatedCount)
		t.Logf("Created 1000 submissions in %v (%.2f submissions/sec)", elapsed, float64(1000)/elapsed.Seconds())
	})
}

// Test database connection pool
func TestDatabaseConnectionPool(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test")
	}

	// Load config
	cfg := config.Load()

	// Connect to database
	db, err := database.New(cfg.Database)
	require.NoError(t, err)
	defer db.Close()

	// Test connection pool
	stats := db.Stats()
	t.Logf("Connection Pool Stats:")
	t.Logf("  Max Open Connections: %d", stats.MaxOpenConnections)
	t.Logf("  Open Connections: %d", stats.OpenConnections)
	t.Logf("  In Use: %d", stats.InUse)
	t.Logf("  Idle: %d", stats.Idle)

	// Health check
	err = db.Health()
	assert.NoError(t, err)
	t.Log("Database health check passed")
}
