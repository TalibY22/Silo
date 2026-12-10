package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"edr/Server/middleware"
	"edr/Server/models"
	"edr/Server/realtime"

	"github.com/gin-gonic/gin"
)

func ShowCommands(c *gin.Context) {
	var commands []models.Command
	agentID := c.Query("agent_id")

	if agentID != "" {
		agentIDInt, _ := strconv.Atoi(agentID)
		// Fetch agent-specific pending commands + broadcast (agent_id=0) commands not yet executed by this agent
		var candidates []models.Command
		models.DB.Where("(agent_id = ? OR agent_id = 0) AND status = 'pending'", agentID).Order("id asc").Find(&candidates)

		now := time.Now()
		for _, cmd := range candidates {
			if cmd.AgentID == 0 {
				var count int64
				models.DB.Model(&models.CommandExecution{}).
					Where("command_id = ? AND agent_id = ?", cmd.Id, agentIDInt).
					Count(&count)
				if count > 0 {
					continue
				}
				models.DB.Create(&models.CommandExecution{
					CommandID: cmd.Id,
					AgentID:   uint(agentIDInt),
				})
				commands = append(commands, cmd)
			} else {
				models.DB.Model(&cmd).Updates(map[string]interface{}{
					"status":      "executed",
					"executed_at": &now,
				})
				commands = append(commands, cmd)
			}
		}
	} else {
		models.DB.Order("id desc").Limit(100).Find(&commands)
	}

	c.JSON(http.StatusOK, gin.H{"data": commands})
}

// StoreCommands creates a new command for a specific agent, a group_tag, or agent_id = 0 for all agents.
func StoreCommands(c *gin.Context) {
	var input models.CreateAgentCommand
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Group != "" {
		var targets []models.Agent
		models.DB.Where("group_tag = ?", input.Group).Find(&targets)
		var created []models.Command
		for _, ag := range targets {
			cmd := models.Command{
				AgentID:   ag.ID,
				Command:   input.Command,
				Arguments: input.Arguments,
				Status:    "pending",
			}
			if err := models.DB.Create(&cmd).Error; err == nil {
				created = append(created, cmd)
				realtime.GlobalHub.NotifyCommand(strconv.Itoa(int(ag.ID)), cmd)
			}
		}
		c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Command queued for %d agents in group %s", len(created), input.Group), "data": created})
		return
	}

	command := models.Command{
		AgentID:   input.AgentID,
		Command:   input.Command,
		Arguments: input.Arguments,
		Status:    "pending",
	}

	if err := models.DB.Create(&command).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Push immediately to SSE-connected agent(s)
	realtime.GlobalHub.NotifyCommand(strconv.Itoa(int(input.AgentID)), command)
	middleware.RecordAudit(c, "run_command", fmt.Sprintf("agent:%d group:%s", input.AgentID, input.Group), input.Command)

	c.JSON(http.StatusOK, gin.H{"message": "Command added", "data": command})
}

// DeployFile uploads a file to the server and queues a `fetch` command to deploy it to an agent.
func DeployFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File required: " + err.Error()})
		return
	}

	agentIDStr := c.DefaultPostForm("agent_id", "0")
	destPath := c.DefaultPostForm("dest_path", "/tmp/"+filepath.Base(file.Filename))
	agentIDInt, _ := strconv.Atoi(agentIDStr)

	deployDir := "./Server/Uploads/deployed"
	if err := os.MkdirAll(deployDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	filename := fmt.Sprintf("%d-%s", time.Now().Unix(), filepath.Base(file.Filename))
	dst := filepath.Join(deployDir, filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fileURL := fmt.Sprintf("http://%s/uploads/deployed/%s", c.Request.Host, filename)
	cmd := models.Command{
		AgentID: uint(agentIDInt),
		Command: fmt.Sprintf("fetch %s %s", fileURL, destPath),
		Status:  "pending",
	}
	if err := models.DB.Create(&cmd).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	realtime.GlobalHub.NotifyCommand(agentIDStr, cmd)

	c.JSON(http.StatusOK, gin.H{
		"message":  "File deployed and fetch command queued",
		"url":      fileURL,
		"command":  cmd,
		"destPath": destPath,
	})
}

func RecieveOutput(c *gin.Context) {
	var input models.Output
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output := models.Output{
		CommandID:     input.CommandID,
		AgentID:       input.AgentID,
		Given_command: input.Given_command,
		Output:        input.Output,
		Status:        input.Status,
	}

	if err := models.DB.Create(&output).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	realtime.GlobalHub.PublishEvent("output", output)
	c.JSON(http.StatusOK, gin.H{"message": "output recieved", "data": output})
}

func ShowOutput(c *gin.Context) {
	var outputs []models.Output
	agentID := c.Query("agent_id")
	if agentID != "" {
		models.DB.Where("agent_id = ?", agentID).Order("id DESC").Limit(100).Find(&outputs)
	} else {
		models.DB.Order("id DESC").Limit(100).Find(&outputs)
	}

	c.JSON(http.StatusOK, gin.H{"data": outputs})
}
