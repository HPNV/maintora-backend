package handler

import (
	"net/http"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

// ChecklistResultHandler handles HTTP requests for checklist results.
type ChecklistResultHandler struct {
	services *service.Container
}

// NewChecklistResultHandler creates a new checklist result handler.
func NewChecklistResultHandler(services *service.Container) *ChecklistResultHandler {
	return &ChecklistResultHandler{services: services}
}

// GetChecklistResults returns all checklist results for a given work order.
func (h *ChecklistResultHandler) GetChecklistResults(c *gin.Context) {
	workOrderID := c.Param("id")
	if workOrderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "work_order_id is required"})
		return
	}

	results, err := h.services.ChecklistResultService.GetChecklistResultsByWorkOrderID(workOrderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, results)
}

// CreateChecklistResult creates a new checklist result.
func (h *ChecklistResultHandler) CreateChecklistResult(c *gin.Context) {
	var result model.ChecklistResult
	if err := c.ShouldBindJSON(&result); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.services.ChecklistResultService.CreateChecklistResult(&result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}

// UpdateResultStatus patches the status of a checklist result.
func (h *ChecklistResultHandler) UpdateResultStatus(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existing, err := h.services.ChecklistResultService.GetChecklistResultByGUID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "checklist result not found"})
		return
	}

	existing.Status = body.Status
	if err := h.services.ChecklistResultService.UpdateChecklistResult(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, existing)
}
