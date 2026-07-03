package service

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// EmployeeService defines the service layer for employees
type EmployeeService interface {
	CreateEmployee(employee *model.Employee) error
	GetEmployeeByGUID(guid string) (*model.Employee, error)
	GetEmployeeByUserID(userID string) (*model.Employee, error)
	GetAllEmployees() ([]*model.Employee, error)
	GetEmployeesByCompanyID(companyID string) ([]*model.Employee, error)
	UpdateEmployee(employee *model.Employee) error
	DeleteEmployeeByGUID(guid string) error
}

// employeeService implements EmployeeService
type employeeService struct {
	repos *repository.Container
}

// NewEmployeeService creates a new employee service
func NewEmployeeService(repos *repository.Container) EmployeeService {
	return &employeeService{repos: repos}
}

func (s *employeeService) CreateEmployee(employee *model.Employee) error {
	_, err := s.repos.EmployeeRepository.Create(employee)
	return err
}

func (s *employeeService) GetEmployeeByGUID(guid string) (*model.Employee, error) {
	return s.repos.EmployeeRepository.GetByGUID(guid)
}

func (s *employeeService) GetEmployeeByUserID(userID string) (*model.Employee, error) {
	return s.repos.EmployeeRepository.GetByUserID(userID)
}

func (s *employeeService) GetAllEmployees() ([]*model.Employee, error) {
	return s.repos.EmployeeRepository.GetAll()
}

func (s *employeeService) GetEmployeesByCompanyID(companyID string) ([]*model.Employee, error) {
	return s.repos.EmployeeRepository.GetByCompanyID(companyID)
}

func (s *employeeService) UpdateEmployee(employee *model.Employee) error {
	return s.repos.EmployeeRepository.Update(employee)
}

func (s *employeeService) DeleteEmployeeByGUID(guid string) error {
	return s.repos.EmployeeRepository.DeleteByGUID(guid)
}
