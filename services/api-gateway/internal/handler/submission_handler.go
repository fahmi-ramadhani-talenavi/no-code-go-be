package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/remake/shared/pb"
)

// SubmissionHandler handles submission-related HTTP requests
type SubmissionHandler struct {
	client pb.SubmissionServiceClient
}

// NewSubmissionHandler creates a new submission handler
func NewSubmissionHandler(client pb.SubmissionServiceClient) *SubmissionHandler {
	return &SubmissionHandler{client: client}
}

// GetSubmission handles GET /api/v1/submissions/{id}
func (h *SubmissionHandler) GetSubmission(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.GetSubmission(r.Context(), &pb.GetSubmissionRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusNotFound, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"submission": resp.Submission,
	})
}

// ListSubmissions handles GET /api/v1/forms/{id}/submissions
func (h *SubmissionHandler) ListSubmissions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)
	status := r.URL.Query().Get("status")
	isRead := r.URL.Query().Get("is_read")

	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 10
	}

	req := &pb.ListSubmissionsRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
		FormId:   formID,
		Status:   status,
	}

	if isRead != "" {
		req.IsRead = isRead == "true"
	}

	// Handle field filters (e.g., ?filter[email]=john@example.com)
	filters := make(map[string]string)
	for key, values := range r.URL.Query() {
		if len(key) > 7 && key[:7] == "filter[" && len(values) > 0 {
			fieldName := key[7 : len(key)-1] // Extract field name from filter[fieldName]
			filters[fieldName] = values[0]
		}
	}
	req.Filters = filters

	resp, err := h.client.ListSubmissions(r.Context(), req)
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
		"submissions": resp.Submissions,
		"total":       resp.Total,
		"page":        resp.Page,
		"page_size":   resp.PageSize,
		"total_pages": resp.TotalPages,
	})
}

// CreateSubmission handles POST /api/v1/forms/{id}/submissions
func (h *SubmissionHandler) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	var req pb.CreateSubmissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	req.FormId = formID

	resp, err := h.client.CreateSubmission(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success":    true,
		"message":    resp.Message,
		"submission": resp.Submission,
	})
}

// UpdateSubmission handles PUT /api/v1/submissions/{id}
func (h *SubmissionHandler) UpdateSubmission(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req pb.UpdateSubmissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}
	req.Id = id

	resp, err := h.client.UpdateSubmission(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"message":    resp.Message,
		"submission": resp.Submission,
	})
}

// DeleteSubmission handles DELETE /api/v1/submissions/{id}
func (h *SubmissionHandler) DeleteSubmission(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.DeleteSubmission(r.Context(), &pb.DeleteSubmissionRequest{Id: id})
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

// GetSubmissionStats handles GET /api/v1/forms/{id}/submissions/stats
func (h *SubmissionHandler) GetSubmissionStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	startDate, _ := strconv.ParseInt(r.URL.Query().Get("start_date"), 10, 64)
	endDate, _ := strconv.ParseInt(r.URL.Query().Get("end_date"), 10, 64)

	resp, err := h.client.GetSubmissionStats(r.Context(), &pb.GetSubmissionStatsRequest{
		FormId:    formID,
		StartDate: startDate,
		EndDate:   endDate,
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
		"success": true,
		"stats":   resp.Stats,
	})
}

// ExportSubmissions handles POST /api/v1/forms/{id}/submissions/export
func (h *SubmissionHandler) ExportSubmissions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	var req pb.ExportSubmissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	req.FormId = formID

	resp, err := h.client.ExportSubmissions(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":      true,
		"download_url": resp.DownloadUrl,
		"format":       resp.Format,
		"expires_at":   resp.ExpiresAt,
		"total_records": resp.TotalRecords,
	})
}

// BulkCreateSubmissions handles POST /api/v1/forms/{id}/submissions/bulk
func (h *SubmissionHandler) BulkCreateSubmissions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	formID := vars["id"]

	var req pb.BulkSubmissionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	req.FormId = formID

	resp, err := h.client.BulkCreateSubmissions(r.Context(), &req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success":     true,
		"submissions": resp.Submissions,
		"total":       resp.Total,
	})
}

// UpdateSubmissionsStatus handles POST /api/v1/submissions/bulk/status
func (h *SubmissionHandler) UpdateSubmissionsStatus(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SubmissionIDs []string `json:"submission_ids"`
		Status        string   `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	grpcReq := &pb.UpdateSubmissionsStatusRequest{
		SubmissionIds: req.SubmissionIDs,
		Status:        req.Status,
	}

	resp, err := h.client.UpdateSubmissionsStatus(r.Context(), grpcReq)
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
