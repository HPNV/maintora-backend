package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

type AssetCategoryRepository interface {
	Create(category *model.AssetCategory) error
	GetByGUID(guid string) (*model.AssetCategory, error)
	GetAll() ([]*model.AssetCategory, error)
	GetByCompanyID(companyID string) ([]*model.AssetCategory, error)
	Update(category *model.AssetCategory) error
	DeleteByGUID(guid string) error
}

type assetCategoryRepository struct {
	db *gorm.DB
}

func NewAssetCategoryRepository(db *gorm.DB) AssetCategoryRepository {
	return &assetCategoryRepository{db: db}
}

func (r *assetCategoryRepository) Create(category *model.AssetCategory) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(category).Error
}

func (r *assetCategoryRepository) GetByGUID(guid string) (*model.AssetCategory, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var category model.AssetCategory
	err := r.db.Where("guid = ?", guid).First(&category).Error
	return &category, err
}

func (r *assetCategoryRepository) GetAll() ([]*model.AssetCategory, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var categories []*model.AssetCategory
	err := r.db.Find(&categories).Error
	return categories, err
}

func (r *assetCategoryRepository) GetByCompanyID(companyID string) ([]*model.AssetCategory, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var categories []*model.AssetCategory
	err := r.db.Where("company_id = ?", companyID).Find(&categories).Error
	return categories, err
}

func (r *assetCategoryRepository) Update(category *model.AssetCategory) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(category).Error
}

func (r *assetCategoryRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("guid = ?", guid).Delete(&model.AssetCategory{}).Error
}
