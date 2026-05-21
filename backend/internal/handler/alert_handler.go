package handler

import (
	"errors"
	"net/http"
	"strconv"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/service"

	"github.com/gin-gonic/gin"
)

type AlertHandler struct {
	svc service.AlertService
}

func NewAlertHandler(svc service.AlertService) *AlertHandler {
	return &AlertHandler{svc: svc}
}

// GET /api/alerts
func (h *AlertHandler) ListAlerts(c *gin.Context) {
	resolved := false
	if v := c.Query("resolved"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			resolved = b
		}
	}

	alerts, err := h.svc.ListAlerts(c.Request.Context(), c.Query("severity"), c.Query("rackId"), resolved)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, alerts)
}

// PATCH /api/alerts/:alertId/resolve
func (h *AlertHandler) ResolveAlert(c *gin.Context) {
	alertID := c.Param("alertId")
	alert, err := h.svc.ResolveAlert(c.Request.Context(), alertID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.NotFoundError{Error: "NOT_FOUND", Message: "Alert " + alertID + " does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, alert)
}
