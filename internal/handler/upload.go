package handler

import (
	"net/http"

	"github.com/HPNV/maintora_backend/internal/storage"
	"github.com/gin-gonic/gin"
)

// UploadHandler handles file uploads
type UploadHandler struct {
	storage *storage.SupabaseStorage
}

// NewUploadHandler creates a new upload handler
func NewUploadHandler(s *storage.SupabaseStorage) *UploadHandler {
	return &UploadHandler{storage: s}
}

// UploadAssetImage godoc
// @Summary Upload an image for an asset
// @Description Upload an image file to Supabase Storage and set it as the asset's image
// @Tags upload
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Image file"
// @Success 200 {object} map[string]string
// @Router /upload/asset-image [post]
func (h *UploadHandler) UploadAssetImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	url, err := h.storage.Upload(file, header)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": url})
}
