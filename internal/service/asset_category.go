package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// AssetCategoryService defines the service layer for asset categories
type AssetCategoryService interface {
	CreateAssetCategory(category *model.AssetCategory) error
	GetAssetCategoryByGUID(guid string) (*model.AssetCategory, error)
	GetAllAssetCategories() ([]*model.AssetCategory, error)
	GetAssetCategoriesByCompanyID(companyID string) ([]*model.AssetCategory, error)
	UpdateAssetCategory(category *model.AssetCategory) error
	DeleteAssetCategoryByGUID(guid string) error
}

// assetCategoryService implements AssetCategoryService
type assetCategoryService struct {
	repos *repository.Container
}

// NewAssetCategoryService creates a new asset category service
func NewAssetCategoryService(repos *repository.Container) AssetCategoryService {
	return &assetCategoryService{repos: repos}
}

func (s *assetCategoryService) CreateAssetCategory(category *model.AssetCategory) error {
	return s.repos.AssetCategoryRepository.Create(category)
}

func (s *assetCategoryService) GetAssetCategoryByGUID(guid string) (*model.AssetCategory, error) {
	return s.repos.AssetCategoryRepository.GetByGUID(guid)
}

func (s *assetCategoryService) GetAllAssetCategories() ([]*model.AssetCategory, error) {
	return s.repos.AssetCategoryRepository.GetAll()
}

func (s *assetCategoryService) GetAssetCategoriesByCompanyID(companyID string) ([]*model.AssetCategory, error) {
	return s.repos.AssetCategoryRepository.GetByCompanyID(companyID)
}

func (s *assetCategoryService) UpdateAssetCategory(category *model.AssetCategory) error {
	return s.repos.AssetCategoryRepository.Update(category)
}

func (s *assetCategoryService) DeleteAssetCategoryByGUID(guid string) error {
	return s.repos.AssetCategoryRepository.DeleteByGUID(guid)
}
