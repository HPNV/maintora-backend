package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// AssetService defines the service layer for assets
type AssetService interface {
	CreateAsset(asset *model.Asset) error
	GetAssetByGUID(guid string) (*model.Asset, error)
	GetAllAssets() ([]*model.Asset, error)
	GetAssetsByCompanyID(companyID string) ([]*model.Asset, error)
	UpdateAsset(asset *model.Asset) error
	DeleteAssetByGUID(guid string) error
}

// assetService implements AssetService
type assetService struct {
	repos *repository.Container
}

// NewAssetService creates a new asset service
func NewAssetService(repos *repository.Container) AssetService {
	return &assetService{repos: repos}
}

func (s *assetService) CreateAsset(asset *model.Asset) error {
	return s.repos.AssetRepository.Create(asset)
}

func (s *assetService) GetAssetByGUID(guid string) (*model.Asset, error) {
	return s.repos.AssetRepository.GetByGUID(guid)
}

func (s *assetService) GetAllAssets() ([]*model.Asset, error) {
	return s.repos.AssetRepository.GetAll()
}

func (s *assetService) GetAssetsByCompanyID(companyID string) ([]*model.Asset, error) {
	return s.repos.AssetRepository.GetByCompanyID(companyID)
}

func (s *assetService) UpdateAsset(asset *model.Asset) error {
	return s.repos.AssetRepository.Update(asset)
}

func (s *assetService) DeleteAssetByGUID(guid string) error {
	return s.repos.AssetRepository.DeleteByGUID(guid)
}
