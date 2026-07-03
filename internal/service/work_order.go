package service

import (
	"errors"
	"fmt"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
)

// WorkOrderService defines the service layer for work orders.
type WorkOrderService interface {
	CreateWorkOrder(workOrder *model.WorkOrder) error
	GetWorkOrderByGUID(guid string) (*model.WorkOrder, error)
	GetWorkOrdersByCompanyID(companyID string) ([]*model.WorkOrder, error)
	GetWorkOrdersByAssignedEmployeeID(employeeID string) ([]*model.WorkOrder, error)
	GetWorkOrdersByStatus(status string) ([]*model.WorkOrder, error)
	UpdateWorkOrder(workOrder *model.WorkOrder) error
	DeleteWorkOrderByGUID(guid string) error
	UpdateWorkOrderStatus(guid, status string) error
}

// workOrderService implements WorkOrderService.
type workOrderService struct {
	repos *repository.Container
}

// NewWorkOrderService creates a new work order service.
func NewWorkOrderService(repos *repository.Container) WorkOrderService {
	return &workOrderService{repos: repos}
}

// validTransitions maps current status -> valid next statuses.
var validTransitions = map[string][]string{
	"SCHEDULED":          {"IN_PROGRESS"},
	"IN_PROGRESS":        {"WAITING_VERIFICATION"},
	"WAITING_VERIFICATION": {"REVISION_REQUIRED", "COMPLETED"},
	"REVISION_REQUIRED":  {"IN_PROGRESS"},
}

func (s *workOrderService) CreateWorkOrder(workOrder *model.WorkOrder) error {
	return s.repos.WorkOrderRepository.Create(workOrder)
}

func (s *workOrderService) GetWorkOrderByGUID(guid string) (*model.WorkOrder, error) {
	return s.repos.WorkOrderRepository.GetByGUID(guid)
}

func (s *workOrderService) GetWorkOrdersByCompanyID(companyID string) ([]*model.WorkOrder, error) {
	return s.repos.WorkOrderRepository.GetByCompanyID(companyID)
}

func (s *workOrderService) GetWorkOrdersByAssignedEmployeeID(employeeID string) ([]*model.WorkOrder, error) {
	return s.repos.WorkOrderRepository.GetByAssignedEmployeeID(employeeID)
}

func (s *workOrderService) GetWorkOrdersByStatus(status string) ([]*model.WorkOrder, error) {
	return s.repos.WorkOrderRepository.GetByStatus(status)
}

func (s *workOrderService) UpdateWorkOrder(workOrder *model.WorkOrder) error {
	return s.repos.WorkOrderRepository.Update(workOrder)
}

func (s *workOrderService) DeleteWorkOrderByGUID(guid string) error {
	return s.repos.WorkOrderRepository.DeleteByGUID(guid)
}

// UpdateWorkOrderStatus validates and transitions the work order status.
// Valid flow: SCHEDULED → IN_PROGRESS → WAITING_VERIFICATION → (REVISION_REQUIRED → IN_PROGRESS) → COMPLETED
func (s *workOrderService) UpdateWorkOrderStatus(guid, status string) error {
	workOrder, err := s.repos.WorkOrderRepository.GetByGUID(guid)
	if err != nil {
		return fmt.Errorf("work order not found: %w", err)
	}

	allowedNext, ok := validTransitions[workOrder.Status]
	if !ok {
		return errors.New("current status does not allow any transitions")
	}

	valid := false
	for _, next := range allowedNext {
		if next == status {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid status transition from %s to %s", workOrder.Status, status)
	}

	workOrder.Status = status
	return s.repos.WorkOrderRepository.Update(workOrder)
}
