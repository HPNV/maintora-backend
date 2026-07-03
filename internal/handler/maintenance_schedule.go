package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

// MaintenanceScheduleHandler handles HTTP requests for maintenance schedules
type MaintenanceScheduleHandler struct {
	services *service.Container
}

// NewMaintenanceScheduleHandler creates a new maintenance schedule handler
func NewMaintenanceScheduleHandler(services *service.Container) *MaintenanceScheduleHandler {
	return &MaintenanceScheduleHandler{services: services}
}

// GetMaintenanceSchedules returns all schedules for a specific asset
func (h *MaintenanceScheduleHandler) GetMaintenanceSchedules(c *gin.Context) {
	assetID := c.Param("id")
	if assetID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "asset ID is required"})
		return
	}

	schedules, err := h.services.MaintenanceScheduleService.GetMaintenanceSchedulesByAssetID(assetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, schedules)
}

type PartItem struct {
	Title         string `json:"title" binding:"required"`
	Description   string `json:"description"`
	RequiredPhoto bool   `json:"required_photo"`
}

type CreateScheduleRequest struct {
	AssetID            string     `json:"asset_id" binding:"required"`
	StartDate          string     `json:"start_date" binding:"required"`
	Frequency          string     `json:"frequency" binding:"required"` // DAILY, WEEKLY, MONTHLY, YEARLY
	IntervalValue      int        `json:"interval_value" binding:"required,min=1"`
	AssignedEmployeeID string     `json:"assigned_employee_id"`
	Parts              []PartItem `json:"parts"`
}

// CreateMaintenanceSchedule creates a new maintenance schedule
func (h *MaintenanceScheduleHandler) CreateMaintenanceSchedule(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, err := time.Parse(time.RFC3339, req.StartDate)
	if err != nil {
		startDate, err = time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format, use ISO 8601"})
			return
		}
	}

	// Calculate next due date based on frequency
	nextDue := startDate
	switch req.Frequency {
	case "DAILY":
		nextDue = startDate.AddDate(0, 0, req.IntervalValue)
	case "WEEKLY":
		nextDue = startDate.AddDate(0, 0, 7*req.IntervalValue)
	case "MONTHLY":
		nextDue = startDate.AddDate(0, req.IntervalValue, 0)
	case "YEARLY":
		nextDue = startDate.AddDate(req.IntervalValue, 0, 0)
	}

	// Find or use a default template ID
	templates, err := h.services.MaintenanceScheduleTemplateService.GetMaintenanceScheduleTemplatesByCompanyID(cid)
	var templateID string
	if err == nil && len(templates) > 0 {
		templateID = templates[0].GUID
	}

	// Fetch asset name for the work order title
	assetName := ""
	asset, err := h.services.AssetService.GetAssetByGUID(req.AssetID)
	if err == nil && asset != nil {
		assetName = asset.Name
	} else {
		assetName = req.AssetID
	}

	schedule := &model.MaintenanceSchedule{
		CompanyID:             cid,
		AssetID:               req.AssetID,
		MaintenanceTemplateID: templateID,
		NextDueDate:           nextDue,
		StartDate:             startDate,
		IsActive:              true,
	}

	if req.AssignedEmployeeID != "" {
		schedule.AssignedEmployeeID = &req.AssignedEmployeeID
	}

	if err := h.services.MaintenanceScheduleService.CreateMaintenanceSchedule(schedule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create work order
	workOrder := &model.WorkOrder{
		CompanyID:   cid,
		AssetID:     req.AssetID,
		ScheduleID:  &schedule.GUID,
		Title:       fmt.Sprintf("Maintenance: %s", assetName),
		Priority:    "MEDIUM",
		Status:      "SCHEDULED",
		ScheduledDate: startDate,
	}

	if req.AssignedEmployeeID != "" {
		workOrder.AssignedEmployeeID = &req.AssignedEmployeeID
	}

	if err := h.services.WorkOrderService.CreateWorkOrder(workOrder); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// For each part, create a ChecklistTemplate and ChecklistResult
	type returnedPart struct {
		Title         string `json:"title"`
		Description   string `json:"description,omitempty"`
		RequiredPhoto bool   `json:"required_photo"`
	}
	var returnedParts []returnedPart

	for _, part := range req.Parts {
		// Create checklist template
		ct := &model.ChecklistTemplate{
			MaintenanceTemplateID: templateID,
			Title:                 part.Title,
			RequiredPhoto:         part.RequiredPhoto,
		}
		if part.Description != "" {
			ct.Description = &part.Description
		}

		if err := h.services.ChecklistTemplateService.CreateChecklistTemplate(ct); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to create checklist template: %v", err)})
			return
		}

		// Create checklist result linked to work order
		cr := &model.ChecklistResult{
			WorkOrderID:         workOrder.GUID,
			ChecklistTemplateID: ct.GUID,
			Status:              "PENDING",
		}

		if err := h.services.ChecklistResultService.CreateChecklistResult(cr); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to create checklist result: %v", err)})
			return
		}

		returnedParts = append(returnedParts, returnedPart{
			Title:         part.Title,
			Description:   part.Description,
			RequiredPhoto: part.RequiredPhoto,
		})
	}

	c.JSON(http.StatusCreated, gin.H{
		"schedule":   schedule,
		"work_order": workOrder,
		"parts":      returnedParts,
	})
}
