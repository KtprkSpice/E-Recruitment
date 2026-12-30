package service

import (
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"errors"
	"strings"
)

var errDepartmentNameRequired = errors.New("department name is required")
var errDepartmentFieldsRequired = errors.New("department fields are required")

type DepartmentService struct {
	repo *repository.DepartmentReppository
}

func NewDepartmentService(repo *repository.DepartmentReppository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) Create(department *model.Department) error {
	department.Name = strings.TrimSpace(department.Name)
	if department.Name == "" {
		return errDepartmentNameRequired
	}
	return s.repo.Create(department)
}

func (s *DepartmentService) ListDepartmentByID(department *model.Department) ([]model.Department, error) {
	if department.ID == 0 || department.Code == "" {
		return nil, errDepartmentFieldsRequired
	}
	return s.repo.ListDepartmentByID(department.ID)
}

func (s *DepartmentService) UpdateDepartment(department *model.Department) (bool, error) {
	if department.ID == 0 || department.Code == "" || department.ManagerID == 0 {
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
