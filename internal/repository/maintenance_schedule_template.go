package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

type MaintenanceScheduleTemplateRepository interface {
	Create(template *model.MaintenanceScheduleTemplate) error
	GetByGUID(guid string) (*model.MaintenanceScheduleTemplate, error)
	GetAll() ([]*model.MaintenanceScheduleTemplate, error)
	GetByCompanyID(companyID string) ([]*model.MaintenanceScheduleTemplate, error)
	Update(template *model.MaintenanceScheduleTemplate) error
	DeleteByGUID(guid string) error
}

type maintenanceScheduleTemplateRepository struct {
	db *gorm.DB
}

func NewMaintenanceScheduleTemplateRepository(db *gorm.DB) MaintenanceScheduleTemplateRepository {
	return &maintenanceScheduleTemplateRepository{db: db}
}

func (r *maintenanceScheduleTemplateRepository) Create(template *model.MaintenanceScheduleTemplate) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(template).Error
}

func (r *maintenanceScheduleTemplateRepository) GetByGUID(guid string) (*model.MaintenanceScheduleTemplate, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var template model.MaintenanceScheduleTemplate
	err := r.db.Where("guid = ?", guid).First(&template).Error
	return &template, err
}

func (r *maintenanceScheduleTemplateRepository) GetAll() ([]*model.MaintenanceScheduleTemplate, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var templates []*model.MaintenanceScheduleTemplate
	err := r.db.Find(&templates).Error
	return templates, err
}

func (r *maintenanceScheduleTemplateRepository) GetByCompanyID(companyID string) ([]*model.MaintenanceScheduleTemplate, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var templates []*model.MaintenanceScheduleTemplate
	err := r.db.Where("company_id = ?", companyID).Find(&templates).Error
	return templates, err
}

func (r *maintenanceScheduleTemplateRepository) Update(template *model.MaintenanceScheduleTemplate) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(template).Error
}

func (r *maintenanceScheduleTemplateRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("guid = ?", guid).Delete(&model.MaintenanceScheduleTemplate{}).Error
}
