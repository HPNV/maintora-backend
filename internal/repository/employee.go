package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

// EmployeeRepository defines the contract for employee data access.
type EmployeeRepository interface {
	Create(employee *model.Employee) (*model.Employee, error)
	GetByGUID(guid string) (*model.Employee, error)
	GetByUserID(userID string) (*model.Employee, error)
	GetAll() ([]*model.Employee, error)
	GetByCompanyID(companyID string) ([]*model.Employee, error)
	Update(employee *model.Employee) error
	DeleteByGUID(guid string) error
}

// employeeRepository implements EmployeeRepository using GORM.
type employeeRepository struct {
	db *gorm.DB
}

// NewEmployeeRepository creates a new employee repository.
func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

// Create creates a new employee.
func (r *employeeRepository) Create(employee *model.Employee) (*model.Employee, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	if err := r.db.Create(employee).Error; err != nil {
		return nil, err
	}
	return employee, nil
}

// GetByGUID returns an employee by its ID.
func (r *employeeRepository) GetByGUID(guid string) (*model.Employee, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var employee model.Employee
	if err := r.db.Where("id = ?", guid).First(&employee).Error; err != nil {
		return nil, err
	}
	return &employee, nil
}

// GetByUserID returns an employee by the associated user ID.
func (r *employeeRepository) GetByUserID(userID string) (*model.Employee, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var employee model.Employee
	if err := r.db.Where("user_id = ?", userID).First(&employee).Error; err != nil {
		return nil, err
	}
	return &employee, nil
}

// GetAll returns all employees.
func (r *employeeRepository) GetAll() ([]*model.Employee, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var employees []*model.Employee
	if err := r.db.Find(&employees).Error; err != nil {
		return nil, err
	}
	return employees, nil
}

// GetByCompanyID returns employees scoped to a company.
func (r *employeeRepository) GetByCompanyID(companyID string) ([]*model.Employee, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var employees []*model.Employee
	if err := r.db.Where("company_id = ?", companyID).Find(&employees).Error; err != nil {
		return nil, err
	}
	return employees, nil
}

// Update updates an existing employee.
func (r *employeeRepository) Update(employee *model.Employee) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(employee).Error
}

// DeleteByGUID deletes an employee by its ID.
func (r *employeeRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("id = ?", guid).Delete(&model.Employee{}).Error
}