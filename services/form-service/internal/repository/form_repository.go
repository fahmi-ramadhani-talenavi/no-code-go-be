package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/remake/shared/pb"
)

// FormRepository handles form data persistence
type FormRepository struct {
	db *sql.DB
}

// NewFormRepository creates a new form repository
func NewFormRepository(db *sql.DB) *FormRepository {
	return &FormRepository{db: db}
}

// Create inserts a new form into the database
func (r *FormRepository) Create(ctx context.Context, form *pb.Form) error {
	stepsJSON, err := json.Marshal(form.Steps)
	if err != nil {
		return fmt.Errorf("failed to marshal steps: %w", err)
	}

	fieldsJSON, err := json.Marshal(form.Fields)
	if err != nil {
		return fmt.Errorf("failed to marshal fields: %w", err)
	}

	settingsJSON, err := json.Marshal(form.Settings)
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	workflowJSON, err := json.Marshal(form.Workflow)
	if err != nil {
		return fmt.Errorf("failed to marshal workflow: %w", err)
	}

	query := `
		INSERT INTO forms (
			id, name, table_name, description, version, status, is_multi_step,
			steps, fields, settings, workflow, created_by, updated_by,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	_, err = r.db.ExecContext(ctx, query,
		form.Id,
		form.Name,
		form.TableName,
		form.Description,
		form.Version,
		form.Status.String(),
		form.IsMultiStep,
		stepsJSON,
		fieldsJSON,
		settingsJSON,
		workflowJSON,
		form.CreatedBy,
		form.UpdatedBy,
		time.Unix(form.CreatedAt, 0),
		time.Unix(form.UpdatedAt, 0),
	)

	if err != nil {
		return fmt.Errorf("failed to insert form: %w", err)
	}

	return nil
}

// GetByID retrieves a form by its ID
func (r *FormRepository) GetByID(ctx context.Context, id string) (*pb.Form, error) {
	query := `
		SELECT id, name, table_name, description, version, status, is_multi_step,
		       steps, fields, settings, workflow, created_by, updated_by,
		       EXTRACT(EPOCH FROM created_at), EXTRACT(EPOCH FROM updated_at),
		       EXTRACT(EPOCH FROM published_at)
		FROM forms
		WHERE id = $1
	`

	form := &pb.Form{}
	var stepsJSON, fieldsJSON, settingsJSON, workflowJSON []byte
	var createdAt, updatedAt float64
	var publishedAt float64

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&form.Id,
		&form.Name,
		&form.TableName,
		&form.Description,
		&form.Version,
		&form.Status,
		&form.IsMultiStep,
		&stepsJSON,
		&fieldsJSON,
		&settingsJSON,
		&workflowJSON,
		&form.CreatedBy,
		&form.UpdatedBy,
		&createdAt,
		&updatedAt,
		&publishedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get form: %w", err)
	}

	if err := json.Unmarshal(stepsJSON, &form.Steps); err != nil {
		return nil, fmt.Errorf("failed to unmarshal steps: %w", err)
	}
	if err := json.Unmarshal(fieldsJSON, &form.Fields); err != nil {
		return nil, fmt.Errorf("failed to unmarshal fields: %w", err)
	}
	if err := json.Unmarshal(settingsJSON, &form.Settings); err != nil {
		return nil, fmt.Errorf("failed to unmarshal settings: %w", err)
	}
	if err := json.Unmarshal(workflowJSON, &form.Workflow); err != nil {
		return nil, fmt.Errorf("failed to unmarshal workflow: %w", err)
	}

	form.CreatedAt = int64(createdAt)
	form.UpdatedAt = int64(updatedAt)
	if publishedAt > 0 {
		form.PublishedAt = int64(publishedAt)
	}

	return form, nil
}

// Update modifies an existing form
func (r *FormRepository) Update(ctx context.Context, form *pb.Form) error {
	stepsJSON, err := json.Marshal(form.Steps)
	if err != nil {
		return fmt.Errorf("failed to marshal steps: %w", err)
	}

	fieldsJSON, err := json.Marshal(form.Fields)
	if err != nil {
		return fmt.Errorf("failed to marshal fields: %w", err)
	}

	settingsJSON, err := json.Marshal(form.Settings)
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	workflowJSON, err := json.Marshal(form.Workflow)
	if err != nil {
		return fmt.Errorf("failed to marshal workflow: %w", err)
	}

	query := `
		UPDATE forms SET
			name = $2, table_name = $3, description = $4, version = $5,
			status = $6, is_multi_step = $7, steps = $8, fields = $9,
			settings = $10, workflow = $11, updated_by = $12, updated_at = $13
		WHERE id = $1
	`

	_, err = r.db.ExecContext(ctx, query,
		form.Id,
		form.Name,
		form.TableName,
		form.Description,
		form.Version,
		form.Status.String(),
		form.IsMultiStep,
		stepsJSON,
		fieldsJSON,
		settingsJSON,
		workflowJSON,
		form.UpdatedBy,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to update form: %w", err)
	}

	return nil
}

// Delete removes a form from the database
func (r *FormRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM forms WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete form: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("form not found")
	}

	return nil
}

// List retrieves forms with pagination and filtering
func (r *FormRepository) List(ctx context.Context, page, pageSize int32, search string, status pb.FormStatus) ([]*pb.Form, int32, error) {
	baseQuery := `
		SELECT id, name, table_name, description, version, status, is_multi_step,
		       steps, fields, settings, workflow, created_by, updated_by,
		       EXTRACT(EPOCH FROM created_at), EXTRACT(EPOCH FROM updated_at),
		       EXTRACT(EPOCH FROM published_at)
		FROM forms
	`

	countQuery := `SELECT COUNT(*) FROM forms`

	var args []interface{}
	whereClause := ""
	argCount := 1

	if search != "" {
		whereClause += fmt.Sprintf(" WHERE name ILIKE $%d OR description ILIKE $%d", argCount, argCount)
		args = append(args, "%"+search+"%")
		argCount++
	}

	if status != pb.FormStatus_FORM_STATUS_UNSPECIFIED {
		if whereClause != "" {
			whereClause += fmt.Sprintf(" AND status = $%d", argCount)
		} else {
			whereClause += fmt.Sprintf(" WHERE status = $%d", argCount)
		}
		args = append(args, status.String())
		argCount++
	}

	// Get total count
	var total int32
	err := r.db.QueryRowContext(ctx, countQuery+whereClause, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count forms: %w", err)
	}

	// Add pagination
	offset := (page - 1) * pageSize
	query := baseQuery + whereClause + fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list forms: %w", err)
	}
	defer rows.Close()

	forms := make([]*pb.Form, 0)
	for rows.Next() {
		form := &pb.Form{}
		var stepsJSON, fieldsJSON, settingsJSON, workflowJSON []byte
		var createdAt, updatedAt, publishedAt float64

		err := rows.Scan(
			&form.Id,
			&form.Name,
			&form.TableName,
			&form.Description,
			&form.Version,
			&form.Status,
			&form.IsMultiStep,
			&stepsJSON,
			&fieldsJSON,
			&settingsJSON,
			&workflowJSON,
			&form.CreatedBy,
			&form.UpdatedBy,
			&createdAt,
			&updatedAt,
			&publishedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan form: %w", err)
		}

		if err := json.Unmarshal(stepsJSON, &form.Steps); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal steps: %w", err)
		}
		if err := json.Unmarshal(fieldsJSON, &form.Fields); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal fields: %w", err)
		}
		if err := json.Unmarshal(settingsJSON, &form.Settings); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal settings: %w", err)
		}
		if err := json.Unmarshal(workflowJSON, &form.Workflow); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal workflow: %w", err)
		}

		form.CreatedAt = int64(createdAt)
		form.UpdatedAt = int64(updatedAt)
		if publishedAt > 0 {
			form.PublishedAt = int64(publishedAt)
		}

		forms = append(forms, form)
	}

	return forms, total, nil
}

// UpdateStatus updates the status of a form
func (r *FormRepository) UpdateStatus(ctx context.Context, id string, status pb.FormStatus) error {
	query := `UPDATE forms SET status = $2, updated_at = $3`
	args := []interface{}{id, status.String(), time.Now()}

	if status == pb.FormStatus_FORM_STATUS_PUBLISHED {
		query = `UPDATE forms SET status = $2, published_at = $3, updated_at = $4 WHERE id = $1`
		args = []interface{}{id, status.String(), time.Now(), time.Now()}
	} else if status == pb.FormStatus_FORM_STATUS_ARCHIVED {
		query = `UPDATE forms SET status = $2, updated_at = $3 WHERE id = $1`
		args = []interface{}{id, status.String(), time.Now()}
	}

	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update form status: %w", err)
	}

	return nil
}

// GetTableName retrieves the table name for a form
func (r *FormRepository) GetTableName(ctx context.Context, id string) (string, error) {
	query := `SELECT table_name FROM forms WHERE id = $1`

	var tableName string
	err := r.db.QueryRowContext(ctx, query, id).Scan(&tableName)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("form not found")
	}
	if err != nil {
		return "", fmt.Errorf("failed to get table name: %w", err)
	}

	return tableName, nil
}
