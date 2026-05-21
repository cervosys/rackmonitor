package handler

import (
	"net/http"

	"racktempmonitor/internal/model"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles the /healthz endpoint.
type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// HealthCheck godoc
// GET /healthz
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, model.HealthStatus{Status: "ok"})
}
