package handler

import (
	"net/http"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

// ChecklistTemplateHandler handles HTTP requests for checklist templates.
type ChecklistTemplateHandler struct {
	services *service.Container
}

// NewChecklistTemplateHandler creates a new checklist template handler.
func NewChecklistTemplateHandler(services *service.Container) *ChecklistTemplateHandler {
	return &ChecklistTemplateHandler{services: services}
}

// GetByMaintenanceTemplateID returns checklist templates for a given maintenance template ID.
// Uses the "maintenance_template_id" query parameter.
func (h *ChecklistTemplateHandler) GetByMaintenanceTemplateID(c *gin.Context) {
	maintenanceTemplateID := c.Query("maintenance_template_id")
	if maintenanceTemplateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "maintenance_template_id query parameter is required"})
		return
	}

	templates, err := h.services.ChecklistTemplateService.GetChecklistTemplatesByMaintenanceTemplateID(maintenanceTemplateID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, templates)
}

// Create creates a new checklist template.
func (h *ChecklistTemplateHandler) Create(c *gin.Context) {
	var template model.ChecklistTemplate
	if err := c.ShouldBindJSON(&template); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.services.ChecklistTemplateService.CreateChecklistTemplate(&template); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, template)
}
