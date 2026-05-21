package middleware

import (
	"net/http"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"
	"racktempmonitor/pkg/crypto"

	"github.com/gin-gonic/gin"
)

const (
	apiKeyHeader  = "X-RTM-Api-Key"
	ContextRackID = "rackId"
)

// RackAPIKey validates the X-RTM-Api-Key header against Firestore.
func RackAPIKey(rackRepo repository.RackRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader(apiKeyHeader)
		if key == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.UnauthorizedError{
				Error:   "UNAUTHORIZED",
				Message: "Invalid or missing X-RTM-Api-Key header",
			})
			return
		}

		hash := crypto.HashAPIKey(key)
		rack, err := rackRepo.FindByAPIKeyHash(c.Request.Context(), hash)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.UnauthorizedError{
				Error:   "UNAUTHORIZED",
				Message: "Invalid or missing X-RTM-Api-Key header",
			})
			return
		}

		urlRackID := c.Param("rackId")
		if urlRackID != "" && rack.ID != urlRackID {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.UnauthorizedError{
				Error:   "UNAUTHORIZED",
				Message: "API key does not match the requested rack",
			})
			return
		}

		c.Set(ContextRackID, rack.ID)
		c.Next()
	}
}
