package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

type AssetRepository interface {
	Create(asset *model.Asset) error
	GetByGUID(guid string) (*model.Asset, error)
	GetAll() ([]*model.Asset, error)
	GetByCompanyID(companyID string) ([]*model.Asset, error)
	Update(asset *model.Asset) error
	DeleteByGUID(guid string) error
}

type assetRepository struct {
	db *gorm.DB
}

func NewAssetRepository(db *gorm.DB) AssetRepository {
	return &assetRepository{db: db}
}

func (r *assetRepository) Create(asset *model.Asset) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(asset).Error
}

func (r *assetRepository) GetByGUID(guid string) (*model.Asset, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var asset model.Asset
	err := r.db.Preload("Category").Preload("Location").Where("id = ?", guid).First(&asset).Error
	if err != nil {
		return &asset, err
	}
	r.populateVirtual(&asset)
	return &asset, err
}

func (r *assetRepository) GetAll() ([]*model.Asset, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var assets []*model.Asset
	err := r.db.Preload("Category").Preload("Location").Find(&assets).Error
	if err != nil {
		return assets, err
	}
	for _, a := range assets {
		r.populateVirtual(a)
	}
	return assets, err
}

func (r *assetRepository) GetByCompanyID(companyID string) ([]*model.Asset, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var assets []*model.Asset
	err := r.db.Preload("Category").Preload("Location").Where("company_id = ?", companyID).Find(&assets).Error
	if err != nil {
		return assets, err
	}
	for _, a := range assets {
		r.populateVirtual(a)
	}
	return assets, err
}

func (r *assetRepository) Update(asset *model.Asset) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(asset).Error
}

func (r *assetRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("id = ?", guid).Delete(&model.Asset{}).Error
}

func (r *assetRepository) populateVirtual(asset *model.Asset) {
	if asset.Category != nil {
		asset.CategoryName = asset.Category.Name
	}
	if asset.Location != nil {
		asset.LocationName = asset.Location.Name
	}
}
