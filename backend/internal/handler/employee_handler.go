package handler

import (
	"encoding/json"
	"erec/m/internal/model"
	"erec/m/internal/service"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type EmployeeHandler struct {
	svc *service.EmployeeService
}

func NewEmployeeHandler(svc *service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{svc: svc}
}

type EmployeeRequest struct {
	Fullname string `json:"fullname"`
	Phone string `json:"phone"`
	Phone2 string `json:"phone2"`
	Address string `json:"address"`
	BirthDate time.Time `json:"birth_date"`
	UserID uint `json:"user_id"`
	DepartmentID uint `json:"department_id"`
	PositionID uint `json:"position_id"`
}

type EmployeeUpdateRequest struct {
	Fullname string `json:"fullname"`
	Phone string `json:"phone"`
	Phone2 string `json:"phone2"`
	Address string `json:"address"`
	BirthDate time.Time `json:"birth_date"`
	DepartmentID uint `json:"department_id"`
	PositionID uint `json:"position_id"`
}

func(h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req EmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body request", http.StatusBadRequest)
		return
	}

	employee := &model.Employee{
		Fullname: req.Fullname,
		Phone: req.Phone,
		Phone2: req.Phone2,
		Address: req.Address,
		BirthDate: req.BirthDate,
		UserID: req.UserID,
		DepartmentID: req.DepartmentID,
		PositionID: req.PositionID,
	}
	if err := h.svc.Create(employee); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, employee)
}

func(h *EmployeeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10,64)
	if err != nil {
		http.Error(w, "Invalid employee id", http.StatusBadRequest) 
		return
	}

	employee, err := h.svc.GetByID(uint(id))
	if errors.Is(err, service.ErrEmployeeNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "failed to get employee", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, employee)
}

func(h *EmployeeHandler) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10,64)
	if err != nil || id == 0 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	var req EmployeeUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body Request", http.StatusBadRequest)
		return
	}

	if req.Fullname == "" || req.Phone == "" || req.Phone2 == "" {
		http.Error(w, "Fill the filed", http.StatusBadRequest)
		return
	}

	if req.Phone != "" && req.Phone == req.Phone2 {
		http.Error(w, "Phone must be diffrent", http.StatusBadRequest)
		return
	}

	employee := &model.Employee{
		ID: uint(id),
		Fullname: req.Fullname,
		Phone: req.Phone,
		Phone2: req.Phone2,
		Address: req.Address,
		BirthDate: req.BirthDate,
		DepartmentID: req.DepartmentID,
		PositionID: req.PositionID,
	}

	updated, err := h.svc.UpdateEmployee(employee)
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

func(h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Invalid employee id", http.StatusBadRequest)
		return
	}
	deleted, err := h.svc.Delete(uint(id))
	if err != nil {
		http.Error(w, "failed to delete employee", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.NotFound(w, r)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}