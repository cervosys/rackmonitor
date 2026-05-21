package handler

import (
	"net/http"
	"strconv"
	"time"

	"racktempmonitor/internal/service"

	"github.com/gin-gonic/gin"
)

type LogHandler struct {
	svc service.LogService
}

func NewLogHandler(svc service.LogService) *LogHandler {
	return &LogHandler{svc: svc}
}

// GET /api/logs
func (h *LogHandler) ListLogs(c *gin.Context) {
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 200 {
			limit = n
		}
	}

	var before *time.Time
	if v := c.Query("before"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			before = &t
		}
	}

	page, err := h.svc.ListLogs(c.Request.Context(), c.Query("level"), c.Query("rackId"), limit, before)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, page)
}
