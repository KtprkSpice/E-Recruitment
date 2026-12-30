package handler

import (
	"encoding/json"
	"erec/m/internal/model"
	"erec/m/internal/service"
	"net/http"
)

type RoleHandler struct {
	svc *service.RoleService
}

func NewRoleHandler(svc *service.RoleService) *RoleHandler {
	return &RoleHandler{svc: svc}
}

type createRoleRequest struct {
	Name string `json:"name"`
}

type createRoleResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

func (h *RoleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	role := &model.Role{
		Name: req.Name,
	}

	if err := h.svc.Create(role); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createRoleResponse{ID: role.ID, Name: role.Name})
}
