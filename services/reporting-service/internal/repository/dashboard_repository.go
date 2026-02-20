package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/remake/shared/pb"
)

// DashboardRepository handles dashboard data persistence
type DashboardRepository struct {
	db *sql.DB
}

// NewDashboardRepository creates a new dashboard repository
func NewDashboardRepository(db *sql.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

// Create inserts a new dashboard into the database
func (r *DashboardRepository) Create(ctx context.Context, dashboard *pb.Dashboard) error {
	widgetsJSON, err := json.Marshal(dashboard.Widgets)
	if err != nil {
		return fmt.Errorf("failed to marshal widgets: %w", err)
	}

	query := `
		INSERT INTO dashboards (
			id, name, description, widgets, created_by,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err = r.db.ExecContext(ctx, query,
		dashboard.Id,
		dashboard.Name,
		dashboard.Description,
		widgetsJSON,
		dashboard.CreatedBy,
		time.Unix(dashboard.CreatedAt, 0),
		time.Unix(dashboard.UpdatedAt, 0),
	)

	if err != nil {
		return fmt.Errorf("failed to insert dashboard: %w", err)
	}

	return nil
}

// GetByID retrieves a dashboard by its ID
func (r *DashboardRepository) GetByID(ctx context.Context, id string) (*pb.Dashboard, error) {
	query := `
		SELECT id, name, description, widgets, created_by,
		       EXTRACT(EPOCH FROM created_at), EXTRACT(EPOCH FROM updated_at)
		FROM dashboards
		WHERE id = $1
	`

	dashboard := &pb.Dashboard{}
	var widgetsJSON []byte
	var createdAt, updatedAt float64

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&dashboard.Id,
		&dashboard.Name,
		&dashboard.Description,
		&widgetsJSON,
		&dashboard.CreatedBy,
		&createdAt,
		&updatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboard: %w", err)
	}

	if err := json.Unmarshal(widgetsJSON, &dashboard.Widgets); err != nil {
		return nil, fmt.Errorf("failed to unmarshal widgets: %w", err)
	}

	dashboard.CreatedAt = int64(createdAt)
	dashboard.UpdatedAt = int64(updatedAt)

	return dashboard, nil
}

// Update modifies an existing dashboard
func (r *DashboardRepository) Update(ctx context.Context, dashboard *pb.Dashboard) error {
	widgetsJSON, err := json.Marshal(dashboard.Widgets)
	if err != nil {
		return fmt.Errorf("failed to marshal widgets: %w", err)
	}

	query := `
		UPDATE dashboards SET
			name = $2, description = $3, widgets = $4, updated_at = $5
		WHERE id = $1
	`

	_, err = r.db.ExecContext(ctx, query,
		dashboard.Id,
		dashboard.Name,
		dashboard.Description,
		widgetsJSON,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to update dashboard: %w", err)
	}

	return nil
}

// Delete removes a dashboard from the database
func (r *DashboardRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM dashboards WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete dashboard: %w", err)
	}

	return nil
}
