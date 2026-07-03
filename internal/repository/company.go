package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

// CompanyRepository defines the contract for company operations
type CompanyRepository interface {
	Create(company *model.Company) error
	GetByGUID(guid string) (*model.Company, error)
	GetAll() ([]*model.Company, error)
	Update(company *model.Company) error
	DeleteByGUID(guid string) error
}

type companyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return &companyRepository{db: db}
}

func (r *companyRepository) Create(company *model.Company) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(company).Error
}

func (r *companyRepository) GetByGUID(guid string) (*model.Company, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var company model.Company
	err := r.db.Where("guid = ?", guid).First(&company).Error
	return &company, err
}

func (r *companyRepository) GetAll() ([]*model.Company, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var companies []*model.Company
	err := r.db.Find(&companies).Error
	return companies, err
}

func (r *companyRepository) Update(company *model.Company) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(company).Error
}

func (r *companyRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("guid = ?", guid).Delete(&model.Company{}).Error
}
