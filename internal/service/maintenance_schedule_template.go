package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// MaintenanceScheduleTemplateService defines the service layer for maintenance schedule templates
type MaintenanceScheduleTemplateService interface {
	CreateMaintenanceScheduleTemplate(template *model.MaintenanceScheduleTemplate) error
	GetMaintenanceScheduleTemplateByGUID(guid string) (*model.MaintenanceScheduleTemplate, error)
	GetAllMaintenanceScheduleTemplates() ([]*model.MaintenanceScheduleTemplate, error)
	GetMaintenanceScheduleTemplatesByCompanyID(companyID string) ([]*model.MaintenanceScheduleTemplate, error)
	UpdateMaintenanceScheduleTemplate(template *model.MaintenanceScheduleTemplate) error
	DeleteMaintenanceScheduleTemplateByGUID(guid string) error
}

// maintenanceScheduleTemplateService implements MaintenanceScheduleTemplateService
type maintenanceScheduleTemplateService struct {
	repos *repository.Container
}

// NewMaintenanceScheduleTemplateService creates a new maintenance schedule template service
func NewMaintenanceScheduleTemplateService(repos *repository.Container) MaintenanceScheduleTemplateService {
	return &maintenanceScheduleTemplateService{repos: repos}
}

func (s *maintenanceScheduleTemplateService) CreateMaintenanceScheduleTemplate(template *model.MaintenanceScheduleTemplate) error {
	return s.repos.MaintenanceScheduleTemplateRepository.Create(template)
}

func (s *maintenanceScheduleTemplateService) GetMaintenanceScheduleTemplateByGUID(guid string) (*model.MaintenanceScheduleTemplate, error) {
	return s.repos.MaintenanceScheduleTemplateRepository.GetByGUID(guid)
}

func (s *maintenanceScheduleTemplateService) GetAllMaintenanceScheduleTemplates() ([]*model.MaintenanceScheduleTemplate, error) {
	return s.repos.MaintenanceScheduleTemplateRepository.GetAll()
}

func (s *maintenanceScheduleTemplateService) GetMaintenanceScheduleTemplatesByCompanyID(companyID string) ([]*model.MaintenanceScheduleTemplate, error) {
	return s.repos.MaintenanceScheduleTemplateRepository.GetByCompanyID(companyID)
}

func (s *maintenanceScheduleTemplateService) UpdateMaintenanceScheduleTemplate(template *model.MaintenanceScheduleTemplate) error {
	return s.repos.MaintenanceScheduleTemplateRepository.Update(template)
}

func (s *maintenanceScheduleTemplateService) DeleteMaintenanceScheduleTemplateByGUID(guid string) error {
	return s.repos.MaintenanceScheduleTemplateRepository.DeleteByGUID(guid)
}
