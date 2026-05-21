package handler

import (
	"errors"
	"net/http"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/service"

	"github.com/gin-gonic/gin"
)

type RackHandler struct {
	svc service.RackService
}

func NewRackHandler(svc service.RackService) *RackHandler {
	return &RackHandler{svc: svc}
}

// GET /api/racks
func (h *RackHandler) ListRacks(c *gin.Context) {
	racks, err := h.svc.ListRacks(c.Request.Context(), c.Query("status"), c.Query("zone"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, racks)
}

// GET /api/racks/:rackId
func (h *RackHandler) GetRack(c *gin.Context) {
	rackID := c.Param("rackId")
	rack, err := h.svc.GetRack(c.Request.Context(), rackID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.NotFoundError{Error: "NOT_FOUND", Message: "Rack " + rackID + " does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rack)
}

// POST /api/racks
func (h *RackHandler) ProvisionRack(c *gin.Context) {
	var req model.ProvisionRackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, buildValidationError(err))
		return
	}

	resp, err := h.svc.ProvisionRack(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, resp)
}

// DELETE /api/racks/:rackId
func (h *RackHandler) DeleteRack(c *gin.Context) {
	rackID := c.Param("rackId")
	if err := h.svc.DeleteRack(c.Request.Context(), rackID); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.NotFoundError{Error: "NOT_FOUND", Message: "Rack " + rackID + " does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /api/racks/:rackId/api-key
func (h *RackHandler) RotateAPIKey(c *gin.Context) {
	rackID := c.Param("rackId")
	resp, err := h.svc.RotateAPIKey(c.Request.Context(), rackID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, model.NotFoundError{Error: "NOT_FOUND", Message: "Rack " + rackID + " does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
