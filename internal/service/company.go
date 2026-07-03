package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// CompanyService defines the service layer for companies
type CompanyService interface {
	CreateCompany(company *model.Company) error
	GetCompanyByGUID(guid string) (*model.Company, error)
	GetAllCompanies() ([]*model.Company, error)
	UpdateCompany(company *model.Company) error
	DeleteCompanyByGUID(guid string) error
}

// companyService implements CompanyService
type companyService struct {
	repos *repository.Container
}

// NewCompanyService creates a new company service
func NewCompanyService(repos *repository.Container) CompanyService {
	return &companyService{repos: repos}
}

func (s *companyService) CreateCompany(company *model.Company) error {
	return s.repos.CompanyRepository.Create(company)
}

func (s *companyService) GetCompanyByGUID(guid string) (*model.Company, error) {
	return s.repos.CompanyRepository.GetByGUID(guid)
}

func (s *companyService) GetAllCompanies() ([]*model.Company, error) {
	return s.repos.CompanyRepository.GetAll()
}

func (s *companyService) UpdateCompany(company *model.Company) error {
	return s.repos.CompanyRepository.Update(company)
}

func (s *companyService) DeleteCompanyByGUID(guid string) error {
	return s.repos.CompanyRepository.DeleteByGUID(guid)
}
