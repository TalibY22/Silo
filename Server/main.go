package main

import (
	"net/http"
	"os"
	"strings"

	"edr/Server/controllers"
	"edr/Server/middleware"
	"edr/Server/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	r := gin.Default()

	allowedOrigins := []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost"}
	if pub := strings.TrimRight(os.Getenv("SILO_PUBLIC_URL"), "/"); pub != "" {
		allowedOrigins = append(allowedOrigins, pub)
	}
	if extra := os.Getenv("SILO_CORS_ORIGINS"); extra != "" {
		for _, o := range strings.Split(extra, ",") {
			if trimmed := strings.TrimSpace(o); trimmed != "" {
				allowedOrigins = append(allowedOrigins, trimmed)
			}
		}
	}

	config := cors.DefaultConfig()
	config.AllowOrigins = allowedOrigins
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	config.AllowHeaders = []string{
		"Origin",
		"Content-Length",
		"Content-Type",
		"Accept",
		"Authorization",
		"X-Agent-Key",
	}
	config.AllowCredentials = true
	r.Use(cors.New(config))

	// Public health / auth endpoints
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})
	r.GET("/config", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"public_url": strings.TrimRight(os.Getenv("SILO_PUBLIC_URL"), "/"),
		})
	})
	r.POST("/auth/login", controllers.Login)
	r.GET("/agents/:id/download", controllers.DownloadAgent)
	r.GET("/agents/:id/install", controllers.InstallScriptLinux)
	r.GET("/agents/:id/install.ps1", controllers.InstallScriptWindows)

	// Agent-facing endpoints (validated via optional X-Agent-Key when enrolled)
	agentRoutes := r.Group("/")
	agentRoutes.Use(middleware.ValidateAgentKey())
	{
		agentRoutes.POST("/logs", controllers.StoreLogs)
		agentRoutes.POST("/output", controllers.RecieveOutput)
		agentRoutes.GET("/health", controllers.HealthCheck)
		agentRoutes.POST("/health", controllers.HealthCheck)
		agentRoutes.GET("/command", controllers.ShowCommands)
		agentRoutes.GET("/events/commands", controllers.StreamCommands)
		agentRoutes.POST("/upload", controllers.StoreFiles)
		agentRoutes.POST("/quarantine", controllers.RecordQuarantine)
	}

	// Static files for uploads & deployed payloads
	r.Static("/uploads", "./Server/Uploads")

	// Dashboard-facing endpoints (protected by JWT Bearer auth)
	dash := r.Group("/")
	dash.Use(middleware.RequireAuth())
	{
		dash.GET("/auth/me", controllers.Me)
		dash.GET("/dashboard/stats", controllers.GetDashboardStats)

		dash.GET("/logs", controllers.Showlogs)
		dash.GET("/logs/latest", controllers.GetLatestLogs)
		dash.DELETE("/logs/:id", controllers.DeleteLog)
		dash.DELETE("/logs/clear", controllers.ClearLogs)
		dash.GET("/bash-history", controllers.GetBashHistory)
		dash.GET("/events/logs", controllers.StreamLogs)

		dash.POST("/command", controllers.StoreCommands)
		dash.GET("/output", controllers.ShowOutput)
		dash.POST("/deploy", controllers.DeployFile)

		dash.GET("/agents", controllers.ShowAgents)
		dash.GET("/agents/:id", controllers.GetAgent)
		dash.POST("/agents", controllers.StoreAgents)
		dash.PUT("/agents/:id", controllers.UpdateAgent)
		dash.DELETE("/agents/:id", controllers.DeleteAgent)

		dash.GET("/files", controllers.ShowFiles)
		dash.DELETE("/files/:id", controllers.DeleteFile)
		dash.GET("/files/:id/analyze", controllers.AnalyzeFile)

		dash.GET("/alerts", controllers.ShowAlerts)
		dash.PATCH("/alerts/:id", controllers.UpdateAlertStatus)
		dash.GET("/rules", controllers.ShowRules)
		dash.POST("/rules", controllers.CreateRule)
		dash.PATCH("/rules/:id/toggle", controllers.ToggleRule)
		dash.DELETE("/rules/:id", controllers.DeleteRule)

		dash.GET("/quarantine", controllers.ShowQuarantine)
		dash.POST("/quarantine/:id/restore", controllers.RestoreQuarantine)
	}

	return r
}

func main() {
	models.OpendDB()
	r := setupRouter()
	port := os.Getenv("SILO_PORT")
	if port == "" {
		port = ":8080"
	} else if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}
	r.Run(port)
}
