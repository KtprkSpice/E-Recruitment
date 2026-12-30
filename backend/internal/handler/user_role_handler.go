package handler

import (
	"encoding/json"
	"erec/m/internal/model"
	"erec/m/internal/service"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type UserRoleHandler struct {
	svc *service.UserRoleService
}

func NewUserRoleHandler(svc *service.UserRoleService) *UserRoleHandler {
	return &UserRoleHandler{svc: svc}
}

type userRoleRequest struct {
	RoleID uint `json:"role_id"`
}

func (h *UserRoleHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseUint(chi.URLParam(r, "userID"), 10, 64)
	if err != nil || userID == 0 {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}
	var req userRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	userRole := &model.UserRole{UserID: uint(userID), RoleID: req.RoleID}
	if err := h.svc.Create(userRole); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, userRole)
}

func (h *UserRoleHandler) ListByUserID(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseUint(chi.URLParam(r, "userID"), 10, 64)
	if err != nil || userID == 0 {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}
	userRoles, err := h.svc.ListByUserID(uint(userID))
	if err != nil {
		http.Error(w, "failed to get user roles", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, userRoles)
}

func (h *UserRoleHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "userRoleID"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "invalid user-role ID", http.StatusBadRequest)
		return
	}
	var req userRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	updated, err := h.svc.UpdateRole(uint(id), req.RoleID)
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

func (h *UserRoleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "userRoleID"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "invalid user-role ID", http.StatusBadRequest)
		return
	}
	deleted, err := h.svc.Delete(uint(id))
	if err != nil {
		http.Error(w, "failed to delete user role", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

