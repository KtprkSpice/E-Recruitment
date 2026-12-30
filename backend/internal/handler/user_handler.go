package handler

import (
	"encoding/json"
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"erec/m/internal/service"
	"errors"
	"net/http"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

type createUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user := &model.User{Email: req.Email, Password: req.Password}
	if err := h.svc.Create(user); err != nil {
		if errors.Is(err, repository.ErrApplicantRoleNotFound) {
			http.Error(w, "default applicant role is not configured", http.StatusInternalServerError)
			return
		}
		if errors.Is(err, service.ErrUserCredentialsRequired) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}
