package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/remake/shared/pb"
)

// ReportingHandler handles reporting-related HTTP requests
type ReportingHandler struct {
	client pb.ReportingServiceClient
}

// NewReportingHandler creates a new reporting handler
func NewReportingHandler(client pb.ReportingServiceClient) *ReportingHandler {
	return &ReportingHandler{client: client}
}

// GetReport handles GET /api/v1/reports/{id}
func (h *ReportingHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.GetReport(r.Context(), &pb.GetReportRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusNotFound, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"report":  resp.Report,
	})
}

// ListReports handles GET /api/v1/forms/{id}/reports
func (h *ReportingHandler) ListReports(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)
	enabledOnly := r.URL.Query().Get("enabled_only") == "true"

	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 10
	}

	resp, err := h.client.ListReports(r.Context(), &pb.ListReportsRequest{
		Page:        int32(page),
		PageSize:    int32(pageSize),
		FormId:      formID,
		EnabledOnly: enabledOnly,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"reports":     resp.Reports,
		"total":       resp.Total,
		"page":        resp.Page,
		"page_size":   resp.PageSize,
		"total_pages": resp.TotalPages,
	})
}

// CreateReport handles POST /api/v1/forms/{id}/reports
func (h *ReportingHandler) CreateReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	var req pb.CreateReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	req.FormId = formID

	resp, err := h.client.CreateReport(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": resp.Message,
		"report":  resp.Report,
	})
}

// UpdateReport handles PUT /api/v1/reports/{id}
func (h *ReportingHandler) UpdateReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req pb.UpdateReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}
	req.Id = id

	resp, err := h.client.UpdateReport(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": resp.Message,
		"report":  resp.Report,
	})
}

// DeleteReport handles DELETE /api/v1/reports/{id}
func (h *ReportingHandler) DeleteReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.DeleteReport(r.Context(), &pb.DeleteReportRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusNotFound, resp.Message)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GenerateReport handles POST /api/v1/reports/{id}/generate
func (h *ReportingHandler) GenerateReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req pb.GenerateReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	req.ReportId = id

	resp, err := h.client.GenerateReport(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"data":          resp.Data,
		"download_url":  resp.DownloadUrl,
		"format":        resp.Format,
		"expires_at":    resp.ExpiresAt,
		"total_records": resp.TotalRecords,
	})
}

// GetAnalytics handles GET /api/v1/analytics
func (h *ReportingHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	formID := r.URL.Query().Get("form_id")
	startDate, _ := strconv.ParseInt(r.URL.Query().Get("start_date"), 10, 64)
	endDate, _ := strconv.ParseInt(r.URL.Query().Get("end_date"), 10, 64)
	interval := r.URL.Query().Get("interval")

	if interval == "" {
		interval = "day"
	}

	resp, err := h.client.GetAnalytics(r.Context(), &pb.GetAnalyticsRequest{
		FormId:    formID,
		StartDate: startDate,
		EndDate:   endDate,
		Interval:  interval,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"analytics": resp.Analytics,
	})
}

// GetWebhook handles GET /api/v1/webhooks/{id}
func (h *ReportingHandler) GetWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.GetWebhook(r.Context(), &pb.GetReportRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusNotFound, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"webhook": resp.Webhook,
	})
}

// CreateWebhook handles POST /api/v1/forms/{id}/webhooks
func (h *ReportingHandler) CreateWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	var req pb.CreateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	req.FormId = formID

	resp, err := h.client.CreateWebhook(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": resp.Message,
		"webhook": resp.Webhook,
	})
}

// UpdateWebhook handles PUT /api/v1/webhooks/{id}
func (h *ReportingHandler) UpdateWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req pb.UpdateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}
	req.Id = id

	resp, err := h.client.UpdateWebhook(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": resp.Message,
		"webhook": resp.Webhook,
	})
}

// DeleteWebhook handles DELETE /api/v1/webhooks/{id}
func (h *ReportingHandler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.DeleteWebhook(r.Context(), &pb.DeleteWebhookRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusNotFound, resp.Message)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListWebhooks handles GET /api/v1/forms/{id}/webhooks
func (h *ReportingHandler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	enabledOnly := r.URL.Query().Get("enabled_only") == "true"

	resp, err := h.client.ListWebhooks(r.Context(), &pb.ListWebhooksRequest{
		FormId:      formID,
		EnabledOnly: enabledOnly,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"webhooks":  resp.Webhooks,
		"total":     resp.Total,
		"page":      resp.Page,
		"page_size": resp.PageSize,
	})
}

// TestWebhook handles POST /api/v1/webhooks/{id}/test
func (h *ReportingHandler) TestWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.TestWebhook(r.Context(), &pb.TestWebhookRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": resp.Message,
	})
}

// GetFolder handles GET /api/v1/folders/{id}
func (h *ReportingHandler) GetFolder(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.GetFolder(r.Context(), &pb.GetReportRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusNotFound, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"folder":  resp.Folder,
	})
}

// CreateFolder handles POST /api/v1/folders
func (h *ReportingHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	var req pb.CreateFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	resp, err := h.client.CreateFolder(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": resp.Message,
		"folder":  resp.Folder,
	})
}

// UpdateFolder handles PUT /api/v1/folders/{id}
func (h *ReportingHandler) UpdateFolder(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req pb.UpdateFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}
	req.Id = id

	resp, err := h.client.UpdateFolder(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": resp.Message,
		"folder":  resp.Folder,
	})
}

// DeleteFolder handles DELETE /api/v1/folders/{id}
func (h *ReportingHandler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.DeleteFolder(r.Context(), &pb.DeleteFolderRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusNotFound, resp.Message)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListFolders handles GET /api/v1/folders
func (h *ReportingHandler) ListFolders(w http.ResponseWriter, r *http.Request) {
	parentID := r.URL.Query().Get("parent_id")

	resp, err := h.client.ListFolders(r.Context(), &pb.ListFoldersRequest{
		ParentId: parentID,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"folders":  resp.Folders,
		"total":    resp.Total,
		"page":     resp.Page,
		"pageSize": resp.PageSize,
	})
}

// GetDashboard handles GET /api/v1/dashboards/{id}
func (h *ReportingHandler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.GetDashboard(r.Context(), &pb.GetReportRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusNotFound, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"dashboard":   resp.Dashboard,
		"widget_data": resp.WidgetData,
	})
}

// CreateDashboard handles POST /api/v1/dashboards
func (h *ReportingHandler) CreateDashboard(w http.ResponseWriter, r *http.Request) {
	var req pb.CreateDashboardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	resp, err := h.client.CreateDashboard(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success":   true,
		"message":   resp.Message,
		"dashboard": resp.Dashboard,
	})
}
