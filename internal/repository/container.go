package repository

import (
	"gorm.io/gorm"
)

// Container holds all repository instances
type Container struct {
	UserRepository                   UserRepository
	EmployeeRepository               EmployeeRepository
	AssetRepository                  AssetRepository
	CompanyRepository                CompanyRepository
	AssetCategoryRepository          AssetCategoryRepository
	AssetLocationRepository          AssetLocationRepository
	MaintenanceScheduleRepository    MaintenanceScheduleRepository
	MaintenanceScheduleTemplateRepository MaintenanceScheduleTemplateRepository
	WorkOrderRepository              WorkOrderRepository
	ChecklistResultRepository        ChecklistResultRepository
	ChecklistTemplateRepository      ChecklistTemplateRepository
}

// NewContainer creates a new repository container with all repositories initialized
func NewContainer(db *gorm.DB) *Container {
	return &Container{
		UserRepository:                   NewUserRepository(db),
		EmployeeRepository:               NewEmployeeRepository(db),
		AssetRepository:                  NewAssetRepository(db),
		CompanyRepository:                NewCompanyRepository(db),
		AssetCategoryRepository:          NewAssetCategoryRepository(db),
		AssetLocationRepository:          NewAssetLocationRepository(db),
		MaintenanceScheduleRepository:    NewMaintenanceScheduleRepository(db),
		MaintenanceScheduleTemplateRepository: NewMaintenanceScheduleTemplateRepository(db),
		WorkOrderRepository:              NewWorkOrderRepository(db),
		ChecklistResultRepository:        NewChecklistResultRepository(db),
		ChecklistTemplateRepository:      NewChecklistTemplateRepository(db),
	}
}

// GetDB returns the underlying database connection from any repository
func (c *Container) GetDB() *gorm.DB {
	if userRepo, ok := c.UserRepository.(interface{ GetDB() *gorm.DB }); ok {
		return userRepo.GetDB()
	}
	return nil
}
