package service

import (
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"errors"
)

var errUserRoleIDsRequired = errors.New("user ID and role ID are required")

type UserRoleService struct {
	repo *repository.UserRoleRepository
}

func NewUserRoleService(repo *repository.UserRoleRepository) *UserRoleService {
	return &UserRoleService{repo: repo}
}

func (s *UserRoleService) Create(userRole *model.UserRole) error {
	if userRole.UserID == 0 || userRole.RoleID == 0 {
		return errUserRoleIDsRequired
	}
	return s.repo.Create(userRole)
}

func (s *UserRoleService) ListByUserID(userID uint) ([]model.UserRole, error) {
	if userID == 0 {
		return nil, errUserRoleIDsRequired
	}
	return s.repo.ListByUserID(userID)
}

func (s *UserRoleService) UpdateRole(id, roleID uint) (bool, error) {
	if id == 0 || roleID == 0 {
		return false, errUserRoleIDsRequired
	}
	return s.repo.UpdateRole(id, roleID)
}

func (s *UserRoleService) Delete(id uint) (bool, error) {
	if id == 0 {
		return false, errUserRoleIDsRequired
	}
	return s.repo.Delete(id)
}
