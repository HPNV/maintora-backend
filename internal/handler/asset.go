package handler

import (
	"net/http"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

// AssetHandler handles HTTP requests for assets
type AssetHandler struct {
	services *service.Container
}

// NewAssetHandler creates a new asset handler
func NewAssetHandler(services *service.Container) *AssetHandler {
	return &AssetHandler{services: services}
}

// GetAssets godoc
// @Summary Get all assets for the authenticated user's company
// @Description Returns all assets scoped to the user's company
// @Tags assets
// @Accept json
// @Produce json
// @Success 200 {array} model.Asset
// @Router /assets [get]
func (h *AssetHandler) GetAssets(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	assets, err := h.services.AssetService.GetAssetsByCompanyID(cid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assets)
}

// GetAsset godoc
// @Summary Get a single asset by ID
// @Description Returns an asset by its GUID, scoped to the user's company
// @Tags assets
// @Accept json
// @Produce json
// @Success 200 {object} model.Asset
// @Router /assets/{id} [get]
func (h *AssetHandler) GetAsset(c *gin.Context) {
	id := c.Param("id")
	companyID, _ := c.Get("companyID")

	asset, err := h.services.AssetService.GetAssetByGUID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}
	if asset == nil || asset.CompanyID != companyID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}

	c.JSON(http.StatusOK, asset)
}

// CreateAsset godoc
// @Summary Create a new asset
// @Description Creates an asset for the authenticated user's company
// @Tags assets
// @Accept json
// @Produce json
// @Success 201 {object} model.Asset
// @Router /assets [post]
func (h *AssetHandler) CreateAsset(c *gin.Context) {
	companyID, _ := c.Get("companyID")

	var asset model.Asset
	if err := c.ShouldBindJSON(&asset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Force the company_id to the authenticated user's company
	asset.CompanyID = companyID.(string)

	if err := h.services.AssetService.CreateAsset(&asset); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, asset)
}

// UpdateAsset godoc
// @Summary Update an asset
// @Description Updates an asset by ID, scoped to the user's company
// @Tags assets
// @Accept json
// @Produce json
// @Success 200 {object} model.Asset
// @Router /assets/{id} [put]
func (h *AssetHandler) UpdateAsset(c *gin.Context) {
	id := c.Param("id")
	companyID, _ := c.Get("companyID")

	existing, err := h.services.AssetService.GetAssetByGUID(id)
	if err != nil || existing == nil || existing.CompanyID != companyID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}

	var asset model.Asset
	if err := c.ShouldBindJSON(&asset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	asset.GUID = id
	asset.CompanyID = companyID.(string)

	if err := h.services.AssetService.UpdateAsset(&asset); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, asset)
}

// DeleteAsset godoc
// @Summary Delete an asset
// @Description Deletes an asset by ID, scoped to the user's company
// @Tags assets
// @Accept json
// @Produce json
// @Success 204
// @Router /assets/{id} [delete]
func (h *AssetHandler) DeleteAsset(c *gin.Context) {
	id := c.Param("id")
	companyID, _ := c.Get("companyID")

	existing, err := h.services.AssetService.GetAssetByGUID(id)
	if err != nil || existing == nil || existing.CompanyID != companyID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}

	if err := h.services.AssetService.DeleteAssetByGUID(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
