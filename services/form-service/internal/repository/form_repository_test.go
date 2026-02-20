package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/remake/shared/pb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewFormRepository(db)

	// Mock expectations
	mock.ExpectExec("INSERT INTO forms").
		WithArgs(
			sqlmock.AnyArg(), // id
			"Test Form",      // name
			"form_test",      // table_name
			"Description",    // description
			"1.0.0",          // version
			"FORM_STATUS_DRAFT", // status
			false,            // is_multi_step
			sqlmock.AnyArg(), // steps
			sqlmock.AnyArg(), // fields
			sqlmock.AnyArg(), // settings
			sqlmock.AnyArg(), // workflow
			"system",         // created_by
			"system",         // updated_by
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Create test form
	form := &pb.Form{
		Id:          "test-123",
		Name:        "Test Form",
		TableName:   "form_test",
		Description: "Description",
		Version:     "1.0.0",
		Status:      pb.FormStatus_FORM_STATUS_DRAFT,
		IsMultiStep: false,
		Steps:       []*pb.FormStep{},
		Fields:      []*pb.Field{},
		Settings:    map[string]string{},
		Workflow:    &pb.WorkflowConfig{},
		CreatedBy:   "system",
		UpdatedBy:   "system",
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}

	// Execute
	err = repo.Create(context.Background(), form)

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormRepository_GetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewFormRepository(db)

	// Mock rows
	rows := sqlmock.NewRows([]string{
		"id", "name", "table_name", "description", "version", "status",
		"is_multi_step", "steps", "fields", "settings", "workflow",
		"created_by", "updated_by", "created_at", "updated_at", "published_at",
	}).AddRow(
		"test-123", "Test Form", "form_test", "Description", "1.0.0",
		"FORM_STATUS_DRAFT", false, "[]", "[]", "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	// Mock expectations
	mock.ExpectQuery("SELECT .* FROM forms WHERE id =").
		WithArgs("test-123").
		WillReturnRows(rows)

	// Execute
	form, err := repo.GetByID(context.Background(), "test-123")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, form)
	assert.Equal(t, "test-123", form.Id)
	assert.Equal(t, "Test Form", form.Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormRepository_GetByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewFormRepository(db)

	// Mock expectations - no rows
	mock.ExpectQuery("SELECT .* FROM forms WHERE id =").
		WithArgs("non-existent").
		WillReturnError(sql.ErrNoRows)

	// Execute
	form, err := repo.GetByID(context.Background(), "non-existent")

	// Assert
	assert.Nil(t, form)
	assert.NoError(t, err) // Returns nil, nil for not found
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormRepository_List(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewFormRepository(db)

	// Mock count
	countRows := sqlmock.NewRows([]string{"COUNT(*)"}).AddRow(2)
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(countRows)

	// Mock select
	rows := sqlmock.NewRows([]string{
		"id", "name", "table_name", "description", "version", "status",
		"is_multi_step", "steps", "fields", "settings", "workflow",
		"created_by", "updated_by", "created_at", "updated_at", "published_at",
	}).AddRow(
		"test-1", "Form 1", "form_1", "Desc 1", "1.0.0",
		"FORM_STATUS_DRAFT", false, "[]", "[]", "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	).AddRow(
		"test-2", "Form 2", "form_2", "Desc 2", "1.0.0",
		"FORM_STATUS_PUBLISHED", false, "[]", "[]", "{}", "{}",
		"system", "system", time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	mock.ExpectQuery("SELECT .* FROM forms").
		WillReturnRows(rows)

	// Execute
	forms, total, err := repo.List(context.Background(), 1, 10, "", pb.FormStatus_FORM_STATUS_UNSPECIFIED)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, int32(2), total)
	assert.Len(t, forms, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormRepository_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewFormRepository(db)

	// Mock expectations
	mock.ExpectExec("UPDATE forms SET").
		WithArgs(
			"test-123",       // id
			"Updated Form",   // name
			"form_test",      // table_name
			"Updated Desc",   // description
			"1.0.1",          // version
			"FORM_STATUS_DRAFT", // status
			false,            // is_multi_step
			sqlmock.AnyArg(), // steps
			sqlmock.AnyArg(), // fields
			sqlmock.AnyArg(), // settings
			sqlmock.AnyArg(), // workflow
			"system",         // updated_by
			sqlmock.AnyArg(), // updated_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Create test form
	form := &pb.Form{
		Id:          "test-123",
		Name:        "Updated Form",
		TableName:   "form_test",
		Description: "Updated Desc",
		Version:     "1.0.1",
		Status:      pb.FormStatus_FORM_STATUS_DRAFT,
		IsMultiStep: false,
		UpdatedBy:   "system",
		UpdatedAt:   time.Now().Unix(),
	}

	// Execute
	err = repo.Update(context.Background(), form)

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormRepository_Delete(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewFormRepository(db)

	// Mock expectations
	mock.ExpectExec("DELETE FROM forms WHERE id =").
		WithArgs("test-123").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Execute
	err = repo.Delete(context.Background(), "test-123")

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormRepository_UpdateStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewFormRepository(db)

	// Mock expectations
	mock.ExpectExec("UPDATE forms SET status =").
		WithArgs("test-123", "FORM_STATUS_PUBLISHED", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Execute
	err = repo.UpdateStatus(context.Background(), "test-123", pb.FormStatus_FORM_STATUS_PUBLISHED)

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFormRepository_GetTableName(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewFormRepository(db)

	// Mock rows
	rows := sqlmock.NewRows([]string{"table_name"}).AddRow("form_test")

	// Mock expectations
	mock.ExpectQuery("SELECT table_name FROM forms").
		WithArgs("test-123").
		WillReturnRows(rows)

	// Execute
	tableName, err := repo.GetTableName(context.Background(), "test-123")

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, "form_test", tableName)
	assert.NoError(t, mock.ExpectationsWereMet())
}
