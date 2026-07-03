package handler

import (
	"net/http"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

// AssetCategoryHandler handles HTTP requests for asset categories
type AssetCategoryHandler struct {
	services *service.Container
}

// NewAssetCategoryHandler creates a new asset category handler
func NewAssetCategoryHandler(services *service.Container) *AssetCategoryHandler {
	return &AssetCategoryHandler{services: services}
}

// GetAssetCategories returns all categories for the authenticated user's company
func (h *AssetCategoryHandler) GetAssetCategories(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	categories, err := h.services.AssetCategoryService.GetAssetCategoriesByCompanyID(cid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, categories)
}

// CreateAssetCategory creates a new asset category
func (h *AssetCategoryHandler) CreateAssetCategory(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	var req struct {
		Name        string  `json:"name" binding:"required"`
		Description *string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cat := &model.AssetCategory{
		CompanyID: cid,
		Name:      req.Name,
		Description: req.Description,
	}

	if err := h.services.AssetCategoryService.CreateAssetCategory(cat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, cat)
}
