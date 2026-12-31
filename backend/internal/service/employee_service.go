package service

import (
	"database/sql"
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"errors"
	"strings"
)

var errEmployeeIDRequired = errors.New("Employee id is required")
var errEmployeeFullnameRequired = errors.New("Fullname is required")
var errEmployeeDepartmentAndPositionIDRequired = errors.New("Department id And Postiion id is required")
var ErrEmployeeNotFound = errors.New("employee not found")
var ErrEmployeePhoneShouldNotSame = errors.New("Phone and Phone number 2 must be diffrent")

type EmployeeService struct {
	repo *repository.EmployeeRepository
}

func NewEmployeeService(repo *repository.EmployeeRepository) *EmployeeService {
	return &EmployeeService{repo: repo}
}

func(s *EmployeeService) Create(employee *model.Employee) error {
	employee.Fullname = strings.TrimSpace(employee.Fullname)
	if employee.Fullname == "" {
		return errEmployeeFullnameRequired
	}
	if employee.DepartmentID == 0 || employee.PositionID == 0 {
		return errEmployeeDepartmentAndPositionIDRequired
	}
	return s.repo.Create(employee)
}

func(s *EmployeeService) GetByID(id uint) (*model.Employee, error) {
	if id == 0 {
		return nil, errEmployeeIDRequired
	}
	employee, err := s.repo.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEmployeeNotFound
	}
	return employee, err
}

func(s *EmployeeService) UpdateEmployee(employee *model.Employee) (bool, error) {
	employee.Fullname = strings.TrimSpace(employee.Fullname)
	employee.Phone = strings.TrimSpace(employee.Phone)
	employee.Phone2 = strings.TrimSpace(employee.Phone2)
	if employee.PositionID == 0 || employee.DepartmentID == 0 {
		return false, errEmployeeDepartmentAndPositionIDRequired
	}
	if employee.Phone != "" && employee.Phone == employee.Phone2 {
		return false,ErrEmployeePhoneShouldNotSame
	}
	return s.repo.UpdateEmployee(employee)
}

func(s *EmployeeService) Delete(id uint) (bool, error) {
	if id == 0 {
		return false, errEmployeeIDRequired
	}
	return s.repo.Delete(id)
 }