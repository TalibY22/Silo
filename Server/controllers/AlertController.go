package controllers

import (
	"net/http"
	"strconv"

	"edr/Server/models"

	"github.com/gin-gonic/gin"
)

func ShowAlerts(c *gin.Context) {
	var alerts []models.Alert
	query := models.DB.Order("id desc")

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if severity := c.Query("severity"); severity != "" {
		query = query.Where("severity = ?", severity)
	}
	if agentID := c.Query("agent_id"); agentID != "" {
		query = query.Where("agent_id = ?", agentID)
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	query.Limit(limit).Find(&alerts)

	c.JSON(http.StatusOK, gin.H{"data": alerts})
}

func UpdateAlertStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status" binding:"required"`
		Notes  string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var alert models.Alert
	if err := models.DB.First(&alert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Alert not found"})
		return
	}

	alert.Status = req.Status
	if req.Notes != "" {
		alert.Notes = req.Notes
	}
	models.DB.Save(&alert)

	c.JSON(http.StatusOK, gin.H{"data": alert})
}

func ShowRules(c *gin.Context) {
	var rules []models.DetectionRule
	models.DB.Order("id asc").Find(&rules)
	c.JSON(http.StatusOK, gin.H{"data": rules})
}

func CreateRule(c *gin.Context) {
	var input models.DetectionRule
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.RuleCode == "" {
		var count int64
		models.DB.Model(&models.DetectionRule{}).Count(&count)
		input.RuleCode = "SILO-CUSTOM-" + strconv.FormatInt(count+1, 10)
	}
	if input.Severity == "" {
		input.Severity = "medium"
	}

	if err := models.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": input})
}

func ToggleRule(c *gin.Context) {
	id := c.Param("id")
	var rule models.DetectionRule
	if err := models.DB.First(&rule, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rule not found"})
		return
	}

	rule.Enabled = !rule.Enabled
	models.DB.Save(&rule)
	c.JSON(http.StatusOK, gin.H{"data": rule})
}

func DeleteRule(c *gin.Context) {
	id := c.Param("id")
	if err := models.DB.Delete(&models.DetectionRule{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": true})
}
