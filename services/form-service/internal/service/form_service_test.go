package service

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/remake/services/form-service/internal/repository"
	"github.com/remake/shared/database"
	"github.com/remake/shared/pb"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestService(t *testing.T) (*FormService, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Suppress logs during tests

	dbWrapper := &database.Database{DB: db}
	formRepo := repository.NewFormRepository(db)
	submissionRepo := repository.NewSubmissionRepository(db)

	service := NewFormService(formRepo, submissionRepo, dbWrapper, "postgres", logger)

	cleanup := func() {
		db.Close()
	}

	return service, mock, cleanup
}

func TestFormService_CreateForm(t *testing.T) {
	service, mock, cleanup := setupTestService(t)
	defer cleanup()

	// Mock expectations
	mock.ExpectExec("INSERT INTO forms").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Create request
	req := &pb.CreateFormRequest{
		Name:        "Test Form",
		Description: "Test Description",
		IsMultiStep: false,
		Fields: []*pb.Field{
			{
				Name:     "field1",
				Label:    "Field 1",
				Type:     pb.FieldType_FIELD_TYPE_TEXT,
				Required: true,
			},
		},
		Settings: map[string]string{"key": "value"},
	}

	// Execute
	resp, err := service.CreateForm(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.NotNil(t, resp.Form)
	assert.Equal(t, "Test Form", resp.Form.Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormService_GetForm(t *testing.T) {
	service, mock, cleanup := setupTestService(t)
	defer cleanup()

	// Mock rows
	rows := sqlmock.NewRows([]string{
		"id", "name", "table_name", "description", "version", "status",
		"is_multi_step", "steps", "fields", "settings", "workflow",
		"created_by", "updated_by", "created_at", "updated_at", "published_at",
	}).AddRow(
		"form-123", "Test Form", "form_test", "Description", "1.0.0",
		"FORM_STATUS_DRAFT", false, "[]", "[]", "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	mock.ExpectQuery("SELECT .* FROM forms WHERE id =").
		WithArgs("form-123").
		WillReturnRows(rows)

	// Execute
	resp, err := service.GetForm(context.Background(), &pb.GetFormRequest{Id: "form-123"})

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.NotNil(t, resp.Form)
	assert.Equal(t, "form-123", resp.Form.Id)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormService_GetForm_NotFound(t *testing.T) {
	service, mock, cleanup := setupTestService(t)
	defer cleanup()

	// Mock expectations - no rows
	mock.ExpectQuery("SELECT .* FROM forms WHERE id =").
		WithArgs("non-existent").
		WillReturnError(sql.ErrNoRows)

	// Execute
	resp, err := service.GetForm(context.Background(), &pb.GetFormRequest{Id: "non-existent"})

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.Equal(t, "Form not found", resp.Message)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormService_ListForms(t *testing.T) {
	service, mock, cleanup := setupTestService(t)
	defer cleanup()

	// Mock count
	countRows := sqlmock.NewRows([]string{"COUNT(*)"}).AddRow(2)
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(countRows)

	// Mock select
	rows := sqlmock.NewRows([]string{
		"id", "name", "table_name", "description", "version", "status",
		"is_multi_step", "steps", "fields", "settings", "workflow",
		"created_by", "updated_by", "created_at", "updated_at", "published_at",
	}).AddRow(
		"form-1", "Form 1", "form_1", "Desc 1", "1.0.0",
		"FORM_STATUS_DRAFT", false, "[]", "[]", "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	mock.ExpectQuery("SELECT .* FROM forms").
		WillReturnRows(rows)

	// Execute
	resp, err := service.ListForms(context.Background(), &pb.ListFormsRequest{
		Page:     1,
		PageSize: 10,
	})

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.Len(t, resp.Forms, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormService_PublishForm(t *testing.T) {
	service, mock, cleanup := setupTestService(t)
	defer cleanup()

	// Mock get form
	formRows := sqlmock.NewRows([]string{
		"id", "name", "table_name", "description", "version", "status",
		"is_multi_step", "steps", "fields", "settings", "workflow",
		"created_by", "updated_by", "created_at", "updated_at", "published_at",
	}).AddRow(
		"form-123", "Test Form", "form_test", "Description", "1.0.0",
		"FORM_STATUS_DRAFT", false, "[]", `[{"name":"field1","type":"FIELD_TYPE_TEXT","required":true}]`, "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	mock.ExpectQuery("SELECT .* FROM forms WHERE id =").
		WithArgs("form-123").
		WillReturnRows(formRows)

	// Mock update status
	mock.ExpectExec("UPDATE forms SET status =").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Execute
	resp, err := service.PublishForm(context.Background(), &pb.PublishFormRequest{Id: "form-123"})

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormService_UpdateForm_PublishedForm(t *testing.T) {
	service, mock, cleanup := setupTestService(t)
	defer cleanup()

	// Mock get form - published
	formRows := sqlmock.NewRows([]string{
		"id", "name", "table_name", "description", "version", "status",
		"is_multi_step", "steps", "fields", "settings", "workflow",
		"created_by", "updated_by", "created_at", "updated_at", "published_at",
	}).AddRow(
		"form-123", "Test Form", "form_test", "Description", "1.0.0",
		"FORM_STATUS_PUBLISHED", false, "[]", "[]", "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	mock.ExpectQuery("SELECT .* FROM forms WHERE id =").
		WithArgs("form-123").
		WillReturnRows(formRows)

	// Execute
	resp, err := service.UpdateForm(context.Background(), &pb.UpdateFormRequest{
		Id:   "form-123",
		Name: "Updated Form",
	})

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Message, "Cannot update published form")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormService_DeleteForm(t *testing.T) {
	service, mock, cleanup := setupTestService(t)
	defer cleanup()

	// Mock get form
	formRows := sqlmock.NewRows([]string{
		"id", "name", "table_name", "description", "version", "status",
		"is_multi_step", "steps", "fields", "settings", "workflow",
		"created_by", "updated_by", "created_at", "updated_at", "published_at",
	}).AddRow(
		"form-123", "Test Form", "form_test", "Description", "1.0.0",
		"FORM_STATUS_DRAFT", false, "[]", "[]", "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	mock.ExpectQuery("SELECT .* FROM forms WHERE id =").
		WithArgs("form-123").
		WillReturnRows(formRows)

	// Mock delete
	mock.ExpectExec("DELETE FROM forms WHERE id =").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Execute
	resp, err := service.DeleteForm(context.Background(), &pb.DeleteFormRequest{Id: "form-123"})

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormService_PreviewFormSchema(t *testing.T) {
	service, mock, cleanup := setupTestService(t)
	defer cleanup()

	// Mock get form
	formRows := sqlmock.NewRows([]string{
		"id", "name", "table_name", "description", "version", "status",
		"is_multi_step", "steps", "fields", "settings", "workflow",
		"created_by", "updated_by", "created_at", "updated_at", "published_at",
	}).AddRow(
		"form-123", "Test Form", "form_test", "Description", "1.0.0",
		"FORM_STATUS_DRAFT", false, "[]", `[{"name":"field1","type":"FIELD_TYPE_TEXT","required":true,"max_length":100}]`, "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	mock.ExpectQuery("SELECT .* FROM forms WHERE id =").
		WithArgs("form-123").
		WillReturnRows(formRows)

	// Execute
	resp, err := service.PreviewFormSchema(context.Background(), &pb.GetFormRequest{Id: "form-123"})

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Success)
	assert.NotNil(t, resp.TableName)
	assert.Len(t, resp.Columns, 4) // id, created_at, updated_at, field1
	assert.NoError(t, mock.ExpectationsWereMet())
}
