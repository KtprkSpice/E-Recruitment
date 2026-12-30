package handler

import (
	"encoding/json"
	"erec/m/internal/model"
	"erec/m/internal/service"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type PositionHandler struct {
	svc *service.PositionService
}

func NewPositionHander(svc *service.PositionService) *PositionHandler {
	return &PositionHandler{svc: svc}
}

type positionRequest struct {
	DepartmentID uint   `json:"department_id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
}

func (h *PositionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req positionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body Request", http.StatusBadRequest)
		return
	}

	position := &model.Position{
		DepartmentID: req.DepartmentID,
		Name:         req.Name,
		Description:  req.Description,
	}
	if err := h.svc.Create(position); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, position)
}

func (h *PositionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Invalid position id", http.StatusBadRequest)
		return
	}
	position, err := h.svc.GetByID(uint(id))
	if errors.Is(err, service.ErrPositionNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to get position", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, position)
}

func (h *PositionHandler) UpdatePosition(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req positionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.DepartmentID == 0 {
		http.Error(w, "name and department_id are required", http.StatusBadRequest)
		return
	}

	position := &model.Position{
		ID:           uint(id),
		DepartmentID: req.DepartmentID,
		Name:         req.Name,
		Description:  req.Description,
	}

	updated, err := h.svc.UpdatePosition(position)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !updated {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func(h *PositionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid position ID", http.StatusBadRequest)
		return
	}

	deleted, err := h.svc.Delete(uint(id))
	if err != nil {
		http.Error(w, "Failrd to delete Postion", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}