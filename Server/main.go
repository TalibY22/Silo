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

	normalizeOrigin := func(o string) string {
		o = strings.TrimSpace(strings.TrimRight(o, "/"))
		if o == "" {
			return ""
		}
		if o != "*" && !strings.HasPrefix(o, "http://") && !strings.HasPrefix(o, "https://") {
			return "http://" + o
		}
		return o
	}

	allowedOrigins := []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost"}
	if pub := normalizeOrigin(os.Getenv("SILO_PUBLIC_URL")); pub != "" {
		allowedOrigins = append(allowedOrigins, pub)
	}
	if extra := os.Getenv("SILO_CORS_ORIGINS"); extra != "" {
		for _, o := range strings.Split(extra, ",") {
			if norm := normalizeOrigin(o); norm != "" {
				allowedOrigins = append(allowedOrigins, norm)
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
		agentRoutes.POST("/agents/:id/screen-frame", controllers.ReceiveScreenFrame)
		agentRoutes.POST("/agents/:id/pty-output", controllers.ReceivePTYOutput)
		agentRoutes.GET("/malware-hashes", controllers.ShowMalwareHashes)
		agentRoutes.GET("/usb-allowlist", controllers.ShowAllowedUSBs)
	}

	// Static files for uploads & deployed payloads
	r.Static("/uploads", "./Server/Uploads")

	// Dashboard-facing endpoints (protected by JWT Bearer auth + RBAC)
	dash := r.Group("/")
	dash.Use(middleware.RequireAuth())
	{
		dash.GET("/auth/me", controllers.Me)
		dash.GET("/dashboard/stats", controllers.GetDashboardStats)

		dash.GET("/logs", controllers.Showlogs)
		dash.GET("/logs/latest", controllers.GetLatestLogs)
		dash.GET("/bash-history", controllers.GetBashHistory)
		dash.GET("/events/logs", controllers.StreamLogs)

		dash.GET("/output", controllers.ShowOutput)
		dash.GET("/agents", controllers.ShowAgents)
		dash.GET("/agents/:id", controllers.GetAgent)
		dash.GET("/files", controllers.ShowFiles)
		dash.GET("/files/:id/analyze", controllers.AnalyzeFile)
		dash.GET("/alerts", controllers.ShowAlerts)
		dash.GET("/rules", controllers.ShowRules)
		dash.GET("/quarantine", controllers.ShowQuarantine)
		dash.GET("/jobs", controllers.ShowJobs)
		dash.GET("/playbooks", controllers.ShowPlaybooks)

		// Operator & Admin actions (blocked for readonly users)
		ops := dash.Group("/")
		ops.Use(middleware.RequireRole("admin", "operator"))
		{
			ops.DELETE("/logs/:id", controllers.DeleteLog)
			ops.DELETE("/logs/clear", controllers.ClearLogs)
			ops.POST("/command", controllers.StoreCommands)
			ops.POST("/deploy", controllers.DeployFile)
			ops.POST("/agents", controllers.StoreAgents)
			ops.PUT("/agents/:id", controllers.UpdateAgent)
			ops.DELETE("/agents/:id", controllers.DeleteAgent)
			ops.POST("/agents/:id/wake", controllers.WakeAgent)
			ops.DELETE("/files/:id", controllers.DeleteFile)
			ops.PATCH("/alerts/:id", controllers.UpdateAlertStatus)
			ops.POST("/rules", controllers.CreateRule)
			ops.PATCH("/rules/:id/toggle", controllers.ToggleRule)
			ops.DELETE("/rules/:id", controllers.DeleteRule)
			ops.POST("/quarantine/:id/restore", controllers.RestoreQuarantine)
			ops.POST("/jobs", controllers.CreateJob)
			ops.PATCH("/jobs/:id/toggle", controllers.ToggleJob)
			ops.DELETE("/jobs/:id", controllers.DeleteJob)
			ops.POST("/playbooks", controllers.CreatePlaybook)
			ops.PATCH("/playbooks/:id/toggle", controllers.TogglePlaybook)
			ops.DELETE("/playbooks/:id", controllers.DeletePlaybook)
			ops.POST("/malware-hashes", controllers.CreateMalwareHash)
			ops.DELETE("/malware-hashes/:id", controllers.DeleteMalwareHash)
			ops.POST("/usb-allowlist", controllers.CreateAllowedUSB)
			ops.DELETE("/usb-allowlist/:id", controllers.DeleteAllowedUSB)
		}

		// Admin-only routes (User Management & Audit Log)
		admin := dash.Group("/")
		admin.Use(middleware.RequireRole("admin"))
		{
			admin.GET("/users", controllers.ShowUsers)
			admin.POST("/users", controllers.CreateUser)
			admin.DELETE("/users/:id", controllers.DeleteUser)
			admin.GET("/audit-logs", controllers.ShowAuditLogs)
		}
	}

	return r
}

func main() {
	models.OpendDB()
	go controllers.StartScheduler()
	r := setupRouter()
	port := os.Getenv("SILO_PORT")
	if port == "" {
		port = ":8080"
	} else if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}
	r.Run(port)
}
