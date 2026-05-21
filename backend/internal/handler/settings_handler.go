package handler

import (
	"errors"
	"net/http"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/service"

	"github.com/gin-gonic/gin"
)

type SettingsHandler struct {
	svc     service.SettingsService
	rackSvc service.RackService
}

func NewSettingsHandler(svc service.SettingsService, rackSvc service.RackService) *SettingsHandler {
	return &SettingsHandler{svc: svc, rackSvc: rackSvc}
}

// GET /api/settings
func (h *SettingsHandler) GetSettings(c *gin.Context) {
	settings, err := h.svc.GetSettings(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, settings)
}

// PUT /api/settings
func (h *SettingsHandler) UpdateSettings(c *gin.Context) {
	var req model.SettingsUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, buildValidationError(err))
		return
	}

	settings, err := h.svc.UpdateSettings(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusUnprocessableEntity, model.ValidationError{
				Error:  "VALIDATION_ERROR",
				Issues: []model.ValidationIssue{{Path: "warnTempThreshold", Message: err.Error()}},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, settings)
}

// POST /api/settings/rotate-all-keys
func (h *SettingsHandler) RotateAllAPIKeys(c *gin.Context) {
	result, err := h.rackSvc.RotateAllAPIKeys(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
