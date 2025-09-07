package handlers

import (
	"net/http"

	"feature-flags/internal/models"
	"feature-flags/internal/service"

	"github.com/gin-gonic/gin"
)

type FeatureFlagHandler struct {
	service *service.SingleFlightFeatureFlagService
}

func NewFeatureFlagHandler(service *service.SingleFlightFeatureFlagService) *FeatureFlagHandler {
	return &FeatureFlagHandler{service: service}
}

// POST /api/v1/flags
func (h *FeatureFlagHandler) CreateFlag(c *gin.Context) {
	var req models.CreateFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	flag, err := h.service.CreateFlag(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, flag)
}

// GET /api/v1/flags/:name
func (h *FeatureFlagHandler) GetFlag(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "flag name is required"})
		return
	}

	flag, err := h.service.GetFlag(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "flag not found"})
		return
	}

	c.JSON(http.StatusOK, flag)
}

// PUT /api/v1/flags/:name
func (h *FeatureFlagHandler) UpdateFlag(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "flag name is required"})
		return
	}

	var req models.CreateFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateFlag(c.Request.Context(), name, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "flag updated successfully"})
}

// DELETE /api/v1/flags/:name
func (h *FeatureFlagHandler) DeleteFlag(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "flag name is required"})
		return
	}

	if err := h.service.DeleteFlag(c.Request.Context(), name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "flag deleted successfully"})
}

// GET /api/v1/flags
func (h *FeatureFlagHandler) ListFlags(c *gin.Context) {
	flags, err := h.service.ListFlags(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"flags": flags})
}

// POST /api/v1/flags/check
func (h *FeatureFlagHandler) CheckFlag(c *gin.Context) {
	var req models.CheckFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.IsEnabled(c.Request.Context(), req.UserID, req.Flag)
	if err != nil {
		c.JSON(http.StatusOK, result)
		return
	}

	c.JSON(http.StatusOK, result)
}
