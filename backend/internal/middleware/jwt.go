package middleware

import (
	"net/http"
	"strings"

	"racktempmonitor/internal/model"
	"racktempmonitor/pkg/jwtutil"

	"github.com/gin-gonic/gin"
)

const ContextUserClaims = "userClaims"

// JWTAuth validates the Authorization: Bearer <token> header.
// On success it stores *model.JWTClaims in the Gin context.
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.UnauthorizedError{
				Error:   "UNAUTHORIZED",
				Message: "Missing or malformed Authorization header",
			})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := jwtutil.Parse(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.UnauthorizedError{
				Error:   "UNAUTHORIZED",
				Message: err.Error(),
			})
			return
		}

		c.Set(ContextUserClaims, claims)
		c.Next()
	}
}

// RequireRole returns a middleware that aborts with 403 if the authenticated
// user does not have one of the allowed roles.
func RequireRole(roles ...model.UserRole) gin.HandlerFunc {
	allowed := make(map[model.UserRole]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		raw, exists := c.Get(ContextUserClaims)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.UnauthorizedError{
				Error:   "UNAUTHORIZED",
				Message: "Authentication required",
			})
			return
		}

		claims, ok := raw.(*model.JWTClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.UnauthorizedError{
				Error:   "UNAUTHORIZED",
				Message: "Invalid token claims",
			})
			return
		}

		if _, ok := allowed[claims.Role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "FORBIDDEN",
				"message": "You do not have permission to perform this action",
			})
			return
		}

		c.Next()
	}
}

// ClaimsFromContext is a helper to extract JWT claims from a Gin context.
func ClaimsFromContext(c *gin.Context) (*model.JWTClaims, bool) {
	raw, exists := c.Get(ContextUserClaims)
	if !exists {
		return nil, false
	}
	claims, ok := raw.(*model.JWTClaims)
	return claims, ok
}
