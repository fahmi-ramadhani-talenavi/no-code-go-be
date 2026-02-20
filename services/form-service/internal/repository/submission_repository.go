package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/remake/shared/pb"
)

// SubmissionRepository handles submission data persistence
type SubmissionRepository struct {
	db *sql.DB
}

// NewSubmissionRepository creates a new submission repository
func NewSubmissionRepository(db *sql.DB) *SubmissionRepository {
	return &SubmissionRepository{db: db}
}

// Create inserts a new submission into the database
func (r *SubmissionRepository) Create(ctx context.Context, submission *pb.Submission) error {
	dataJSON, err := json.Marshal(submission.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	query := `
		INSERT INTO submissions (
			id, form_id, form_name, status, current_step, data,
			workflow_state_id, submitted_by, assigned_to,
			submitted_at, updated_at, completed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	var submittedAt, completedAt sql.NullTime
	if submission.SubmittedAt > 0 {
		submittedAt = sql.NullTime{Time: time.Unix(submission.SubmittedAt, 0), Valid: true}
	}
	if submission.CompletedAt > 0 {
		completedAt = sql.NullTime{Time: time.Unix(submission.CompletedAt, 0), Valid: true}
	}

	_, err = r.db.ExecContext(ctx, query,
		submission.Id,
		submission.FormId,
		submission.FormName,
		submission.Status.String(),
		submission.CurrentStep,
		dataJSON,
		submission.WorkflowStateId,
		submission.SubmittedBy,
		submission.AssignedTo,
		submittedAt,
		time.Unix(submission.UpdatedAt, 0),
		completedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert submission: %w", err)
	}

	return nil
}

// GetByID retrieves a submission by its ID
func (r *SubmissionRepository) GetByID(ctx context.Context, id string) (*pb.Submission, error) {
	query := `
		SELECT id, form_id, form_name, status, current_step, data,
		       workflow_state_id, submitted_by, assigned_to,
		       EXTRACT(EPOCH FROM submitted_at), EXTRACT(EPOCH FROM updated_at),
		       EXTRACT(EPOCH FROM completed_at)
		FROM submissions
		WHERE id = $1
	`

	submission := &pb.Submission{}
	var dataJSON []byte
	var submittedAt, completedAt sql.NullFloat64
	var updatedAt float64

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&submission.Id,
		&submission.FormId,
		&submission.FormName,
		&submission.Status,
		&submission.CurrentStep,
		&dataJSON,
		&submission.WorkflowStateId,
		&submission.SubmittedBy,
		&submission.AssignedTo,
		&submittedAt,
		&updatedAt,
		&completedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get submission: %w", err)
	}

	if err := json.Unmarshal(dataJSON, &submission.Data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	if submittedAt.Valid {
		submission.SubmittedAt = int64(submittedAt.Float64)
	}
	submission.UpdatedAt = int64(updatedAt)
	if completedAt.Valid {
		submission.CompletedAt = int64(completedAt.Float64)
	}

	return submission, nil
}

// Update modifies an existing submission
func (r *SubmissionRepository) Update(ctx context.Context, submission *pb.Submission) error {
	dataJSON, err := json.Marshal(submission.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	query := `
		UPDATE submissions SET
			status = $2, current_step = $3, data = $4,
			workflow_state_id = $5, assigned_to = $6, updated_at = $7,
			completed_at = $8
		WHERE id = $1
	`

	var completedAt sql.NullTime
	if submission.CompletedAt > 0 {
		completedAt = sql.NullTime{Time: time.Unix(submission.CompletedAt, 0), Valid: true}
	}

	_, err = r.db.ExecContext(ctx, query,
		submission.Id,
		submission.Status.String(),
		submission.CurrentStep,
		dataJSON,
		submission.WorkflowStateId,
		submission.AssignedTo,
		time.Unix(submission.UpdatedAt, 0),
		completedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update submission: %w", err)
	}

	return nil
}

// Delete removes a submission from the database
func (r *SubmissionRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM submissions WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete submission: %w", err)
	}

	return nil
}

// List retrieves submissions with pagination and filtering
func (r *SubmissionRepository) List(ctx context.Context, req *pb.ListSubmissionsRequest) ([]*pb.Submission, int32, error) {
	baseQuery := `
		SELECT id, form_id, form_name, status, current_step, data,
		       workflow_state_id, submitted_by, assigned_to,
		       EXTRACT(EPOCH FROM submitted_at), EXTRACT(EPOCH FROM updated_at),
		       EXTRACT(EPOCH FROM completed_at)
		FROM submissions
	`

	countQuery := `SELECT COUNT(*) FROM submissions`

	var args []interface{}
	whereClause := ""
	argCount := 1

	if req.FormId != "" {
		whereClause += fmt.Sprintf(" WHERE form_id = $%d", argCount)
		args = append(args, req.FormId)
		argCount++
	}

	if req.Status != pb.SubmissionStatus_SUBMISSION_STATUS_UNSPECIFIED {
		if whereClause != "" {
			whereClause += fmt.Sprintf(" AND status = $%d", argCount)
		} else {
			whereClause += fmt.Sprintf(" WHERE status = $%d", argCount)
		}
		args = append(args, req.Status.String())
		argCount++
	}

	if req.SubmittedBy != "" {
		if whereClause != "" {
			whereClause += fmt.Sprintf(" AND submitted_by = $%d", argCount)
		} else {
			whereClause += fmt.Sprintf(" WHERE submitted_by = $%d", argCount)
		}
		args = append(args, req.SubmittedBy)
		argCount++
	}

	// Get total count
	var total int32
	err := r.db.QueryRowContext(ctx, countQuery+whereClause, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count submissions: %w", err)
	}

	// Add pagination
	offset := (req.Page - 1) * req.PageSize
	query := baseQuery + whereClause + fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, req.PageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list submissions: %w", err)
	}
	defer rows.Close()

	submissions := make([]*pb.Submission, 0)
	for rows.Next() {
		submission := &pb.Submission{}
		var dataJSON []byte
		var submittedAt, completedAt sql.NullFloat64
		var updatedAt float64

		err := rows.Scan(
			&submission.Id,
			&submission.FormId,
			&submission.FormName,
			&submission.Status,
			&submission.CurrentStep,
			&dataJSON,
			&submission.WorkflowStateId,
			&submission.SubmittedBy,
			&submission.AssignedTo,
			&submittedAt,
			&updatedAt,
			&completedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan submission: %w", err)
		}

		if err := json.Unmarshal(dataJSON, &submission.Data); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal data: %w", err)
		}

		if submittedAt.Valid {
			submission.SubmittedAt = int64(submittedAt.Float64)
		}
		submission.UpdatedAt = int64(updatedAt)
		if completedAt.Valid {
			submission.CompletedAt = int64(completedAt.Float64)
		}

		submissions = append(submissions, submission)
	}

	return submissions, total, nil
}

// GetStats retrieves submission statistics for a form
func (r *SubmissionRepository) GetStats(ctx context.Context, formID string, startDate, endDate int64) (*pb.SubmissionStats, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE status = 'SUBMISSION_STATUS_DRAFT') as draft,
			COUNT(*) FILTER (WHERE status = 'SUBMISSION_STATUS_SUBMITTED') as submitted,
			COUNT(*) FILTER (WHERE status = 'SUBMISSION_STATUS_IN_REVIEW') as in_review,
			COUNT(*) FILTER (WHERE status = 'SUBMISSION_STATUS_APPROVED') as approved,
			COUNT(*) FILTER (WHERE status = 'SUBMISSION_STATUS_REJECTED') as rejected,
			COUNT(*) FILTER (WHERE status = 'SUBMISSION_STATUS_COMPLETED') as completed
		FROM submissions
		WHERE form_id = $1
	`

	args := []interface{}{formID}

	if startDate > 0 {
		query += " AND submitted_at >= $2"
		args = append(args, time.Unix(startDate, 0))
	}
	if endDate > 0 {
		query += " AND submitted_at <= $3"
		args = append(args, time.Unix(endDate, 0))
	}

	stats := &pb.SubmissionStats{}
	var draft, submitted, inReview, approved, rejected, completed int32

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&stats.Total,
		&draft,
		&submitted,
		&inReview,
		&approved,
		&rejected,
		&completed,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	stats.Draft = draft
	stats.Submitted = submitted
	stats.InReview = inReview
	stats.Approved = approved
	stats.Rejected = rejected
	stats.Completed = completed

	return stats, nil
}
