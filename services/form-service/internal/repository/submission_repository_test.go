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

func TestSubmissionRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubmissionRepository(db)

	// Mock expectations
	mock.ExpectExec("INSERT INTO submissions").
		WithArgs(
			sqlmock.AnyArg(), // id
			"form-123",       // form_id
			"Test Form",      // form_name
			"SUBMISSION_STATUS_SUBMITTED", // status
			0,                // current_step
			sqlmock.AnyArg(), // data
			nil,              // workflow_state_id
			"user@test.com",  // submitted_by
			nil,              // assigned_to
			sqlmock.AnyArg(), // submitted_at
			sqlmock.AnyArg(), // updated_at
			nil,              // completed_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Create test submission
	submission := &pb.Submission{
		Id:          "sub-123",
		FormId:      "form-123",
		FormName:    "Test Form",
		Status:      pb.SubmissionStatus_SUBMISSION_STATUS_SUBMITTED,
		CurrentStep: 0,
		Data:        map[string]string{"field1": "value1"},
		SubmittedBy: "user@test.com",
		SubmittedAt: time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}

	// Execute
	err = repo.Create(context.Background(), submission)

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSubmissionRepository_GetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubmissionRepository(db)

	// Mock rows
	rows := sqlmock.NewRows([]string{
		"id", "form_id", "form_name", "status", "current_step", "data",
		"workflow_state_id", "submitted_by", "assigned_to",
		"submitted_at", "updated_at", "completed_at",
	}).AddRow(
		"sub-123", "form-123", "Test Form",
		"SUBMISSION_STATUS_SUBMITTED", 0, `{"field1":"value1"}`,
		nil, "user@test.com", nil,
		time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	// Mock expectations
	mock.ExpectQuery("SELECT .* FROM submissions WHERE id =").
		WithArgs("sub-123").
		WillReturnRows(rows)

	// Execute
	submission, err := repo.GetByID(context.Background(), "sub-123")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, submission)
	assert.Equal(t, "sub-123", submission.Id)
	assert.Equal(t, "form-123", submission.FormId)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSubmissionRepository_List(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubmissionRepository(db)

	// Mock count
	countRows := sqlmock.NewRows([]string{"COUNT(*)"}).AddRow(3)
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(countRows)

	// Mock select
	rows := sqlmock.NewRows([]string{
		"id", "form_id", "form_name", "status", "current_step", "data",
		"workflow_state_id", "submitted_by", "assigned_to",
		"submitted_at", "updated_at", "completed_at",
	}).AddRow(
		"sub-1", "form-123", "Test Form",
		"SUBMISSION_STATUS_SUBMITTED", 0, `{"field1":"value1"}`,
		nil, "user1@test.com", nil,
		time.Now().Unix(), time.Now().Unix(), float64(0),
	).AddRow(
		"sub-2", "form-123", "Test Form",
		"SUBMISSION_STATUS_APPROVED", 0, `{"field1":"value2"}`,
		nil, "user2@test.com", nil,
		time.Now().Unix(), time.Now().Unix(), float64(0),
	)

	mock.ExpectQuery("SELECT .* FROM submissions").
		WillReturnRows(rows)

	// Execute
	req := &pb.ListSubmissionsRequest{
		Page:     1,
		PageSize: 10,
		FormId:   "form-123",
	}

	submissions, total, err := repo.List(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, int32(3), total)
	assert.Len(t, submissions, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSubmissionRepository_GetStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubmissionRepository(db)

	// Mock rows
	rows := sqlmock.NewRows([]string{
		"total", "draft", "submitted", "in_review", "approved", "rejected", "completed",
	}).AddRow(100, 10, 30, 20, 25, 10, 5)

	// Mock expectations
	mock.ExpectQuery("SELECT.*FROM submissions").
		WithArgs("form-123").
		WillReturnRows(rows)

	// Execute
	stats, err := repo.GetStats(context.Background(), "form-123", 0, 0)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, int32(100), stats.Total)
	assert.Equal(t, int32(10), stats.Draft)
	assert.Equal(t, int32(30), stats.Submitted)
	assert.Equal(t, int32(25), stats.Approved)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSubmissionRepository_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubmissionRepository(db)

	// Mock expectations
	mock.ExpectExec("UPDATE submissions SET").
		WithArgs(
			"sub-123",        // id
			"SUBMISSION_STATUS_APPROVED", // status
			0,                // current_step
			sqlmock.AnyArg(), // data
			nil,              // workflow_state_id
			nil,              // assigned_to
			sqlmock.AnyArg(), // updated_at
			sqlmock.AnyArg(), // completed_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Create test submission
	submission := &pb.Submission{
		Id:     "sub-123",
		Status: pb.SubmissionStatus_SUBMISSION_STATUS_APPROVED,
		Data:   map[string]string{"field1": "updated"},
		UpdatedAt: time.Now().Unix(),
	}

	// Execute
	err = repo.Update(context.Background(), submission)

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSubmissionRepository_Delete(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubmissionRepository(db)

	// Mock expectations
	mock.ExpectExec("DELETE FROM submissions WHERE id =").
		WithArgs("sub-123").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Execute
	err = repo.Delete(context.Background(), "sub-123")

	// Assert
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
