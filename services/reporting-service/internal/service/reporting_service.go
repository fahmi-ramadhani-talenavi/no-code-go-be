package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/remake/services/reporting-service/internal/repository"
	"github.com/remake/shared/database"
	"github.com/remake/shared/pb"
	"github.com/sirupsen/logrus"
)

// ReportingService handles reporting business logic
type ReportingService struct {
	pb.UnimplementedReportingServiceServer
	reportRepo    *repository.ReportRepository
	dashboardRepo *repository.DashboardRepository
	db            *database.Database
	driver        string
	logger        *logrus.Logger
}

// NewReportingService creates a new reporting service
func NewReportingService(reportRepo *repository.ReportRepository, dashboardRepo *repository.DashboardRepository, db *database.Database, driver string, logger *logrus.Logger) *ReportingService {
	return &ReportingService{
		reportRepo:    reportRepo,
		dashboardRepo: dashboardRepo,
		db:            db,
		driver:        driver,
		logger:        logger,
	}
}

// CreateReport creates a new report
func (s *ReportingService) CreateReport(ctx context.Context, req *pb.CreateReportRequest) (*pb.ReportResponse, error) {
	reportID := uuid.New().String()
	now := time.Now().Unix()

	report := &pb.Report{
		Id:          reportID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		FormId:      req.FormId,
		FormIds:     req.FormIds,
		Config:      req.Config,
		Schedule:    req.Schedule,
		IsActive:    true,
		CreatedBy:   "system",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.reportRepo.Create(ctx, report); err != nil {
		s.logger.WithError(err).Error("failed to create report")
		return &pb.ReportResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to create report: %v", err),
		}, nil
	}

	s.logger.WithField("report_id", reportID).Info("report created successfully")

	return &pb.ReportResponse{
		Success: true,
		Message: "Report created successfully",
		Report:  report,
	}, nil
}

// GetReport retrieves a report by ID
func (s *ReportingService) GetReport(ctx context.Context, req *pb.GetReportRequest) (*pb.ReportResponse, error) {
	report, err := s.reportRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("report_id", req.Id).Error("failed to get report")
		return &pb.ReportResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get report: %v", err),
		}, nil
	}

	if report == nil {
		return &pb.ReportResponse{
			Success: false,
			Message: "Report not found",
		}, nil
	}

	return &pb.ReportResponse{
		Success: true,
		Message: "Report retrieved successfully",
		Report:  report,
	}, nil
}

// UpdateReport updates an existing report
func (s *ReportingService) UpdateReport(ctx context.Context, req *pb.UpdateReportRequest) (*pb.ReportResponse, error) {
	report, err := s.reportRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("report_id", req.Id).Error("failed to get report")
		return &pb.ReportResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get report: %v", err),
		}, nil
	}

	if report == nil {
		return &pb.ReportResponse{
			Success: false,
			Message: "Report not found",
		}, nil
	}

	report.Name = req.Name
	report.Description = req.Description
	report.Type = req.Type
	report.Config = req.Config
	report.Schedule = req.Schedule
	report.IsActive = req.IsActive
	report.UpdatedAt = time.Now().Unix()

	if err := s.reportRepo.Update(ctx, report); err != nil {
		s.logger.WithError(err).WithField("report_id", req.Id).Error("failed to update report")
		return &pb.ReportResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to update report: %v", err),
		}, nil
	}

	s.logger.WithField("report_id", req.Id).Info("report updated successfully")

	return &pb.ReportResponse{
		Success: true,
		Message: "Report updated successfully",
		Report:  report,
	}, nil
}

// DeleteReport deletes a report
func (s *ReportingService) DeleteReport(ctx context.Context, req *pb.DeleteReportRequest) (*pb.EmptyResponse, error) {
	if err := s.reportRepo.Delete(ctx, req.Id); err != nil {
		s.logger.WithError(err).WithField("report_id", req.Id).Error("failed to delete report")
		return &pb.EmptyResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to delete report: %v", err),
		}, nil
	}

	s.logger.WithField("report_id", req.Id).Info("report deleted successfully")

	return &pb.EmptyResponse{
		Success: true,
		Message: "Report deleted successfully",
	}, nil
}

// ListReports lists reports with pagination
func (s *ReportingService) ListReports(ctx context.Context, req *pb.ListReportsRequest) (*pb.ReportsListResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	reports, total, err := s.reportRepo.List(ctx, req.Page, req.PageSize, req.Search, req.ActiveOnly)
	if err != nil {
		s.logger.WithError(err).Error("failed to list reports")
		return &pb.ReportsListResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to list reports: %v", err),
		}, nil
	}

	return &pb.ReportsListResponse{
		Success:   true,
		Message:   "Reports retrieved successfully",
		Reports:   reports,
		Total:     total,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}, nil
}

// GenerateReport generates a report from a saved report definition
func (s *ReportingService) GenerateReport(ctx context.Context, req *pb.GenerateReportRequest) (*pb.GeneratedReportResponse, error) {
	report, err := s.reportRepo.GetByID(ctx, req.ReportId)
	if err != nil {
		s.logger.WithError(err).WithField("report_id", req.ReportId).Error("failed to get report")
		return &pb.GeneratedReportResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get report: %v", err),
		}, nil
	}

	if report == nil {
		return &pb.GeneratedReportResponse{
			Success: false,
			Message: "Report not found",
		}, nil
	}

	// Generate report data
	reportData, err := s.generateReportData(ctx, report, req.StartDate, req.EndDate)
	if err != nil {
		s.logger.WithError(err).Error("failed to generate report data")
		return &pb.GeneratedReportResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to generate report data: %v", err),
		}, nil
	}

	// For now, return data as JSON
	// In production, you would generate CSV, XLSX, or PDF files
	dataJSON, _ := json.Marshal(reportData)

	return &pb.GeneratedReportResponse{
		Success:     true,
		Message:     "Report generated successfully",
		Data:        reportData,
		DownloadUrl: fmt.Sprintf("data:application/json;base64,%s", string(dataJSON)),
		ExpiresAt:   time.Now().Add(24 * time.Hour).Unix(),
		Format:      "json",
	}, nil
}

// GenerateReportFromQuery generates a report from a query configuration
func (s *ReportingService) GenerateReportFromQuery(ctx context.Context, req *pb.GenerateReportFromQueryRequest) (*pb.GeneratedReportResponse, error) {
	// Create temporary report definition
	report := &pb.Report{
		Id:      uuid.New().String(),
		Type:    req.Type,
		FormId:  req.FormId,
		Config:  req.Config,
	}

	// Generate report data
	reportData, err := s.generateReportData(ctx, report, req.Config.StartDate, req.Config.EndDate)
	if err != nil {
		s.logger.WithError(err).Error("failed to generate report data")
		return &pb.GeneratedReportResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to generate report data: %v", err),
		}, nil
	}

	dataJSON, _ := json.Marshal(reportData)

	return &pb.GeneratedReportResponse{
		Success:     true,
		Message:     "Report generated successfully",
		Data:        reportData,
		DownloadUrl: fmt.Sprintf("data:application/json;base64,%s", string(dataJSON)),
		ExpiresAt:   time.Now().Add(24 * time.Hour).Unix(),
		Format:      req.Format.String(),
	}, nil
}

// GetDashboard retrieves a dashboard with widget data
func (s *ReportingService) GetDashboard(ctx context.Context, req *pb.GetDashboardRequest) (*pb.DashboardResponse, error) {
	dashboard, err := s.dashboardRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("dashboard_id", req.Id).Error("failed to get dashboard")
		return &pb.DashboardResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get dashboard: %v", err),
		}, nil
	}

	if dashboard == nil {
		return &pb.DashboardResponse{
			Success: false,
			Message: "Dashboard not found",
		}, nil
	}

	// Generate widget data
	widgetData := make(map[string]*pb.ReportData)
	for _, widget := range dashboard.Widgets {
		data, err := s.generateWidgetData(ctx, widget)
		if err != nil {
			s.logger.WithError(err).WithField("widget_id", widget.Id).Warn("failed to generate widget data")
			continue
		}
		widgetData[widget.Id] = data
	}

	return &pb.DashboardResponse{
		Success:     true,
		Message:     "Dashboard retrieved successfully",
		Dashboard:   dashboard,
		WidgetData:  widgetData,
	}, nil
}

// CreateDashboard creates a new dashboard
func (s *ReportingService) CreateDashboard(ctx context.Context, req *pb.CreateDashboardRequest) (*pb.DashboardResponse, error) {
	dashboardID := uuid.New().String()
	now := time.Now().Unix()

	dashboard := &pb.Dashboard{
		Id:          dashboardID,
		Name:        req.Name,
		Description: req.Description,
		Widgets:     req.Widgets,
		CreatedBy:   "system",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.dashboardRepo.Create(ctx, dashboard); err != nil {
		s.logger.WithError(err).Error("failed to create dashboard")
		return &pb.DashboardResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to create dashboard: %v", err),
		}, nil
	}

	s.logger.WithField("dashboard_id", dashboardID).Info("dashboard created successfully")

	return &pb.DashboardResponse{
		Success:   true,
		Message:   "Dashboard created successfully",
		Dashboard: dashboard,
	}, nil
}

// GetAnalytics retrieves analytics data for a form
func (s *ReportingService) GetAnalytics(ctx context.Context, req *pb.GetAnalyticsRequest) (*pb.AnalyticsResponse, error) {
	analytics, err := s.generateAnalytics(ctx, req.FormId, req.StartDate, req.EndDate, req.Interval)
	if err != nil {
		s.logger.WithError(err).Error("failed to get analytics")
		return &pb.AnalyticsResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get analytics: %v", err),
		}, nil
	}

	return &pb.AnalyticsResponse{
		Success:   true,
		Message:   "Analytics retrieved successfully",
		Analytics: analytics,
	}, nil
}

// GetFormAnalytics is an alias for GetAnalytics
func (s *ReportingService) GetFormAnalytics(ctx context.Context, req *pb.GetAnalyticsRequest) (*pb.AnalyticsResponse, error) {
	return s.GetAnalytics(ctx, req)
}

// Helper functions

func (s *ReportingService) generateReportData(ctx context.Context, report *pb.Report, startDate, endDate int64) (*pb.ReportData, error) {
	// This is a simplified implementation
	// In production, you would build dynamic SQL based on report config
	
	if report.FormId == "" {
		return &pb.ReportData{
			Columns: []*pb.ReportColumn{},
			Rows:    []*pb.ReportRow{},
		}, nil
	}

	// Query form's physical table or submissions table
	query := fmt.Sprintf("SELECT * FROM submissions WHERE form_id = $1")
	if s.driver == "mysql" {
		query = "SELECT * FROM submissions WHERE form_id = ?"
	}

	rows, err := s.db.DB.QueryContext(ctx, query, report.FormId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	reportColumns := make([]*pb.ReportColumn, len(columns))
	for i, col := range columns {
		reportColumns[i] = &pb.ReportColumn{
			Name:  col,
			Label: col,
			Type:  "string",
		}
	}

	var reportRows []*pb.ReportRow
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		data := make(map[string]string)
		cells := make([]*pb.ReportCell, len(columns))
		for i, col := range columns {
			val := ""
			if b, ok := values[i].([]byte); ok {
				val = string(b)
			} else {
				val = fmt.Sprintf("%v", values[i])
			}
			data[col] = val
			cells[i] = &pb.ReportCell{
				Column: col,
				Value:  val,
			}
		}
		reportRows = append(reportRows, &pb.ReportRow{
			Cells: cells,
			Data:  data,
		})
	}

	return &pb.ReportData{
		Columns: reportColumns,
		Rows:    reportRows,
		Summary: &pb.ReportSummary{
			TotalRecords: int64(len(reportRows)),
		},
	}, nil
}

func (s *ReportingService) generateWidgetData(ctx context.Context, widget *pb.DashboardWidget) (*pb.ReportData, error) {
	// Simplified widget data generation
	return &pb.ReportData{
		Columns: []*pb.ReportColumn{},
		Rows:    []*pb.ReportRow{},
	}, nil
}

func (s *ReportingService) generateAnalytics(ctx context.Context, formID string, startDate, endDate int64, interval string) (*pb.Analytics, error) {
	// Query submission statistics
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE status = 'SUBMISSION_STATUS_COMPLETED') as completed,
			COUNT(*) FILTER (WHERE status IN ('SUBMISSION_STATUS_DRAFT', 'SUBMISSION_STATUS_SUBMITTED')) as pending
		FROM submissions
		WHERE form_id = $1
	`

	if s.driver == "mysql" {
		query = `
			SELECT 
				COUNT(*) as total,
				SUM(CASE WHEN status = 'SUBMISSION_STATUS_COMPLETED' THEN 1 ELSE 0 END) as completed,
				SUM(CASE WHEN status IN ('SUBMISSION_STATUS_DRAFT', 'SUBMISSION_STATUS_SUBMITTED') THEN 1 ELSE 0 END) as pending
			FROM submissions
			WHERE form_id = ?
		`
	}

	var total, completed, pending int32
	err := s.db.DB.QueryRowContext(ctx, query, formID).Scan(&total, &completed, &pending)
	if err != nil {
		return nil, err
	}

	completionRate := 0.0
	if total > 0 {
		completionRate = float64(completed) / float64(total) * 100
	}

	// Generate trends (simplified)
	var trends []*pb.AnalyticsTrend
	now := time.Now()
	for i := 6; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		trends = append(trends, &pb.AnalyticsTrend{
			Timestamp:   day.Unix(),
			Submissions: int32(len(trends) + 1), // Placeholder
			AvgTime:     15.5,                   // Placeholder
		})
	}

	return &pb.Analytics{
		FormId:     formID,
		PeriodStart: startDate,
		PeriodEnd:   endDate,
		Metrics: &pb.AnalyticsMetrics{
			TotalSubmissions:    total,
			CompletedSubmissions: completed,
			PendingSubmissions:  pending,
			CompletionRate:      completionRate,
			AvgCompletionTime:   15.5, // Placeholder
			UniqueSubmitters:    total, // Placeholder
		},
		Trends: trends,
		FieldAnalytics: make(map[string]double),
	}, nil
}

// Helper type for map
type double = float64
