package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// AssetLocationService defines the service layer for asset locations
type AssetLocationService interface {
	CreateAssetLocation(location *model.AssetLocation) error
	GetAssetLocationByGUID(guid string) (*model.AssetLocation, error)
	GetAllAssetLocations() ([]*model.AssetLocation, error)
	GetAssetLocationsByCompanyID(companyID string) ([]*model.AssetLocation, error)
	UpdateAssetLocation(location *model.AssetLocation) error
	DeleteAssetLocationByGUID(guid string) error
}

// assetLocationService implements AssetLocationService
type assetLocationService struct {
	repos *repository.Container
}

// NewAssetLocationService creates a new asset location service
func NewAssetLocationService(repos *repository.Container) AssetLocationService {
	return &assetLocationService{repos: repos}
}

func (s *assetLocationService) CreateAssetLocation(location *model.AssetLocation) error {
	return s.repos.AssetLocationRepository.Create(location)
}

func (s *assetLocationService) GetAssetLocationByGUID(guid string) (*model.AssetLocation, error) {
	return s.repos.AssetLocationRepository.GetByGUID(guid)
}

func (s *assetLocationService) GetAllAssetLocations() ([]*model.AssetLocation, error) {
	return s.repos.AssetLocationRepository.GetAll()
}

func (s *assetLocationService) GetAssetLocationsByCompanyID(companyID string) ([]*model.AssetLocation, error) {
	return s.repos.AssetLocationRepository.GetByCompanyID(companyID)
}

func (s *assetLocationService) UpdateAssetLocation(location *model.AssetLocation) error {
	return s.repos.AssetLocationRepository.Update(location)
}

func (s *assetLocationService) DeleteAssetLocationByGUID(guid string) error {
	return s.repos.AssetLocationRepository.DeleteByGUID(guid)
}
