package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"edr/Server/models"
	"edr/Server/realtime"

	"github.com/gin-gonic/gin"
)

func ShowQuarantine(c *gin.Context) {
	var items []models.QuarantineItem
	query := models.DB.Order("id desc")
	if agentID := c.Query("agent_id"); agentID != "" {
		query = query.Where("agent_id = ?", agentID)
	}
	query.Find(&items)
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func RecordQuarantine(c *gin.Context) {
	var item models.QuarantineItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if item.Status == "" {
		item.Status = "quarantined"
	}
	if err := models.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func RestoreQuarantine(c *gin.Context) {
	id := c.Param("id")
	var item models.QuarantineItem
	if err := models.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quarantine record not found"})
		return
	}

	agentIDInt, _ := strconv.Atoi(item.AgentID)
	mode := item.OriginalMode
	if mode == "" {
		mode = "0644"
	}

	cmd := models.Command{
		AgentID: uint(agentIDInt),
		Command: fmt.Sprintf("restore %s %s %s", item.QuarantinePath, item.OriginalPath, mode),
		Status:  "pending",
	}
	if err := models.DB.Create(&cmd).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	item.Status = "restored"
	models.DB.Save(&item)

	realtime.GlobalHub.NotifyCommand(item.AgentID, cmd)
	c.JSON(http.StatusOK, gin.H{"message": "Restore command queued", "data": item})
}
