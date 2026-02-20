package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/remake/shared/pb"
)

// FormHandler handles form-related HTTP requests
type FormHandler struct {
	client pb.FormServiceClient
}

// NewFormHandler creates a new form handler
func NewFormHandler(client pb.FormServiceClient) *FormHandler {
	return &FormHandler{client: client}
}

// GetForm handles GET /api/v1/forms/{id}
func (h *FormHandler) GetForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.GetForm(r.Context(), &pb.GetFormRequest{Id: id})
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
		"form":    resp.Form,
	})
}

// ListForms handles GET /api/v1/forms
func (h *FormHandler) ListForms(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 32)
	search := r.URL.Query().Get("search")
	statusStr := r.URL.Query().Get("status")
	category := r.URL.Query().Get("category")

	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 10
	}

	status := pb.FormStatus_FORM_STATUS_UNSPECIFIED
	if statusStr != "" {
		if val, ok := pb.FormStatus_value[statusStr]; ok {
			status = pb.FormStatus(val)
		}
	}

	resp, err := h.client.ListForms(r.Context(), &pb.ListFormsRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
		Search:   search,
		Status:   status,
		Category: category,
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
		"forms":       resp.Forms,
		"total":       resp.Total,
		"page":        resp.Page,
		"page_size":   resp.PageSize,
		"total_pages": resp.TotalPages,
	})
}

// CreateForm handles POST /api/v1/forms
func (h *FormHandler) CreateForm(w http.ResponseWriter, r *http.Request) {
	var req pb.CreateFormRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	resp, err := h.client.CreateForm(r.Context(), &req)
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
		"form":    resp.Form,
	})
}

// UpdateForm handles PUT /api/v1/forms/{id}
func (h *FormHandler) UpdateForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req pb.UpdateFormRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}
	req.Id = id

	resp, err := h.client.UpdateForm(r.Context(), &req)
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
		"form":    resp.Form,
	})
}

// DeleteForm handles DELETE /api/v1/forms/{id}
func (h *FormHandler) DeleteForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.DeleteForm(r.Context(), &pb.DeleteFormRequest{Id: id})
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

// PublishForm handles POST /api/v1/forms/{id}/publish
func (h *FormHandler) PublishForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	req := &pb.PublishFormRequest{Id: id}
	if r.Body != nil {
		json.NewDecoder(r.Body).Decode(req)
	}

	resp, err := h.client.PublishForm(r.Context(), req)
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
		"form":    resp.Form,
	})
}

// UnpublishForm handles POST /api/v1/forms/{id}/unpublish
func (h *FormHandler) UnpublishForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.UnpublishForm(r.Context(), &pb.GetFormRequest{Id: id})
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !resp.Success {
		respondError(w, http.StatusBadRequest, resp.Message)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetFormContent handles GET /api/v1/forms/{id}/content
func (h *FormHandler) GetFormContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	resp, err := h.client.GetFormContent(r.Context(), &pb.GetFormRequest{Id: id})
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
		"form":    resp.Form,
	})
}

// CloneForm handles POST /api/v1/forms/{id}/clone
func (h *FormHandler) CloneForm(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	req := &pb.CloneFormRequest{Id: id}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		req.NewTitle = "Copy of Form"
	}

	resp, err := h.client.CloneForm(r.Context(), req)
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
		"form":    resp.Form,
	})
}

// GetFormAnalytics handles GET /api/v1/forms/{id}/analytics
func (h *FormHandler) GetFormAnalytics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	startDate, _ := strconv.ParseInt(r.URL.Query().Get("start_date"), 10, 64)
	endDate, _ := strconv.ParseInt(r.URL.Query().Get("end_date"), 10, 64)
	interval := r.URL.Query().Get("interval")

	if interval == "" {
		interval = "day"
	}

	resp, err := h.client.GetFormAnalytics(r.Context(), &pb.GetAnalyticsRequest{
		FormId:    id,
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
