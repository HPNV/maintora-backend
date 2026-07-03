package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

// WorkOrderRepository defines the contract for work order data access.
type WorkOrderRepository interface {
	Create(workOrder *model.WorkOrder) error
	GetByGUID(guid string) (*model.WorkOrder, error)
	GetByCompanyID(companyID string) ([]*model.WorkOrder, error)
	GetByAssignedEmployeeID(employeeID string) ([]*model.WorkOrder, error)
	GetByStatus(status string) ([]*model.WorkOrder, error)
	Update(workOrder *model.WorkOrder) error
	DeleteByGUID(guid string) error
}

// workOrderRepository implements WorkOrderRepository using GORM.
type workOrderRepository struct {
	db *gorm.DB
}

// NewWorkOrderRepository creates a new work order repository.
func NewWorkOrderRepository(db *gorm.DB) WorkOrderRepository {
	return &workOrderRepository{db: db}
}

func (r *workOrderRepository) Create(workOrder *model.WorkOrder) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(workOrder).Error
}

func (r *workOrderRepository) GetByGUID(guid string) (*model.WorkOrder, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var workOrder model.WorkOrder
	if err := r.db.Where("id = ?", guid).First(&workOrder).Error; err != nil {
		return nil, err
	}
	return &workOrder, nil
}

func (r *workOrderRepository) GetByCompanyID(companyID string) ([]*model.WorkOrder, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var workOrders []*model.WorkOrder
	if err := r.db.Where("company_id = ?", companyID).Find(&workOrders).Error; err != nil {
		return nil, err
	}
	return workOrders, nil
}

func (r *workOrderRepository) GetByAssignedEmployeeID(employeeID string) ([]*model.WorkOrder, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var workOrders []*model.WorkOrder
	if err := r.db.Where("assigned_employee_id = ?", employeeID).Find(&workOrders).Error; err != nil {
		return nil, err
	}
	return workOrders, nil
}

func (r *workOrderRepository) GetByStatus(status string) ([]*model.WorkOrder, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var workOrders []*model.WorkOrder
	if err := r.db.Where("status = ?", status).Find(&workOrders).Error; err != nil {
		return nil, err
	}
	return workOrders, nil
}

func (r *workOrderRepository) Update(workOrder *model.WorkOrder) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(workOrder).Error
}

func (r *workOrderRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("id = ?", guid).Delete(&model.WorkOrder{}).Error
}
