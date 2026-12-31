package handler

import (
	"encoding/json"
	"erec/m/internal/model"
	"erec/m/internal/service"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type CandidateHandler struct {
	svc *service.CandidateService
}

func NewCandidateHandler(svc *service.CandidateService) *CandidateHandler {
	return &CandidateHandler{svc: svc}
}

type candidateRequest struct {
	UserID uint `json:"user_id"`
	Fullname string `json:"fullname"`
	Phone string `json:"phone"`
	Phone2 string `json:"phone2"`
	Address string `json:"address"`
	BirthDate time.Time `json:"birth_date"`
}

type candidateUpdateRequest struct {
	Fullname string `json:"fullname"`
	Phone string `json:"phone"`
	Phone2 string `json:"phone2"`
	Address string `json:"address"`
	BirthDate time.Time `json:"birth_date"`
}

func(h *CandidateHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req candidateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body request", http.StatusBadRequest)
		return
	}

	candidate := &model.Candidate{
		UserID: req.UserID,
		Fullname: req.Fullname,
		Phone: req.Phone,
		Phone2: req.Phone2,
		Address: req.Address,
		BirthDate: req.BirthDate,
	}
	if err := h.svc.Create(candidate); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, candidate)
}

func (h *CandidateHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	candidate, err := h.svc.GetByID(uint(id))
	if err != nil {
		http.Error(w, "failrd to get candidate", http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, candidate)
}

func (h *CandidateHandler) UpdateCandidate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "invalid candidate id", http.StatusBadRequest)
		return
	}
	var req candidateUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body request", http.StatusBadRequest)
		return
	}
	if req.Fullname == "" {
		http.Error(w, "fullname is required", http.StatusBadRequest)
		return
	}
	if req.Phone == "" && req.Phone2 == req.Phone {
		http.Error(w, "phone number must not be same", http.StatusBadRequest)
		return
	}

	candidate := &model.Candidate{
		ID: uint(id),
		Fullname: req.Fullname,
		Phone: req.Phone,
		Phone2: req.Phone2,
		Address: req.Address,
		BirthDate: req.BirthDate,
	}
	updated, err := h.svc.UpdateCandidate(candidate)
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

func (h *CandidateHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}
	deleted, err := h.svc.Delete(uint(id))
	if err != nil {
		http.Error(w, "Failrd to delete candidate", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}