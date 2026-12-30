package handler

import (
	"encoding/json"
	"erec/m/internal/model"
	"erec/m/internal/service"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type DepartmentHandler struct {
	svc *service.DepartmentService
}

func NewDepartmentHandler(svc *service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{svc: svc}
}

type departmentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ManagerID   uint   `json:"manager_id"`
}

func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req departmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body request", http.StatusBadRequest)
		return
	}

	department := &model.Department{
		Name:        req.Name,
		Description: req.Description,
		ManagerID:   req.ManagerID,
	}
	if err := h.svc.Create(department); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, department)
}

func (h *DepartmentHandler) ListDepartmentByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}
	departments, err := h.svc.ListDepartmentByID(&model.Department{ID: uint(id)})
	if err != nil {
		http.Error(w, "Failrd to get department", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, departments)
}

func (h *DepartmentHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10,64)
	if err != nil || id == 0 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}
	var req departmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}
	updated, err := h.svc.UpdateDepartment(&model.Department{ID: uint(id)})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !updated {
		http.NotFound(w,r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h* DepartmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10,64)
	if err != nil || id == 0 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	deleted, err := h.svc.Delete(uint(id))
	if err != nil {
		http.Error(w, "Failed to delete department", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.NotFound(w,r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
