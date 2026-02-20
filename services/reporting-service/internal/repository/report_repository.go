package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/remake/shared/pb"
)

// ReportRepository handles report data persistence
type ReportRepository struct {
	db *sql.DB
}

// NewReportRepository creates a new report repository
func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

// Create inserts a new report into the database
func (r *ReportRepository) Create(ctx context.Context, report *pb.Report) error {
	configJSON, err := json.Marshal(report.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	scheduleJSON, err := json.Marshal(report.Schedule)
	if err != nil {
		return fmt.Errorf("failed to marshal schedule: %w", err)
	}

	formIDsJSON, err := json.Marshal(report.FormIds)
	if err != nil {
		return fmt.Errorf("failed to marshal form_ids: %w", err)
	}

	query := `
		INSERT INTO reports (
			id, name, description, type, form_id, form_ids, config, schedule,
			is_active, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, err = r.db.ExecContext(ctx, query,
		report.Id,
		report.Name,
		report.Description,
		report.Type.String(),
		report.FormId,
		formIDsJSON,
		configJSON,
		scheduleJSON,
		report.IsActive,
		report.CreatedBy,
		time.Unix(report.CreatedAt, 0),
		time.Unix(report.UpdatedAt, 0),
	)

	if err != nil {
		return fmt.Errorf("failed to insert report: %w", err)
	}

	return nil
}

// GetByID retrieves a report by its ID
func (r *ReportRepository) GetByID(ctx context.Context, id string) (*pb.Report, error) {
	query := `
		SELECT id, name, description, type, form_id, form_ids, config, schedule,
		       is_active, created_by,
		       EXTRACT(EPOCH FROM created_at), EXTRACT(EPOCH FROM updated_at)
		FROM reports
		WHERE id = $1
	`

	report := &pb.Report{}
	var configJSON, scheduleJSON, formIDsJSON []byte
	var createdAt, updatedAt float64

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&report.Id,
		&report.Name,
		&report.Description,
		&report.Type,
		&report.FormId,
		&formIDsJSON,
		&configJSON,
		&scheduleJSON,
		&report.IsActive,
		&report.CreatedBy,
		&createdAt,
		&updatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get report: %w", err)
	}

	if err := json.Unmarshal(configJSON, &report.Config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	if err := json.Unmarshal(scheduleJSON, &report.Schedule); err != nil {
		return nil, fmt.Errorf("failed to unmarshal schedule: %w", err)
	}
	if err := json.Unmarshal(formIDsJSON, &report.FormIds); err != nil {
		return nil, fmt.Errorf("failed to unmarshal form_ids: %w", err)
	}

	report.CreatedAt = int64(createdAt)
	report.UpdatedAt = int64(updatedAt)

	return report, nil
}

// Update modifies an existing report
func (r *ReportRepository) Update(ctx context.Context, report *pb.Report) error {
	configJSON, err := json.Marshal(report.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	scheduleJSON, err := json.Marshal(report.Schedule)
	if err != nil {
		return fmt.Errorf("failed to marshal schedule: %w", err)
	}

	formIDsJSON, err := json.Marshal(report.FormIds)
	if err != nil {
		return fmt.Errorf("failed to marshal form_ids: %w", err)
	}

	query := `
		UPDATE reports SET
			name = $2, description = $3, type = $4, config = $5,
			schedule = $6, is_active = $7, updated_at = $8
		WHERE id = $1
	`

	_, err = r.db.ExecContext(ctx, query,
		report.Id,
		report.Name,
		report.Description,
		report.Type.String(),
		configJSON,
		scheduleJSON,
		report.IsActive,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to update report: %w", err)
	}

	return nil
}

// Delete removes a report from the database
func (r *ReportRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM reports WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete report: %w", err)
	}

	return nil
}

// List retrieves reports with pagination and filtering
func (r *ReportRepository) List(ctx context.Context, page, pageSize int32, search string, activeOnly bool) ([]*pb.Report, int32, error) {
	baseQuery := `
		SELECT id, name, description, type, form_id, form_ids, config, schedule,
		       is_active, created_by,
		       EXTRACT(EPOCH FROM created_at), EXTRACT(EPOCH FROM updated_at)
		FROM reports
	`

	countQuery := `SELECT COUNT(*) FROM reports`

	var args []interface{}
	whereClause := ""
	argCount := 1

	if search != "" {
		whereClause += fmt.Sprintf(" WHERE name ILIKE $%d OR description ILIKE $%d", argCount, argCount)
		args = append(args, "%"+search+"%")
		argCount++
	}

	if activeOnly {
		if whereClause != "" {
			whereClause += fmt.Sprintf(" AND is_active = $%d", argCount)
		} else {
			whereClause += fmt.Sprintf(" WHERE is_active = $%d", argCount)
		}
		args = append(args, true)
		argCount++
	}

	// Get total count
	var total int32
	err := r.db.QueryRowContext(ctx, countQuery+whereClause, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count reports: %w", err)
	}

	// Add pagination
	offset := (page - 1) * pageSize
	query := baseQuery + whereClause + fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list reports: %w", err)
	}
	defer rows.Close()

	reports := make([]*pb.Report, 0)
	for rows.Next() {
		report := &pb.Report{}
		var configJSON, scheduleJSON, formIDsJSON []byte
		var createdAt, updatedAt float64

		err := rows.Scan(
			&report.Id,
			&report.Name,
			&report.Description,
			&report.Type,
			&report.FormId,
			&formIDsJSON,
			&configJSON,
			&scheduleJSON,
			&report.IsActive,
			&report.CreatedBy,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan report: %w", err)
		}

		if err := json.Unmarshal(configJSON, &report.Config); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal config: %w", err)
		}
		if err := json.Unmarshal(scheduleJSON, &report.Schedule); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal schedule: %w", err)
		}
		if err := json.Unmarshal(formIDsJSON, &report.FormIds); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal form_ids: %w", err)
		}

		report.CreatedAt = int64(createdAt)
		report.UpdatedAt = int64(updatedAt)

		reports = append(reports, report)
	}

	return reports, total, nil
}
