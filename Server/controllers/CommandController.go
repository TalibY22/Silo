package controllers

import (
	"net/http"

	"edr/Server/models"

	"github.com/gin-gonic/gin"
)

func ShowCommands(c *gin.Context) {
	var commands []models.Command
	
	agentID := c.Query("agent_id")
	
	if agentID != "" {
		models.DB.Where("agent_id = ? AND status = 'pending'", agentID).Find(&commands)
		// Mark fetched commands as executed so they aren't executed again if fetched multiple times
		if len(commands) > 0 {
			for _, cmd := range commands {
				models.DB.Model(&cmd).Update("status", "executed")
			}
		}
	} else {
		models.DB.Find(&commands)
	}

	c.JSON(http.StatusOK, gin.H{"data": commands})
}

// StoreCommands creates a new command for a specific agent
func StoreCommands(c *gin.Context) {
	var input models.CreateAgentCommand

	//Check if a value is required but its not in the request
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create a Command model instance with agent_id
	command := models.Command{
		AgentID:   input.AgentID, 
		Command:   input.Command,
		Arguments: input.Arguments,
		Status:    "pending",
	}

	// We don't delete previous commands anymore, we log them.
	// But to keep it light, let's just insert
	if err := models.DB.Create(&command).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Command added"})
}

func RecieveOutput(c *gin.Context) {

	var input models.Output

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output := models.Output{
		AgentID:       input.AgentID,
		Given_command: input.Given_command,
		Output:        input.Output,
	}

	if err := models.DB.Create(&output).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "output recieved"})
}

func ShowOutput(c *gin.Context) {

	var outputs []models.Output

	agentID := c.Query("agent_id")
	if agentID != "" {
		models.DB.Where("agent_id = ?", agentID).Order("id DESC").Find(&outputs)
	} else {
		models.DB.Order("id DESC").Find(&outputs)
	}

	c.JSON(http.StatusOK, gin.H{"data": outputs})

}
