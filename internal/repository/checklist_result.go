package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

// ChecklistResultRepository defines the contract for checklist result data access.
type ChecklistResultRepository interface {
	Create(result *model.ChecklistResult) error
	GetByGUID(guid string) (*model.ChecklistResult, error)
	GetByWorkOrderID(workOrderID string) ([]*model.ChecklistResult, error)
	Update(result *model.ChecklistResult) error
	DeleteByGUID(guid string) error
}

// checklistResultRepository implements ChecklistResultRepository using GORM.
type checklistResultRepository struct {
	db *gorm.DB
}

// NewChecklistResultRepository creates a new checklist result repository.
func NewChecklistResultRepository(db *gorm.DB) ChecklistResultRepository {
	return &checklistResultRepository{db: db}
}

func (r *checklistResultRepository) Create(result *model.ChecklistResult) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(result).Error
}

func (r *checklistResultRepository) GetByGUID(guid string) (*model.ChecklistResult, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var result model.ChecklistResult
	if err := r.db.Where("id = ?", guid).First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *checklistResultRepository) GetByWorkOrderID(workOrderID string) ([]*model.ChecklistResult, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var results []*model.ChecklistResult
	if err := r.db.Where("work_order_id = ?", workOrderID).Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *checklistResultRepository) Update(result *model.ChecklistResult) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(result).Error
}

func (r *checklistResultRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("id = ?", guid).Delete(&model.ChecklistResult{}).Error
}
