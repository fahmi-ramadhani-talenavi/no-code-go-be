package handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/remake/services/api-gateway/internal/grpc-client"
	"github.com/remake/shared/pb"
	"github.com/sirupsen/logrus"
)

// Router holds the HTTP router and handlers
type Router struct {
	router  *mux.Router
	logger  *logrus.Logger
	clients *grpcclient.GRPCClients
}

// NewRouter creates a new HTTP router
func NewRouter(logger *logrus.Logger, clients *grpcclient.GRPCClients) *Router {
	return &Router{
		router:  mux.NewRouter(),
		logger:  logger,
		clients: clients,
	}
}

// Setup configures all routes
func (r *Router) Setup() *mux.Router {
	// API v1 routes
	api := r.router.PathPrefix("/api/v1").Subrouter()

	// ===== Forms Routes =====
	formHandler := NewFormHandler(r.clients.FormService)
	api.HandleFunc("/forms", formHandler.ListForms).Methods("GET")
	api.HandleFunc("/forms", formHandler.CreateForm).Methods("POST")
	api.HandleFunc("/forms/{id}", formHandler.GetForm).Methods("GET")
	api.HandleFunc("/forms/{id}", formHandler.UpdateForm).Methods("PUT")
	api.HandleFunc("/forms/{id}", formHandler.DeleteForm).Methods("DELETE")
	api.HandleFunc("/forms/{id}/publish", formHandler.PublishForm).Methods("POST")
	api.HandleFunc("/forms/{id}/unpublish", formHandler.UnpublishForm).Methods("POST")
	api.HandleFunc("/forms/{id}/content", formHandler.GetFormContent).Methods("GET")
	api.HandleFunc("/forms/{id}/clone", formHandler.CloneForm).Methods("POST")
	api.HandleFunc("/forms/{id}/analytics", formHandler.GetFormAnalytics).Methods("GET")

	// ===== Submissions Routes =====
	submissionHandler := NewSubmissionHandler(r.clients.SubmissionService)
	api.HandleFunc("/forms/{id}/submissions", submissionHandler.ListSubmissions).Methods("GET")
	api.HandleFunc("/forms/{id}/submissions", submissionHandler.CreateSubmission).Methods("POST")
	api.HandleFunc("/forms/{id}/submissions/export", submissionHandler.ExportSubmissions).Methods("POST")
	api.HandleFunc("/forms/{id}/submissions/bulk", submissionHandler.BulkCreateSubmissions).Methods("POST")
	api.HandleFunc("/forms/{id}/submissions/stats", submissionHandler.GetSubmissionStats).Methods("GET")
	api.HandleFunc("/submissions/{id}", submissionHandler.GetSubmission).Methods("GET")
	api.HandleFunc("/submissions/{id}", submissionHandler.UpdateSubmission).Methods("PUT")
	api.HandleFunc("/submissions/{id}", submissionHandler.DeleteSubmission).Methods("DELETE")
	api.HandleFunc("/submissions/bulk/status", submissionHandler.UpdateSubmissionsStatus).Methods("POST")

	// ===== Reports Routes =====
	reportingHandler := NewReportingHandler(r.clients.ReportingService)
	api.HandleFunc("/forms/{id}/reports", reportingHandler.ListReports).Methods("GET")
	api.HandleFunc("/forms/{id}/reports", reportingHandler.CreateReport).Methods("POST")
	api.HandleFunc("/reports/{id}", reportingHandler.GetReport).Methods("GET")
	api.HandleFunc("/reports/{id}", reportingHandler.UpdateReport).Methods("PUT")
	api.HandleFunc("/reports/{id}", reportingHandler.DeleteReport).Methods("DELETE")
	api.HandleFunc("/reports/{id}/generate", reportingHandler.GenerateReport).Methods("POST")

	// ===== Webhooks Routes =====
	api.HandleFunc("/forms/{id}/webhooks", reportingHandler.ListWebhooks).Methods("GET")
	api.HandleFunc("/forms/{id}/webhooks", reportingHandler.CreateWebhook).Methods("POST")
	api.HandleFunc("/webhooks/{id}", reportingHandler.GetWebhook).Methods("GET")
	api.HandleFunc("/webhooks/{id}", reportingHandler.UpdateWebhook).Methods("PUT")
	api.HandleFunc("/webhooks/{id}", reportingHandler.DeleteWebhook).Methods("DELETE")
	api.HandleFunc("/webhooks/{id}/test", reportingHandler.TestWebhook).Methods("POST")

	// ===== Folders Routes =====
	api.HandleFunc("/folders", reportingHandler.ListFolders).Methods("GET")
	api.HandleFunc("/folders", reportingHandler.CreateFolder).Methods("POST")
	api.HandleFunc("/folders/{id}", reportingHandler.GetFolder).Methods("GET")
	api.HandleFunc("/folders/{id}", reportingHandler.UpdateFolder).Methods("PUT")
	api.HandleFunc("/folders/{id}", reportingHandler.DeleteFolder).Methods("DELETE")

	// ===== Dashboards Routes =====
	api.HandleFunc("/dashboards", reportingHandler.CreateDashboard).Methods("POST")
	api.HandleFunc("/dashboards/{id}", reportingHandler.GetDashboard).Methods("GET")

	// ===== Analytics Routes =====
	api.HandleFunc("/analytics", reportingHandler.GetAnalytics).Methods("GET")

	// Health check
	r.router.HandleFunc("/health", r.healthCheck).Methods("GET")

	// Apply middleware
	r.router.Use(Logger(r.logger))

	return r.router
}

// healthCheck handles GET /health
func (r *Router) healthCheck(w http.ResponseWriter, req *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "api-gateway",
	})
}

// ServeHTTP implements http.Handler
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.router.ServeHTTP(w, req)
}
