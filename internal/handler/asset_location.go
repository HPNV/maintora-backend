package handler

import (
	"net/http"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

// AssetLocationHandler handles HTTP requests for asset locations
type AssetLocationHandler struct {
	services *service.Container
}

// NewAssetLocationHandler creates a new asset location handler
func NewAssetLocationHandler(services *service.Container) *AssetLocationHandler {
	return &AssetLocationHandler{services: services}
}

// GetAssetLocations returns all locations for the authenticated user's company
func (h *AssetLocationHandler) GetAssetLocations(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	locations, err := h.services.AssetLocationService.GetAssetLocationsByCompanyID(cid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, locations)
}

// CreateAssetLocation creates a new asset location
func (h *AssetLocationHandler) CreateAssetLocation(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	var req struct {
		Name        string  `json:"name" binding:"required"`
		Building    *string `json:"building"`
		Floor       *string `json:"floor"`
		Room        *string `json:"room"`
		Description *string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	loc := &model.AssetLocation{
		CompanyID:   cid,
		Name:        req.Name,
		Building:    req.Building,
		Floor:       req.Floor,
		Room:        req.Room,
		Description: req.Description,
	}

	if err := h.services.AssetLocationService.CreateAssetLocation(loc); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, loc)
}
