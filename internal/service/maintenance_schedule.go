package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// MaintenanceScheduleService defines the service layer for maintenance schedules
type MaintenanceScheduleService interface {
	CreateMaintenanceSchedule(schedule *model.MaintenanceSchedule) error
	GetMaintenanceScheduleByGUID(guid string) (*model.MaintenanceSchedule, error)
	GetAllMaintenanceSchedules() ([]*model.MaintenanceSchedule, error)
	GetMaintenanceSchedulesByCompanyID(companyID string) ([]*model.MaintenanceSchedule, error)
	GetMaintenanceSchedulesByAssetID(assetID string) ([]*model.MaintenanceSchedule, error)
	UpdateMaintenanceSchedule(schedule *model.MaintenanceSchedule) error
	DeleteMaintenanceScheduleByGUID(guid string) error
}

// maintenanceScheduleService implements MaintenanceScheduleService
type maintenanceScheduleService struct {
	repos *repository.Container
}

// NewMaintenanceScheduleService creates a new maintenance schedule service
func NewMaintenanceScheduleService(repos *repository.Container) MaintenanceScheduleService {
	return &maintenanceScheduleService{repos: repos}
}

func (s *maintenanceScheduleService) CreateMaintenanceSchedule(schedule *model.MaintenanceSchedule) error {
	return s.repos.MaintenanceScheduleRepository.Create(schedule)
}

func (s *maintenanceScheduleService) GetMaintenanceScheduleByGUID(guid string) (*model.MaintenanceSchedule, error) {
	return s.repos.MaintenanceScheduleRepository.GetByGUID(guid)
}

func (s *maintenanceScheduleService) GetAllMaintenanceSchedules() ([]*model.MaintenanceSchedule, error) {
	return s.repos.MaintenanceScheduleRepository.GetAll()
}

func (s *maintenanceScheduleService) GetMaintenanceSchedulesByCompanyID(companyID string) ([]*model.MaintenanceSchedule, error) {
	return s.repos.MaintenanceScheduleRepository.GetByCompanyID(companyID)
}

func (s *maintenanceScheduleService) GetMaintenanceSchedulesByAssetID(assetID string) ([]*model.MaintenanceSchedule, error) {
	return s.repos.MaintenanceScheduleRepository.GetByAssetID(assetID)
}

func (s *maintenanceScheduleService) UpdateMaintenanceSchedule(schedule *model.MaintenanceSchedule) error {
	return s.repos.MaintenanceScheduleRepository.Update(schedule)
}

func (s *maintenanceScheduleService) DeleteMaintenanceScheduleByGUID(guid string) error {
	return s.repos.MaintenanceScheduleRepository.DeleteByGUID(guid)
}
