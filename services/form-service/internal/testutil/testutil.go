package testutil

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/remake/shared/pb"
)

// TestFormBuilder helps create test forms
type TestFormBuilder struct {
	form *pb.Form
}

// NewTestFormBuilder creates a new form builder
func NewTestFormBuilder() *TestFormBuilder {
	return &TestFormBuilder{
		form: &pb.Form{
			Id:          GenerateTestID(),
			Name:        "Test Form",
			Description: "Test Description",
			Version:     "1.0.0",
			Status:      pb.FormStatus_FORM_STATUS_DRAFT,
			IsMultiStep: false,
			Fields:      []*pb.Field{},
			Settings:    map[string]string{},
			CreatedAt:   time.Now().Unix(),
			UpdatedAt:   time.Now().Unix(),
		},
	}
}

// WithName sets the form name
func (b *TestFormBuilder) WithName(name string) *TestFormBuilder {
	b.form.Name = name
	return b
}

// WithField adds a field to the form
func (b *TestFormBuilder) WithField(name, label string, fieldType pb.FieldType, required bool) *TestFormBuilder {
	b.form.Fields = append(b.form.Fields, &pb.Field{
		Name:     name,
		Label:    label,
		Type:     fieldType,
		Required: required,
		Order:    int32(len(b.form.Fields)) + 1,
	})
	return b
}

// WithMultiStep sets multi-step flag
func (b *TestFormBuilder) WithMultiStep(multiStep bool) *TestFormBuilder {
	b.form.IsMultiStep = multiStep
	return b
}

// WithStatus sets the form status
func (b *TestFormBuilder) WithStatus(status pb.FormStatus) *TestFormBuilder {
	b.form.Status = status
	return b
}

// Build returns the constructed form
func (b *TestFormBuilder) Build() *pb.Form {
	return b.form
}

// TestSubmissionBuilder helps create test submissions
type TestSubmissionBuilder struct {
	submission *pb.Submission
}

// NewTestSubmissionBuilder creates a new submission builder
func NewTestSubmissionBuilder() *TestSubmissionBuilder {
	return &TestSubmissionBuilder{
		submission: &pb.Submission{
			Id:          GenerateTestID(),
			FormId:      "test-form-id",
			Status:      pb.SubmissionStatus_SUBMISSION_STATUS_SUBMITTED,
			Data:        map[string]string{},
			SubmittedAt: time.Now().Unix(),
			UpdatedAt:   time.Now().Unix(),
		},
	}
}

// WithFormID sets the form ID
func (b *TestSubmissionBuilder) WithFormID(formID string) *TestSubmissionBuilder {
	b.submission.FormId = formID
	return b
}

// WithData adds data to the submission
func (b *TestSubmissionBuilder) WithData(key, value string) *TestSubmissionBuilder {
	b.submission.Data[key] = value
	return b
}

// WithStatus sets the submission status
func (b *TestSubmissionBuilder) WithStatus(status pb.SubmissionStatus) *TestSubmissionBuilder {
	b.submission.Status = status
	return b
}

// Build returns the constructed submission
func (b *TestSubmissionBuilder) Build() *pb.Submission {
	return b.submission
}

// GenerateTestID generates a unique test ID
func GenerateTestID() string {
	return fmt.Sprintf("test-%d-%d", time.Now().UnixNano(), rand.Intn(10000))
}

// Common test field types
var (
	TestTextField = &pb.Field{
		Name:     "test_text",
		Label:    "Test Text Field",
		Type:     pb.FieldType_FIELD_TYPE_TEXT,
		Required: true,
		MaxLength: 100,
	}

	TestEmailField = &pb.Field{
		Name:     "test_email",
		Label:    "Test Email Field",
		Type:     pb.FieldType_FIELD_TYPE_EMAIL,
		Required: true,
	}

	TestNumberField = &pb.Field{
		Name:     "test_number",
		Label:    "Test Number Field",
		Type:     pb.FieldType_FIELD_TYPE_NUMBER,
		Required: false,
	}

	TestDateField = &pb.Field{
		Name:     "test_date",
		Label:    "Test Date Field",
		Type:     pb.FieldType_FIELD_TYPE_DATE,
		Required: true,
	}

	TestSelectField = &pb.Field{
		Name:     "test_select",
		Label:    "Test Select Field",
		Type:     pb.FieldType_FIELD_TYPE_SELECT,
		Required: true,
		Choices:  []string{"Option 1", "Option 2", "Option 3"},
	}
)

// Common test forms
func CreateTestContactForm() *pb.Form {
	return NewTestFormBuilder().
		WithName("Contact Form").
		WithField("name", "Full Name", pb.FieldType_FIELD_TYPE_TEXT, true).
		WithField("email", "Email Address", pb.FieldType_FIELD_TYPE_EMAIL, true).
		WithField("message", "Message", pb.FieldType_FIELD_TYPE_TEXTAREA, true).
		Build()
}

func CreateTestLeaveForm() *pb.Form {
	return NewTestFormBuilder().
		WithName("Leave Request Form").
		WithField("employee_name", "Employee Name", pb.FieldType_FIELD_TYPE_TEXT, true).
		WithField("employee_id", "Employee ID", pb.FieldType_FIELD_TYPE_TEXT, true).
		WithField("leave_type", "Leave Type", pb.FieldType_FIELD_TYPE_SELECT, true).
		WithField("start_date", "Start Date", pb.FieldType_FIELD_TYPE_DATE, true).
		WithField("end_date", "End Date", pb.FieldType_FIELD_TYPE_DATE, true).
		WithField("reason", "Reason", pb.FieldType_FIELD_TYPE_TEXTAREA, true).
		Build()
}

func CreateTestRegistrationForm() *pb.Form {
	return NewTestFormBuilder().
		WithName("Student Registration Form").
		WithMultiStep(true).
		WithField("full_name", "Full Name", pb.FieldType_FIELD_TYPE_TEXT, true).
		WithField("email", "Email", pb.FieldType_FIELD_TYPE_EMAIL, true).
		WithField("phone", "Phone", pb.FieldType_FIELD_TYPE_PHONE, false).
		WithField("birth_date", "Birth Date", pb.FieldType_FIELD_TYPE_DATE, true).
		WithField("gender", "Gender", pb.FieldType_FIELD_TYPE_RADIO, true).
		Build()
}
