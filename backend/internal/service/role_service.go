package service

import (
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"errors"
)

var errRoleNameRequired = errors.New("role name is required")

type RoleService struct {
	repo *repository.RoleRepository
}

func NewRoleService(repo *repository.RoleRepository) *RoleService {
	return &RoleService{repo: repo}
}

func (s *RoleService) Create(role *model.Role) error {
	// Validasi bisnis: nama role tidak boleh kosong
	if role.Name == "" {
		return errRoleNameRequired
	}

	return s.repo.Create(role)
}
