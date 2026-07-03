package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// ChecklistTemplateService defines the service layer for checklist templates.
type ChecklistTemplateService interface {
	CreateChecklistTemplate(template *model.ChecklistTemplate) error
	GetChecklistTemplateByGUID(guid string) (*model.ChecklistTemplate, error)
	GetChecklistTemplatesByMaintenanceTemplateID(maintenanceTemplateID string) ([]*model.ChecklistTemplate, error)
	GetChecklistTemplatesByCompanyID(companyID string) ([]*model.ChecklistTemplate, error)
	UpdateChecklistTemplate(template *model.ChecklistTemplate) error
	DeleteChecklistTemplateByGUID(guid string) error
}

// checklistTemplateService implements ChecklistTemplateService.
type checklistTemplateService struct {
	repos *repository.Container
}

// NewChecklistTemplateService creates a new checklist template service.
func NewChecklistTemplateService(repos *repository.Container) ChecklistTemplateService {
	return &checklistTemplateService{repos: repos}
}

func (s *checklistTemplateService) CreateChecklistTemplate(template *model.ChecklistTemplate) error {
	return s.repos.ChecklistTemplateRepository.Create(template)
}

func (s *checklistTemplateService) GetChecklistTemplateByGUID(guid string) (*model.ChecklistTemplate, error) {
	return s.repos.ChecklistTemplateRepository.GetByGUID(guid)
}

func (s *checklistTemplateService) GetChecklistTemplatesByMaintenanceTemplateID(maintenanceTemplateID string) ([]*model.ChecklistTemplate, error) {
	return s.repos.ChecklistTemplateRepository.GetByMaintenanceTemplateID(maintenanceTemplateID)
}

func (s *checklistTemplateService) GetChecklistTemplatesByCompanyID(companyID string) ([]*model.ChecklistTemplate, error) {
	return s.repos.ChecklistTemplateRepository.GetByCompanyID(companyID)
}

func (s *checklistTemplateService) UpdateChecklistTemplate(template *model.ChecklistTemplate) error {
	return s.repos.ChecklistTemplateRepository.Update(template)
}

func (s *checklistTemplateService) DeleteChecklistTemplateByGUID(guid string) error {
	return s.repos.ChecklistTemplateRepository.DeleteByGUID(guid)
}
