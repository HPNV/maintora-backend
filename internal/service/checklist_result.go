package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// ChecklistResultService defines the service layer for checklist results.
type ChecklistResultService interface {
	CreateChecklistResult(result *model.ChecklistResult) error
	GetChecklistResultByGUID(guid string) (*model.ChecklistResult, error)
	GetChecklistResultsByWorkOrderID(workOrderID string) ([]*model.ChecklistResult, error)
	UpdateChecklistResult(result *model.ChecklistResult) error
	DeleteChecklistResultByGUID(guid string) error
}

// checklistResultService implements ChecklistResultService.
type checklistResultService struct {
	repos *repository.Container
}

// NewChecklistResultService creates a new checklist result service.
func NewChecklistResultService(repos *repository.Container) ChecklistResultService {
	return &checklistResultService{repos: repos}
}

func (s *checklistResultService) CreateChecklistResult(result *model.ChecklistResult) error {
	return s.repos.ChecklistResultRepository.Create(result)
}

func (s *checklistResultService) GetChecklistResultByGUID(guid string) (*model.ChecklistResult, error) {
	return s.repos.ChecklistResultRepository.GetByGUID(guid)
}

func (s *checklistResultService) GetChecklistResultsByWorkOrderID(workOrderID string) ([]*model.ChecklistResult, error) {
	return s.repos.ChecklistResultRepository.GetByWorkOrderID(workOrderID)
}

func (s *checklistResultService) UpdateChecklistResult(result *model.ChecklistResult) error {
	return s.repos.ChecklistResultRepository.Update(result)
}

func (s *checklistResultService) DeleteChecklistResultByGUID(guid string) error {
	return s.repos.ChecklistResultRepository.DeleteByGUID(guid)
}
