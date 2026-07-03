package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

type AssetLocationRepository interface {
	Create(location *model.AssetLocation) error
	GetByGUID(guid string) (*model.AssetLocation, error)
	GetAll() ([]*model.AssetLocation, error)
	GetByCompanyID(companyID string) ([]*model.AssetLocation, error)
	Update(location *model.AssetLocation) error
	DeleteByGUID(guid string) error
}

type assetLocationRepository struct {
	db *gorm.DB
}

func NewAssetLocationRepository(db *gorm.DB) AssetLocationRepository {
	return &assetLocationRepository{db: db}
}

func (r *assetLocationRepository) Create(location *model.AssetLocation) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(location).Error
}

func (r *assetLocationRepository) GetByGUID(guid string) (*model.AssetLocation, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var location model.AssetLocation
	err := r.db.Where("guid = ?", guid).First(&location).Error
	return &location, err
}

func (r *assetLocationRepository) GetAll() ([]*model.AssetLocation, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var locations []*model.AssetLocation
	err := r.db.Find(&locations).Error
	return locations, err
}

func (r *assetLocationRepository) GetByCompanyID(companyID string) ([]*model.AssetLocation, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var locations []*model.AssetLocation
	err := r.db.Where("company_id = ?", companyID).Find(&locations).Error
	return locations, err
}

func (r *assetLocationRepository) Update(location *model.AssetLocation) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(location).Error
}

func (r *assetLocationRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("guid = ?", guid).Delete(&model.AssetLocation{}).Error
}
