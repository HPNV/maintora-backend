package handler

import (
	"net/http"
	"time"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

// WorkOrderHandler handles HTTP requests for work orders.
type WorkOrderHandler struct {
	services *service.Container
}

// NewWorkOrderHandler creates a new work order handler.
func NewWorkOrderHandler(services *service.Container) *WorkOrderHandler {
	return &WorkOrderHandler{services: services}
}

// GetWorkOrders returns all work orders for the authenticated user's company.
func (h *WorkOrderHandler) GetWorkOrders(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	workOrders, err := h.services.WorkOrderService.GetWorkOrdersByCompanyID(cid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workOrders)
}

// GetMyWorkOrders returns work orders assigned to the employee linked to the authenticated user.
func (h *WorkOrderHandler) GetMyWorkOrders(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid, ok := userID.(string)
	if !ok || uid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user context missing"})
		return
	}

	// Find employee by user_id
	employee, err := h.services.EmployeeService.GetEmployeeByUserID(uid)
	if err != nil || employee == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "employee not found for user"})
		return
	}

	workOrders, err := h.services.WorkOrderService.GetWorkOrdersByAssignedEmployeeID(employee.GUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workOrders)
}

// GetWorkOrder returns a single work order by ID, scoped to the user's company.
func (h *WorkOrderHandler) GetWorkOrder(c *gin.Context) {
	id := c.Param("id")
	companyID, _ := c.Get("companyID")

	workOrder, err := h.services.WorkOrderService.GetWorkOrderByGUID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "work order not found"})
		return
	}
	if workOrder == nil || workOrder.CompanyID != companyID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work order not found"})
		return
	}

	c.JSON(http.StatusOK, workOrder)
}

// CreateWorkOrder creates a new work order for the authenticated user's company.
func (h *WorkOrderHandler) CreateWorkOrder(c *gin.Context) {
	companyID, _ := c.Get("companyID")

	var workOrder model.WorkOrder
	if err := c.ShouldBindJSON(&workOrder); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Force the company_id to the authenticated user's company
	workOrder.CompanyID = companyID.(string)

	if err := h.services.WorkOrderService.CreateWorkOrder(&workOrder); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, workOrder)
}

// UpdateWorkOrderStatus patches the status of a work order.
func (h *WorkOrderHandler) UpdateWorkOrderStatus(c *gin.Context) {
	id := c.Param("id")
	companyID, _ := c.Get("companyID")

	// Verify work order exists and belongs to company
	existing, err := h.services.WorkOrderService.GetWorkOrderByGUID(id)
	if err != nil || existing == nil || existing.CompanyID != companyID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work order not found"})
		return
	}

	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.services.WorkOrderService.UpdateWorkOrderStatus(id, body.Status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, _ := h.services.WorkOrderService.GetWorkOrderByGUID(id)
	c.JSON(http.StatusOK, updated)
}

// SubmitWorkOrder submits a work order for verification.
func (h *WorkOrderHandler) SubmitWorkOrder(c *gin.Context) {
	id := c.Param("id")
	companyID, _ := c.Get("companyID")

	existing, err := h.services.WorkOrderService.GetWorkOrderByGUID(id)
	if err != nil || existing == nil || existing.CompanyID != companyID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work order not found"})
		return
	}

	now := time.Now()
	if existing.StartedAt == nil {
		existing.StartedAt = &now
	}
	existing.CompletedAt = &now
	existing.Status = "WAITING_VERIFICATION"

	if err := h.services.WorkOrderService.UpdateWorkOrder(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, existing)
}

// VerifyWorkOrder verifies and completes a work order.
func (h *WorkOrderHandler) VerifyWorkOrder(c *gin.Context) {
	id := c.Param("id")
	companyID, _ := c.Get("companyID")
	userID, _ := c.Get("userID")

	existing, err := h.services.WorkOrderService.GetWorkOrderByGUID(id)
	if err != nil || existing == nil || existing.CompanyID != companyID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work order not found"})
		return
	}

	now := time.Now()
	existing.Status = "COMPLETED"
	existing.VerifiedAt = &now
	if uid, ok := userID.(string); ok {
		emp, err := h.services.EmployeeService.GetEmployeeByUserID(uid)
		if err == nil && emp != nil {
			existing.VerifiedByID = &emp.GUID
		}
	}

	if err := h.services.WorkOrderService.UpdateWorkOrder(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, existing)
}

// RequestRevision marks a work order as needing revision and updates checklist results.
func (h *WorkOrderHandler) RequestRevision(c *gin.Context) {
	id := c.Param("id")
	companyID, _ := c.Get("companyID")

	existing, err := h.services.WorkOrderService.GetWorkOrderByGUID(id)
	if err != nil || existing == nil || existing.CompanyID != companyID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "work order not found"})
		return
	}

	var body struct {
		Items []struct {
			ChecklistResultID string `json:"checklist_result_id"`
			Notes             string `json:"notes"`
		} `json:"items"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existing.Status = "REVISION_REQUIRED"
	if err := h.services.WorkOrderService.UpdateWorkOrder(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update each referenced checklist result with revision notes
	for _, item := range body.Items {
		if item.ChecklistResultID == "" {
			continue
		}
		result, err := h.services.ChecklistResultService.GetChecklistResultByGUID(item.ChecklistResultID)
		if err != nil || result == nil {
			continue
		}
		noteText := item.Notes
		result.Notes = &noteText
		_ = h.services.ChecklistResultService.UpdateChecklistResult(result)
	}

	c.JSON(http.StatusOK, existing)
}
