package service

import (
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var ErrUserCredentialsRequired = errors.New("email and password are required")

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Create(user *model.User) error {
	user.Email = strings.TrimSpace(user.Email)
	if user.Email == "" || user.Password == "" {
		return ErrUserCredentialsRequired
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)
	return s.repo.CreateWithApplicantRole(user)
}
