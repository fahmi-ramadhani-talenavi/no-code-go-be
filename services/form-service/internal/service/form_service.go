package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/remake/services/form-service/internal/repository"
	"github.com/remake/shared/database"
	"github.com/remake/shared/pb"
	"github.com/sirupsen/logrus"
)

// FormService handles form business logic
type FormService struct {
	pb.UnimplementedFormServiceServer
	formRepo       *repository.FormRepository
	submissionRepo *repository.SubmissionRepository
	db             *database.Database
	driver         string
	logger         *logrus.Logger
}

// NewFormService creates a new form service
func NewFormService(formRepo *repository.FormRepository, submissionRepo *repository.SubmissionRepository, db *database.Database, driver string, logger *logrus.Logger) *FormService {
	return &FormService{
		formRepo:       formRepo,
		submissionRepo: submissionRepo,
		db:             db,
		driver:         driver,
		logger:         logger,
	}
}

// CreateForm creates a new form
func (s *FormService) CreateForm(ctx context.Context, req *pb.CreateFormRequest) (*pb.FormResponse, error) {
	formID := uuid.New().String()
	now := time.Now().Unix()

	// Generate table name
	tableName := s.generateTableName(req.Name)

	// Collect all fields from steps if multi-step
	var allFields []*pb.Field
	if req.IsMultiStep {
		for _, step := range req.Steps {
			allFields = append(allFields, step.Fields...)
		}
	} else {
		allFields = req.Fields
	}

	// Add system fields
	allFields = s.addSystemFields(allFields)

	form := &pb.Form{
		Id:          formID,
		Name:        req.Name,
		TableName:   tableName,
		Description: req.Description,
		Version:     "1.0.0",
		Status:      pb.FormStatus_FORM_STATUS_DRAFT,
		IsMultiStep: req.IsMultiStep,
		Steps:       req.Steps,
		Fields:      allFields,
		Settings:    req.Settings,
		Workflow:    req.Workflow,
		CreatedBy:   "system", // TODO: Get from auth context
		UpdatedBy:   "system",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.formRepo.Create(ctx, form); err != nil {
		s.logger.WithError(err).Error("failed to create form")
		return &pb.FormResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to create form: %v", err),
		}, nil
	}

	s.logger.WithField("form_id", formID).Info("form created successfully")

	return &pb.FormResponse{
		Success: true,
		Message: "Form created successfully",
		Form:    form,
	}, nil
}

// GetForm retrieves a form by ID
func (s *FormService) GetForm(ctx context.Context, req *pb.GetFormRequest) (*pb.FormResponse, error) {
	form, err := s.formRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to get form")
		return &pb.FormResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form: %v", err),
		}, nil
	}

	if form == nil {
		return &pb.FormResponse{
			Success: false,
			Message: "Form not found",
		}, nil
	}

	return &pb.FormResponse{
		Success: true,
		Message: "Form retrieved successfully",
		Form:    form,
	}, nil
}

// UpdateForm updates an existing form
func (s *FormService) UpdateForm(ctx context.Context, req *pb.UpdateFormRequest) (*pb.FormResponse, error) {
	// Get existing form
	form, err := s.formRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to get form")
		return &pb.FormResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form: %v", err),
		}, nil
	}

	if form == nil {
		return &pb.FormResponse{
			Success: false,
			Message: "Form not found",
		}, nil
	}

	// Check if form is published
	if form.Status == pb.FormStatus_FORM_STATUS_PUBLISHED {
		return &pb.FormResponse{
			Success: false,
			Message: "Cannot update published form. Please unpublish first.",
		}, nil
	}

	// Collect all fields from steps if multi-step
	var allFields []*pb.Field
	if req.IsMultiStep {
		for _, step := range req.Steps {
			allFields = append(allFields, step.Fields...)
		}
	} else {
		allFields = req.Fields
	}

	// Add system fields
	allFields = s.addSystemFields(allFields)

	// Update form
	form.Name = req.Name
	form.Description = req.Description
	form.IsMultiStep = req.IsMultiStep
	form.Steps = req.Steps
	form.Fields = allFields
	form.Settings = req.Settings
	form.Workflow = req.Workflow
	form.UpdatedBy = "system"
	form.UpdatedAt = time.Now().Unix()

	if err := s.formRepo.Update(ctx, form); err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to update form")
		return &pb.FormResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to update form: %v", err),
		}, nil
	}

	s.logger.WithField("form_id", req.Id).Info("form updated successfully")

	return &pb.FormResponse{
		Success: true,
		Message: "Form updated successfully",
		Form:    form,
	}, nil
}

// DeleteForm deletes a form
func (s *FormService) DeleteForm(ctx context.Context, req *pb.DeleteFormRequest) (*pb.EmptyResponse, error) {
	// Get form to check if table needs to be dropped
	form, err := s.formRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to get form")
		return &pb.EmptyResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form: %v", err),
		}, nil
	}

	if form == nil {
		return &pb.EmptyResponse{
			Success: false,
			Message: "Form not found",
		}, nil
	}

	// Drop physical table if form was published
	if form.Status == pb.FormStatus_FORM_STATUS_PUBLISHED && form.TableName != "" {
		if err := s.db.DropFormTable(s.driver, form.TableName); err != nil {
			s.logger.WithError(err).WithField("table_name", form.TableName).Warn("failed to drop form table")
			// Continue with deletion even if table drop fails
		}
	}

	if err := s.formRepo.Delete(ctx, req.Id); err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to delete form")
		return &pb.EmptyResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to delete form: %v", err),
		}, nil
	}

	s.logger.WithField("form_id", req.Id).Info("form deleted successfully")

	return &pb.EmptyResponse{
		Success: true,
		Message: "Form deleted successfully",
	}, nil
}

// ListForms lists forms with pagination
func (s *FormService) ListForms(ctx context.Context, req *pb.ListFormsRequest) (*pb.FormsListResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	forms, total, err := s.formRepo.List(ctx, req.Page, req.PageSize, req.Search, req.Status)
	if err != nil {
		s.logger.WithError(err).Error("failed to list forms")
		return &pb.FormsListResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to list forms: %v", err),
		}, nil
	}

	return &pb.FormsListResponse{
		Success:   true,
		Message:   "Forms retrieved successfully",
		Forms:     forms,
		Total:     total,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}, nil
}

// PublishForm publishes a form and creates the physical table
func (s *FormService) PublishForm(ctx context.Context, req *pb.PublishFormRequest) (*pb.FormResponse, error) {
	// Get form
	form, err := s.formRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to get form")
		return &pb.FormResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form: %v", err),
		}, nil
	}

	if form == nil {
		return &pb.FormResponse{
			Success: false,
			Message: "Form not found",
		}, nil
	}

	// Check if already published
	if form.Status == pb.FormStatus_FORM_STATUS_PUBLISHED {
		return &pb.FormResponse{
			Success: false,
			Message: "Form is already published",
		}, nil
	}

	// Validate form has fields
	if len(form.Fields) == 0 {
		return &pb.FormResponse{
			Success: false,
			Message: "Form must have at least one field",
		}, nil
	}

	// Create physical table
	if err := s.db.CreateFormTable(s.driver, form); err != nil {
		s.logger.WithError(err).WithField("table_name", form.TableName).Error("failed to create form table")
		return &pb.FormResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to create database table: %v", err),
		}, nil
	}

	// Create indexes for indexed fields
	for _, field := range form.Fields {
		if field.Indexed && !field.IsSystem {
			if err := s.db.CreateIndex(s.driver, form.TableName, field.Name); err != nil {
				s.logger.WithError(err).WithField("field", field.Name).Warn("failed to create index")
			}
		}
	}

	// Update form status
	if err := s.formRepo.UpdateStatus(ctx, req.Id, pb.FormStatus_FORM_STATUS_PUBLISHED); err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to update form status")
		return &pb.FormResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to update form status: %v", err),
		}, nil
	}

	form.Status = pb.FormStatus_FORM_STATUS_PUBLISHED
	form.PublishedAt = time.Now().Unix()
	if req.Version != "" {
		form.Version = req.Version
	}

	s.logger.WithFields(logrus.Fields{
		"form_id":    req.Id,
		"table_name": form.TableName,
	}).Info("form published successfully")

	return &pb.FormResponse{
		Success: true,
		Message: "Form published successfully",
		Form:    form,
	}, nil
}

// UnpublishForm unpublishes a form
func (s *FormService) UnpublishForm(ctx context.Context, req *pb.GetFormRequest) (*pb.EmptyResponse, error) {
	// Get form
	form, err := s.formRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to get form")
		return &pb.EmptyResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form: %v", err),
		}, nil
	}

	if form == nil {
		return &pb.EmptyResponse{
			Success: false,
			Message: "Form not found",
		}, nil
	}

	// Check if published
	if form.Status != pb.FormStatus_FORM_STATUS_PUBLISHED {
		return &pb.EmptyResponse{
			Success: false,
			Message: "Form is not published",
		}, nil
	}

	// Update form status
	if err := s.formRepo.UpdateStatus(ctx, req.Id, pb.FormStatus_FORM_STATUS_DRAFT); err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to update form status")
		return &pb.EmptyResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to update form status: %v", err),
		}, nil
	}

	s.logger.WithField("form_id", req.Id).Info("form unpublished successfully")

	return &pb.EmptyResponse{
		Success: true,
		Message: "Form unpublished successfully",
	}, nil
}

// PreviewFormSchema shows the schema that will be created
func (s *FormService) PreviewFormSchema(ctx context.Context, req *pb.GetFormRequest) (*pb.FormSchemaResponse, error) {
	form, err := s.formRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to get form")
		return &pb.FormSchemaResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form: %v", err),
		}, nil
	}

	if form == nil {
		return &pb.FormSchemaResponse{
			Success: false,
			Message: "Form not found",
		}, nil
	}

	tableName := form.TableName
	if tableName == "" {
		tableName = "form_" + form.Id
	}

	// Build column definitions
	var columns []*pb.ColumnDefinition

	// Add system columns
	columns = append(columns, &pb.ColumnDefinition{
		Name:    "id",
		Type:    "VARCHAR(36)",
		Nullable: false,
		Unique:  true,
	})
	columns = append(columns, &pb.ColumnDefinition{
		Name:     "created_at",
		Type:     "TIMESTAMP",
		Nullable: false,
	})
	columns = append(columns, &pb.ColumnDefinition{
		Name:     "updated_at",
		Type:     "TIMESTAMP",
		Nullable: false,
	})

	// Add form field columns
	for _, field := range form.Fields {
		if field.IsSystem {
			continue
		}

		colType := s.getColumnType(field)
		columns = append(columns, &pb.ColumnDefinition{
			Name:       field.Name,
			Type:       colType,
			Nullable:   !field.Required,
			Unique:     field.Unique,
			Indexed:    field.Indexed,
			DefaultValue: field.DefaultValue,
		})
	}

	// Generate CREATE TABLE SQL
	createSQL := s.generateCreateSQL(tableName, columns)

	return &pb.FormSchemaResponse{
		Success:   true,
		Message:   "Schema preview generated",
		TableName: tableName,
		Columns:   columns,
		CreateSql: createSQL,
	}, nil
}

// GetFormData retrieves data from a form's physical table
func (s *FormService) GetFormData(ctx context.Context, req *pb.GetFormRequest) (*pb.FormDataResponse, error) {
	form, err := s.formRepo.GetByID(ctx, req.Id)
	if err != nil {
		s.logger.WithError(err).WithField("form_id", req.Id).Error("failed to get form")
		return &pb.FormDataResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form: %v", err),
		}, nil
	}

	if form == nil {
		return &pb.FormDataResponse{
			Success: false,
			Message: "Form not found",
		}, nil
	}

	if form.Status != pb.FormStatus_FORM_STATUS_PUBLISHED {
		return &pb.FormDataResponse{
			Success: false,
			Message: "Form is not published",
		}, nil
	}

	// Get data from physical table
	data, total, err := s.db.GetSubmissions(s.driver, form.TableName, 100, 0)
	if err != nil {
		s.logger.WithError(err).WithField("table_name", form.TableName).Error("failed to get form data")
		return &pb.FormDataResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get form data: %v", err),
		}, nil
	}

	// Convert to string map
	stringData := make([]map[string]string, len(data))
	for i, row := range data {
		stringData[i] = make(map[string]string)
		for k, v := range row {
			stringData[i][k] = fmt.Sprintf("%v", v)
		}
	}

	return &pb.FormDataResponse{
		Success:      true,
		Message:      "Form data retrieved successfully",
		TotalRecords: total,
		Data:         stringData,
	}, nil
}

// Helper functions

func (s *FormService) generateTableName(name string) string {
	// Convert to lowercase and replace spaces with underscores
	tableName := strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	// Remove special characters
	tableName = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return -1
	}, tableName)
	// Prefix with form_
	return "form_" + tableName
}

func (s *FormService) addSystemFields(fields []*pb.Field) []*pb.Field {
	// System fields are handled by the database schema
	// Just return the user fields
	return fields
}

func (s *FormService) getColumnType(field *pb.Field) string {
	switch field.Type {
	case pb.FieldType_FIELD_TYPE_TEXT, pb.FieldType_FIELD_TYPE_EMAIL, pb.FieldType_FIELD_TYPE_PHONE:
		maxLen := field.MaxLength
		if maxLen == 0 {
			maxLen = 255
		}
		return fmt.Sprintf("VARCHAR(%d)", maxLen)
	case pb.FieldType_FIELD_TYPE_TEXTAREA:
		return "TEXT"
	case pb.FieldType_FIELD_TYPE_NUMBER, pb.FieldType_FIELD_TYPE_INTEGER:
		return "INTEGER"
	case pb.FieldType_FIELD_TYPE_DECIMAL:
		precision := field.Precision
		scale := field.Scale
		if precision == 0 {
			precision = 10
		}
		if scale == 0 {
			scale = 2
		}
		return fmt.Sprintf("DECIMAL(%d,%d)", precision, scale)
	case pb.FieldType_FIELD_TYPE_BOOLEAN:
		return "BOOLEAN"
	case pb.FieldType_FIELD_TYPE_DATE:
		return "DATE"
	case pb.FieldType_FIELD_TYPE_DATETIME:
		return "TIMESTAMP"
	case pb.FieldType_FIELD_TYPE_TIME:
		return "TIME"
	case pb.FieldType_FIELD_TYPE_SELECT, pb.FieldType_FIELD_TYPE_RADIO, pb.FieldType_FIELD_TYPE_CHECKBOX:
		return "VARCHAR(255)"
	case pb.FieldType_FIELD_TYPE_MULTI_SELECT, pb.FieldType_FIELD_TYPE_JSON:
		if s.driver == "postgres" {
			return "JSONB"
		}
		return "JSON"
	case pb.FieldType_FIELD_TYPE_FILE:
		if s.driver == "postgres" {
			return "JSONB"
		}
		return "JSON"
	default:
		return "TEXT"
	}
}

func (s *FormService) generateCreateSQL(tableName string, columns []*pb.ColumnDefinition) string {
	var colDefs []string

	for _, col := range columns {
		def := fmt.Sprintf(`    "%s" %s`, col.Name, col.Type)
		if !col.Nullable {
			def += " NOT NULL"
		}
		if col.Unique {
			def += " UNIQUE"
		}
		if col.DefaultValue != "" {
			def += fmt.Sprintf(" DEFAULT '%s'", col.DefaultValue)
		}
		colDefs = append(colDefs, def)
	}

	if s.driver == "postgres" {
		return fmt.Sprintf("CREATE TABLE %s (\n%s\n);",
			tableName,
			strings.Join(colDefs, ",\n"))
	}

	return fmt.Sprintf("CREATE TABLE %s (\n%s\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;",
		tableName,
		strings.Join(colDefs, ",\n"))
}
