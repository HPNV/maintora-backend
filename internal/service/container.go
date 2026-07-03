package service

import (
	"time"

	"github.com/HPNV/maintora_backend/internal/repository"
)

// Container holds all service instances
type Container struct {
	UserService                        UserService
	EmployeeService                    EmployeeService
	AssetService                       AssetService
	CompanyService                     CompanyService
	AssetCategoryService               AssetCategoryService
	AssetLocationService               AssetLocationService
	MaintenanceScheduleService         MaintenanceScheduleService
	MaintenanceScheduleTemplateService MaintenanceScheduleTemplateService
	WorkOrderService                   WorkOrderService
	ChecklistResultService             ChecklistResultService
	ChecklistTemplateService           ChecklistTemplateService
}

// NewContainer creates a new service container with all services initialized
func NewContainer(repos *repository.Container, jwtSecret string, tokenExpiry time.Duration) *Container {
	return &Container{
		UserService:                        NewUserService(repos, jwtSecret, tokenExpiry),
		EmployeeService:                    NewEmployeeService(repos),
		AssetService:                       NewAssetService(repos),
		CompanyService:                     NewCompanyService(repos),
		AssetCategoryService:               NewAssetCategoryService(repos),
		AssetLocationService:               NewAssetLocationService(repos),
		MaintenanceScheduleService:         NewMaintenanceScheduleService(repos),
		MaintenanceScheduleTemplateService: NewMaintenanceScheduleTemplateService(repos),
		WorkOrderService:                   NewWorkOrderService(repos),
		ChecklistResultService:             NewChecklistResultService(repos),
		ChecklistTemplateService:           NewChecklistTemplateService(repos),
	}
}
