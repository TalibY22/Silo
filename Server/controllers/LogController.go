package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"edr/Server/detection"
	"edr/Server/models"
	"edr/Server/realtime"

	"github.com/gin-gonic/gin"
)

// Showlogs retrieves logs with pagination and optional filters.
func Showlogs(c *gin.Context) {
	var logs []models.Log

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset := (page - 1) * limit

	eventType := c.Query("event")
	agentID := c.Query("agent_id")
	severity := c.Query("severity")

	query := models.DB
	if eventType != "" {
		query = query.Where("event = ?", eventType)
	}
	if agentID != "" {
		query = query.Where("agent_id = ?", agentID)
	}
	if severity != "" {
		query = query.Where("severity = ?", severity)
	}

	var total int64
	query.Model(&models.Log{}).Count(&total)
	query.Order("id desc").Limit(limit).Offset(offset).Find(&logs)

	c.JSON(http.StatusOK, gin.H{
		"data": logs,
		"pagination": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// StoreLogs creates a new log entry, runs detection rules, and broadcasts via SSE.
func StoreLogs(c *gin.Context) {
	var input models.CreateLog
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ts := input.Timestamp
	if ts == "" {
		ts = time.Now().Format(time.RFC3339)
	}
	sev := input.Severity
	if sev == "" {
		sev = "low"
	}

	metaStr := ""
	if input.AdditionalData != nil {
		if b, err := json.Marshal(input.AdditionalData); err == nil {
			metaStr = string(b)
		}
	}

	logEntry := models.Log{
		AgentId:   input.AgentId,
		Timestamp: ts,
		Event:     input.Event,
		Details:   input.Details,
		Severity:  sev,
		RuleID:    input.RuleID,
		MitreID:   input.MitreID,
		Metadata:  metaStr,
	}

	if err := models.DB.Create(&logEntry).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Evaluate against EDR detection rules (may create an Alert and update Severity/RuleID)
	detection.EvaluateLog(&logEntry)
	if logEntry.RuleID != "" {
		models.DB.Save(&logEntry)
	}

	realtime.GlobalHub.PublishEvent("log", logEntry)
	c.JSON(http.StatusOK, gin.H{"message": "log created", "data": logEntry})
}

// DeleteLog deletes a specific log entry.
func DeleteLog(c *gin.Context) {
	id := c.Param("id")
	var logEntry models.Log
	if err := models.DB.First(&logEntry, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Log not found"})
		return
	}

	if err := models.DB.Delete(&logEntry).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Log deleted successfully"})
}

// ClearLogs deletes all logs.
func ClearLogs(c *gin.Context) {
	if err := models.DB.Exec("DELETE FROM logs").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "All logs cleared successfully"})
}

// GetBashHistory retrieves bash/command history logs.
func GetBashHistory(c *gin.Context) {
	var bashHistory []models.Log
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset := (page - 1) * limit
	agentID := c.Query("agent_id")

	query := models.DB.Where("event IN ?", []string{"BASH", "process_created", "suspicious_commandline"})
	if agentID != "" {
		query = query.Where("agent_id = ?", agentID)
	}

	var total int64
	query.Model(&models.Log{}).Count(&total)
	query.Order("id desc").Limit(limit).Offset(offset).Find(&bashHistory)

	c.JSON(http.StatusOK, gin.H{
		"data": bashHistory,
		"pagination": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func GetLatestLogs(c *gin.Context) {
	var logs []models.Log
	sinceID, _ := strconv.Atoi(c.DefaultQuery("since_id", "0"))
	eventType := c.Query("event")
	agentID := c.Query("agent_id")

	query := models.DB.Where("id > ?", sinceID)
	if eventType != "" {
		query = query.Where("event = ?", eventType)
	}
	if agentID != "" {
		query = query.Where("agent_id = ?", agentID)
	}

	query.Order("id desc").Limit(50).Find(&logs)
	c.JSON(http.StatusOK, gin.H{"data": logs})
}

// GetDashboardStats returns real aggregated metrics, 24h timeline, and open alerts.
func GetDashboardStats(c *gin.Context) {
	var totalLogs, highSevLogs, openAlerts, criticalAlerts int64
	models.DB.Model(&models.Log{}).Count(&totalLogs)
	models.DB.Model(&models.Log{}).Where("severity IN ?", []string{"high", "critical"}).Count(&highSevLogs)
	models.DB.Model(&models.Alert{}).Where("status = ?", "open").Count(&openAlerts)
	models.DB.Model(&models.Alert{}).Where("status = ? AND severity = ?", "open", "critical").Count(&criticalAlerts)

	var agents []models.Agent
	models.DB.Find(&agents)
	now := time.Now()
	onlineCount := 0
	isolatedCount := 0
	for i := range agents {
		if !agents[i].LastSeen.IsZero() && now.Sub(agents[i].LastSeen) <= 90*time.Second {
			agents[i].Status = "online"
			onlineCount++
		} else {
			agents[i].Status = "offline"
		}
		if agents[i].Isolated {
			isolatedCount++
		}
	}

	// Build real 24-hour bucketed timeline from recent logs
	type hourBucket struct {
		Hour    int `json:"hour"`
		Events  int `json:"events"`
		Threats int `json:"threats"`
	}
	buckets := make([]hourBucket, 24)
	for i := 0; i < 24; i++ {
		buckets[i].Hour = i
	}

	var recentLogs []models.Log
	models.DB.Order("id desc").Limit(500).Find(&recentLogs)
	for _, l := range recentLogs {
		if t, err := time.Parse(time.RFC3339, l.Timestamp); err == nil {
			h := t.Hour()
			buckets[h].Events++
			if l.Severity == "high" || l.Severity == "critical" || l.Severity == "medium" {
				buckets[h].Threats++
			}
		}
	}

	var recentAlerts []models.Alert
	models.DB.Order("id desc").Limit(8).Find(&recentAlerts)

	c.JSON(http.StatusOK, gin.H{
		"stats": gin.H{
			"total_agents":    len(agents),
			"online_agents":   onlineCount,
			"isolated_agents": isolatedCount,
			"total_logs":      totalLogs,
			"high_sev_logs":   highSevLogs,
			"open_alerts":     openAlerts,
			"critical_alerts": criticalAlerts,
		},
		"agents":        agents,
		"recent_logs":   recentLogs[:minInt(len(recentLogs), 8)],
		"recent_alerts": recentAlerts,
		"timeline":      buckets,
	})
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
