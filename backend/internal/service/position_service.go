package service

import (
	"database/sql"
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"errors"
	"strings"
)

var errPositionIDRequired = errors.New("Position id is required")
var errPositionCodeRequired = errors.New("Position Code is required")
var ErrPositionNotFound = errors.New("position not found")
var errPositionFieldRequired = errors.New("Position Field is required")
var errPositionNameRequired = errors.New("Position Name is required")
var errPositionUpdateFieldsRequired = errors.New("position ID, department ID, and name are required")

type PositionService struct {
	repo *repository.PositionRepository
}

func NewPositionService(repo *repository.PositionRepository) *PositionService {
	return &PositionService{repo: repo}
}

func (s *PositionService) Create(position *model.Position) error {
	position.Name = strings.TrimSpace(position.Name)
	if position.Name == "" {
		return errPositionNameRequired
	}
	return s.repo.Create(position)
}

func (s *PositionService) GetByID(id uint) (*model.Position, error) {
	if id == 0 {
		return nil, errPositionFieldRequired
	}
	position, err := s.repo.GetByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPositionNotFound
	}
	return position, err
}

func (s *PositionService) UpdatePosition(position *model.Position) (bool, error) {
	position.Name = strings.TrimSpace(position.Name)
	if position.Name == "" || position.ID == 0 || position.DepartmentID == 0 {
		return false, errPositionUpdateFieldsRequired
	}
	return s.repo.UpdatePosition(position)
}

func(s *PositionService) Delete(id uint) (bool, error) {
	if id ==  0 {
		return false, errPositionIDRequired
	}
	return s.repo.Delete(id)
}