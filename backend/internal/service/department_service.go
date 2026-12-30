package service

import (
	"database/sql"
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"errors"
	"strings"
)

var errDepartmentNameRequired = errors.New("department name is required")
var errDepartmentFieldsRequired = errors.New("department fields are required")
var ErrDepartmentNotFound = errors.New("department not found")

type DepartmentService struct {
	repo *repository.DepartmentRepository
}

func NewDepartmentService(repo *repository.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) Create(department *model.Department) error {
	department.Name = strings.TrimSpace(department.Name)
	if department.Name == "" {
		return errDepartmentNameRequired
	}
	return s.repo.Create(department)
}

func (s *DepartmentService) GetByID(id uint) (*model.Department, error) {
	if id == 0 {
		return nil, errDepartmentFieldsRequired
	}
	department, err := s.repo.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDepartmentNotFound
	}
	return department, err
}

func (s *DepartmentService) UpdateDepartment(department *model.Department) (bool, error) {
	department.Name = strings.TrimSpace(department.Name)
	if department.ID == 0 || department.Name == "" {
		return false, errDepartmentFieldsRequired
	}
	return s.repo.UpdateDepartment(department)
}

func (s *DepartmentService) Delete(id uint) (bool, error) {
	if id == 0 {
		return false, errDepartmentFieldsRequired
	}
	return s.repo.Delete(id)
}
