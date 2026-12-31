package service

import (
	"erec/m/internal/model"
	"erec/m/internal/repository"
	"errors"
	"strings"
)

var errCandidateFieldRequired = errors.New("Candidate fields are required")
var errPhoneMatch = errors.New("Phone number must not match")

type CandidateService struct {
	repo *repository.CandidateRepository
}

func NewCandidateService(repo *repository.CandidateRepository) *CandidateService {
	return &CandidateService{repo: repo}
}

func(s *CandidateService) Create(candidate *model.Candidate) error {
	candidate.Fullname = strings.TrimSpace(candidate.Fullname)
	candidate.Phone = strings.TrimSpace(candidate.Phone)
	candidate.Phone2 = strings.TrimSpace(candidate.Phone2)
	if candidate.Fullname == "" {
		return errCandidateFieldRequired
	}

	if candidate.Phone != "" && candidate.Phone == candidate.Phone2 {
		return errPhoneMatch
	}

	return s.repo.Create(candidate)
}

func (s *CandidateService) GetByID(id uint) (*model.Candidate, error) {
	if id == 0 {
		return  nil, errCandidateFieldRequired
	}

	candidate, err := s.repo.GetByID(id)
	return candidate, err
}

func (s *CandidateService) UpdateCandidate(candidate *model.Candidate) (bool, error) {
	candidate.Fullname = strings.TrimSpace(candidate.Fullname)
	candidate.Phone = strings.TrimSpace(candidate.Phone)
	candidate.Phone2 = strings.TrimSpace(candidate.Phone2)
	if candidate.Fullname == "" {
		return false,  errCandidateFieldRequired
	}

	if candidate.Phone != "" && candidate.Phone == candidate.Phone2 {
		return false, errPhoneMatch
	}

	return s.repo.UpdateCandidate(candidate)
}

func (s *CandidateService) Delete(id uint) (bool, error) {
	if id == 0 {
		return false, errCandidateFieldRequired
	}
	return s.repo.Delete(id)
}