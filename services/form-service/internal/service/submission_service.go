package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/remake/services/form-service/internal/repository"
	"github.com/remake/shared/database"
	"github.com/remake/shared/pb"
	"github.com/sirupsen/logrus"
)

// SubmissionService handles submission business logic
type SubmissionService struct {
	pb.UnimplementedSubmissionServiceServer
	formRepo       *repository.FormRepository
	submissionRepo *repository.SubmissionRepository
	db             *database.Database
	driver         string
	logger         *logrus.Logger
}

// NewSubmissionService creates a new submission service
func NewSubmissionService(formRepo *repository.FormRepository, submissionRepo *repository.SubmissionRepository, db *database.Database, driver string, logger *logrus.Logger) *SubmissionService {
	return &SubmissionService{
		formRepo:       formRepo,
		submissionRepo: submissionRepo,
		db:             db,
		driver:         driver,
		logger:         logger,
	}
}

// CreateSubmission creates a new submission
func (s *SubmissionService) CreateSubmission(ctx context.Context, req *pb.CreateSubmissionRequest) (*pb.SubmissionResponse, error) {
	// Get form to verify it exists and get table name
	form, err := s.formRepo.GetByID(ctx, req.FormId)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.FormId).Error("failed to get form")
		return &pb.SubmissionResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form: %v", err),
		}, nil
	}

	if form == nil {
		return &pb.SubmissionResponse{
			Success: false,
			Message: "Form not found",
		}, nil
	}

	submissionID := uuid.New().String()
	now := time.Now().Unix()

	submission := &pb.Submission{
		Id:             submissionID,
		FormId:         req.FormId,
		FormName:       form.Name,
		Status:         req.Status,
		CurrentStep:    req.CurrentStep,
		Data:           req.Data,
		SubmittedBy:    req.SubmittedBy,
		WorkflowStateId: "",
		SubmittedAt:    now,
		UpdatedAt:      now,
	}

	// If form is published, insert into physical table
	if form.Status == pb.FormStatus_FORM_STATUS_PUBLISHED && form.TableName != "" {
		// Convert data map for database insertion
		dbData := make(map[string]interface{})
		for k, v := range req.Data {
			dbData[k] = v
		}

		insertedID, err := s.db.InsertSubmission(s.driver, form.TableName, dbData)
		if err != nil {
			s.logger.WithError(err).WithField("table_name", form.TableName).Error("failed to insert into physical table")
			// Continue anyway, data is still saved in submissions table
		} else {
			submission.Id = insertedID
		}
	}

	if err := s.submissionRepo.Create(ctx, submission); err != nil {
		s.logger.WithError(err).Error("failed to create submission")
		return &pb.SubmissionResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to create submission: %v", err),
		}, nil
	}

	s.logger.WithField("submission_id", submissionID).Info("submission created successfully")

	return &pb.SubmissionResponse{
		Success: true,
		Message: "Submission created successfully",
		Submission: submission,
	}, nil
}

// GetSubmission retrieves a submission by ID
func (s *SubmissionService) GetSubmission(ctx context.Context, req *pb.GetSubmissionRequest) (*pb.SubmissionResponse, error) {
	submission, err := s.submissionRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("submission_id", req.Id).Error("failed to get submission")
		return &pb.SubmissionResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get submission: %v", err),
		}, nil
	}

	if submission == nil {
		return &pb.SubmissionResponse{
			Success: false,
			Message: "Submission not found",
		}, nil
	}

	return &pb.SubmissionResponse{
		Success: true,
		Message: "Submission retrieved successfully",
		Submission: submission,
	}, nil
}

// UpdateSubmission updates an existing submission
func (s *SubmissionService) UpdateSubmission(ctx context.Context, req *pb.UpdateSubmissionRequest) (*pb.SubmissionResponse, error) {
	// Get existing submission
	submission, err := s.submissionRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("submission_id", req.Id).Error("failed to get submission")
		return &pb.SubmissionResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get submission: %v", err),
		}, nil
	}

	if submission == nil {
		return &pb.SubmissionResponse{
			Success: false,
			Message: "Submission not found",
		}, nil
	}

	// Update submission
	submission.Status = req.Status
	submission.CurrentStep = req.CurrentStep
	if req.Data != nil {
		submission.Data = req.Data
	}
	submission.UpdatedAt = time.Now().Unix()

	if err := s.submissionRepo.Update(ctx, submission); err != nil {
		s.logger.WithError(err).WithField("submission_id", req.Id).Error("failed to update submission")
		return &pb.SubmissionResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to update submission: %v", err),
		}, nil
	}

	s.logger.WithField("submission_id", req.Id).Info("submission updated successfully")

	return &pb.SubmissionResponse{
		Success: true,
		Message: "Submission updated successfully",
		Submission: submission,
	}, nil
}

// DeleteSubmission deletes a submission
func (s *SubmissionService) DeleteSubmission(ctx context.Context, req *pb.DeleteSubmissionRequest) (*pb.SubmissionResponse, error) {
	if err := s.submissionRepo.Delete(ctx, req.Id); err != nil {
		s.logger.WithError(err).WithField("submission_id", req.Id).Error("failed to delete submission")
		return &pb.SubmissionResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to delete submission: %v", err),
		}, nil
	}

	s.logger.WithField("submission_id", req.Id).Info("submission deleted successfully")

	return &pb.SubmissionResponse{
		Success: true,
		Message: "Submission deleted successfully",
	}, nil
}

// ListSubmissions lists submissions with pagination and filtering
func (s *SubmissionService) ListSubmissions(ctx context.Context, req *pb.ListSubmissionsRequest) (*pb.SubmissionsListResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	submissions, total, err := s.submissionRepo.List(ctx, req)
	if err != nil {
		s.logger.WithError(err).Error("failed to list submissions")
		return &pb.SubmissionsListResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to list submissions: %v", err),
		}, nil
	}

	return &pb.SubmissionsListResponse{
		Success:      true,
		Message:      "Submissions retrieved successfully",
		Submissions:  submissions,
		Total:        total,
		Page:         req.Page,
		PageSize:     req.PageSize,
	}, nil
}

// BulkCreateSubmissions creates multiple submissions at once
func (s *SubmissionService) BulkCreateSubmissions(ctx context.Context, req *pb.BulkSubmissionsRequest) (*pb.BulkSubmissionsResponse, error) {
	var createdIDs []string
	var errors []string
	createdCount := 0
	failedCount := 0

	for i, subReq := range req.Submissions {
		subReq.FormId = req.FormId
		
		resp, err := s.CreateSubmission(ctx, subReq)
		if err != nil || !resp.Success {
			failedCount++
			errors = append(errors, fmt.Sprintf("Submission %d: %v", i, err))
		} else {
			createdCount++
			createdIDs = append(createdIDs, resp.Submission.Id)
		}
	}

	return &pb.BulkSubmissionsResponse{
		Success:       failedCount == 0,
		Message:       fmt.Sprintf("Created %d, failed %d", createdCount, failedCount),
		SubmissionIds: createdIDs,
		CreatedCount:  int32(createdCount),
		FailedCount:   int32(failedCount),
		Errors:        errors,
	}, nil
}

// GetSubmissionStats retrieves submission statistics
func (s *SubmissionService) GetSubmissionStats(ctx context.Context, req *pb.GetSubmissionStatsRequest) (*pb.SubmissionStatsResponse, error) {
	stats, err := s.submissionRepo.GetStats(ctx, req.FormId, req.StartDate, req.EndDate)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.FormId).Error("failed to get submission stats")
		return &pb.SubmissionStatsResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get stats: %v", err),
		}, nil
	}

	return &pb.SubmissionStatsResponse{
		Success: true,
		Message: "Stats retrieved successfully",
		Stats:   stats,
	}, nil
}
