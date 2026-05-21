package handler

import (
	"errors"
	"net/http"
	"strconv"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/service"

	"github.com/gin-gonic/gin"
)

type TelemetryHandler struct {
	svc service.TelemetryService
}

func NewTelemetryHandler(svc service.TelemetryService) *TelemetryHandler {
	return &TelemetryHandler{svc: svc}
}

// GET /api/telemetry/latest — latest reading for all racks
func (h *TelemetryHandler) GetLatestAll(c *gin.Context) {
	data, err := h.svc.GetLatestAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

// GET /api/racks/:rackId/telemetry
func (h *TelemetryHandler) GetTelemetry(c *gin.Context) {
	rackID := c.Param("rackId")

	windowSecs := 80
	if v := c.Query("window"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 10 && n <= 86400 {
			windowSecs = n
		}
	}

	limit := 16
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 1440 {
			limit = n
		}
	}

	series, err := h.svc.GetTelemetry(c.Request.Context(), rackID, windowSecs, limit)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.NotFoundError{Error: "NOT_FOUND", Message: "Rack " + rackID + " does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, series)
}

// POST /api/racks/:rackId/telemetry  (X-RTM-Api-Key required)
func (h *TelemetryHandler) IngestTelemetry(c *gin.Context) {
	rackID := c.Param("rackId")

	var req model.TelemetryIngestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, buildValidationError(err))
		return
	}

	if err := h.svc.IngestTelemetry(c.Request.Context(), rackID, req); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.NotFoundError{Error: "NOT_FOUND", Message: "Rack " + rackID + " does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
