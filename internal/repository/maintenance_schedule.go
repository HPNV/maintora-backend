package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

type MaintenanceScheduleRepository interface {
	Create(schedule *model.MaintenanceSchedule) error
	GetByGUID(guid string) (*model.MaintenanceSchedule, error)
	GetAll() ([]*model.MaintenanceSchedule, error)
	GetByCompanyID(companyID string) ([]*model.MaintenanceSchedule, error)
	GetByAssetID(assetID string) ([]*model.MaintenanceSchedule, error)
	Update(schedule *model.MaintenanceSchedule) error
	DeleteByGUID(guid string) error
}

type maintenanceScheduleRepository struct {
	db *gorm.DB
}

func NewMaintenanceScheduleRepository(db *gorm.DB) MaintenanceScheduleRepository {
	return &maintenanceScheduleRepository{db: db}
}

func (r *maintenanceScheduleRepository) Create(schedule *model.MaintenanceSchedule) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(schedule).Error
}

func (r *maintenanceScheduleRepository) GetByGUID(guid string) (*model.MaintenanceSchedule, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var schedule model.MaintenanceSchedule
	err := r.db.Where("guid = ?", guid).First(&schedule).Error
	return &schedule, err
}

func (r *maintenanceScheduleRepository) GetAll() ([]*model.MaintenanceSchedule, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var schedules []*model.MaintenanceSchedule
	err := r.db.Find(&schedules).Error
	return schedules, err
}

func (r *maintenanceScheduleRepository) GetByCompanyID(companyID string) ([]*model.MaintenanceSchedule, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var schedules []*model.MaintenanceSchedule
	err := r.db.Where("company_id = ?", companyID).Find(&schedules).Error
	return schedules, err
}

func (r *maintenanceScheduleRepository) GetByAssetID(assetID string) ([]*model.MaintenanceSchedule, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var schedules []*model.MaintenanceSchedule
	err := r.db.Where("asset_id = ?", assetID).Find(&schedules).Error
	return schedules, err
}

func (r *maintenanceScheduleRepository) Update(schedule *model.MaintenanceSchedule) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(schedule).Error
}

func (r *maintenanceScheduleRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("guid = ?", guid).Delete(&model.MaintenanceSchedule{}).Error
}
