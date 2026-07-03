package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

// ChecklistTemplateRepository defines the contract for checklist template data access.
type ChecklistTemplateRepository interface {
	Create(template *model.ChecklistTemplate) error
	GetByGUID(guid string) (*model.ChecklistTemplate, error)
	GetByMaintenanceTemplateID(maintenanceTemplateID string) ([]*model.ChecklistTemplate, error)
	GetByCompanyID(companyID string) ([]*model.ChecklistTemplate, error)
	Update(template *model.ChecklistTemplate) error
	DeleteByGUID(guid string) error
}

// checklistTemplateRepository implements ChecklistTemplateRepository using GORM.
type checklistTemplateRepository struct {
	db *gorm.DB
}

// NewChecklistTemplateRepository creates a new checklist template repository.
func NewChecklistTemplateRepository(db *gorm.DB) ChecklistTemplateRepository {
	return &checklistTemplateRepository{db: db}
}

func (r *checklistTemplateRepository) Create(template *model.ChecklistTemplate) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(template).Error
}

func (r *checklistTemplateRepository) GetByGUID(guid string) (*model.ChecklistTemplate, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var template model.ChecklistTemplate
	if err := r.db.Where("id = ?", guid).First(&template).Error; err != nil {
		return nil, err
	}
	return &template, nil
}

func (r *checklistTemplateRepository) GetByMaintenanceTemplateID(maintenanceTemplateID string) ([]*model.ChecklistTemplate, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var templates []*model.ChecklistTemplate
	if err := r.db.Where("maintenance_template_id = ?", maintenanceTemplateID).Find(&templates).Error; err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *checklistTemplateRepository) GetByCompanyID(companyID string) ([]*model.ChecklistTemplate, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var templates []*model.ChecklistTemplate
	// Join through maintenance_schedule_templates to scope by company
	if err := r.db.
		Joins("JOIN maintenance_schedule_templates mst ON mst.id = checklist_templates.maintenance_template_id").
		Where("mst.company_id = ?", companyID).
		Find(&templates).Error; err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *checklistTemplateRepository) Update(template *model.ChecklistTemplate) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(template).Error
}

func (r *checklistTemplateRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("id = ?", guid).Delete(&model.ChecklistTemplate{}).Error
}
