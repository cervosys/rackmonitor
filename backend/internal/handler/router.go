package handler

import (
	"net/http"

	"racktempmonitor/internal/middleware"
	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"

	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	HealthH    *HealthHandler
	AuthH      *AuthHandler
	RackH      *RackHandler
	TelemetryH *TelemetryHandler
	AlertH     *AlertHandler
	LogH       *LogHandler
	StatsH     *StatsHandler
	SettingsH  *SettingsHandler
	RackRepo   repository.RackRepository
}

func corsMiddleware(allowedOrigins []string) gin.HandlerFunc {
	allowedSet := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowedSet[o] = struct{}{}
	}
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowOrigin := ""
		if len(allowedOrigins) == 0 {
			if origin != "" {
				allowOrigin = origin
			} else {
				allowOrigin = "*"
			}
		} else {
			if _, ok := allowedSet[origin]; ok {
				allowOrigin = origin
			}
		}
		if allowOrigin != "" {
			c.Header("Access-Control-Allow-Origin", allowOrigin)
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-RTM-Api-Key")
		c.Header("Access-Control-Max-Age", "86400")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func NewRouter(deps RouterDeps, allowedOrigins []string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(corsMiddleware(allowedOrigins))

	r.GET("/healthz", deps.HealthH.HealthCheck)

	api := r.Group("/api")

	auth := api.Group("/auth")
	{
		auth.POST("/register", deps.AuthH.Register)
		auth.POST("/login", deps.AuthH.Login)
		auth.GET("/me", middleware.JWTAuth(), deps.AuthH.Me)
		auth.POST("/change-password", middleware.JWTAuth(), deps.AuthH.ChangePassword)
	}

	anyUser := api.Group("")
	anyUser.Use(middleware.JWTAuth())
	{
		anyUser.GET("/stats", deps.StatsH.GetDashboardStats)
		anyUser.GET("/racks", deps.RackH.ListRacks)
		anyUser.GET("/racks/:rackId", deps.RackH.GetRack)
		anyUser.GET("/racks/:rackId/telemetry", deps.TelemetryH.GetTelemetry)
		anyUser.GET("/telemetry/latest", deps.TelemetryH.GetLatestAll)
		anyUser.GET("/alerts", deps.AlertH.ListAlerts)
		anyUser.GET("/logs", deps.LogH.ListLogs)
		anyUser.GET("/settings", deps.SettingsH.GetSettings)
	}

	adminOnly := api.Group("")
	adminOnly.Use(middleware.JWTAuth(), middleware.RequireRole(model.UserRoleAdmin))
	{
		adminOnly.GET("/users", deps.AuthH.ListUsers)
		adminOnly.POST("/users", deps.AuthH.CreateUser)
		adminOnly.POST("/racks", deps.RackH.ProvisionRack)
		adminOnly.DELETE("/racks/:rackId", deps.RackH.DeleteRack)
		adminOnly.POST("/racks/:rackId/api-key", deps.RackH.RotateAPIKey)
		adminOnly.POST("/racks/:rackId/telemetry",
			middleware.RackAPIKey(deps.RackRepo),
			deps.TelemetryH.IngestTelemetry,
		)
		adminOnly.PATCH("/alerts/:alertId/resolve", deps.AlertH.ResolveAlert)
		adminOnly.PUT("/settings", deps.SettingsH.UpdateSettings)
		adminOnly.POST("/settings/rotate-all-keys", deps.SettingsH.RotateAllAPIKeys)
	}

	return r
}
