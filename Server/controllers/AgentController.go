package controllers

import (
	"edr/Server/models"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
	"fmt"

	"github.com/gin-gonic/gin"
)

// ShowAgents retrieves all agents from the database
func ShowAgents(c *gin.Context) {
	var agents []models.Agent

	models.DB.Find(&agents)

	c.JSON(http.StatusOK, gin.H{"data": agents})
}

// StoreAgents creates a new agent in the database
func StoreAgents(c *gin.Context) {
	var input models.CreateAgent

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create agent
	agent := models.Agent{
		Name:        input.Name,
		OS:          input.OS,
		Status:      input.Status,
		Description: input.Description,
		LastSeen:    time.Now(),
	}

	if err := models.DB.Create(&agent).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Compile the agent binary
	serverURL := "http://" + c.Request.Host
	if err := compileAgentBinary(agent, serverURL); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Agent created but binary compilation failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": agent})
}

func UpdateAgent(c *gin.Context) {
	fmt.Print("")
}

// HealthCheck allows endpoints to report their online status and update LastSeen
func HealthCheck(c *gin.Context) {
	agentID := c.Query("agent_id")
	if agentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Agent ID required"})
		return
	}

	var agent models.Agent
	if err := models.DB.Where("id = ?", agentID).First(&agent).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}

	agent.LastSeen = time.Now()
	agent.Status = "online"
	models.DB.Save(&agent)

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// DeleteAgent deletes an agent from the database
func DeleteAgent(c *gin.Context) {
	id := c.Param("id")

	var agent models.Agent
	if err := models.DB.First(&agent, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}

	if err := models.DB.Delete(&agent).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Delete the agent binary if it exists
	binaryPath := filepath.Join("./Server/Binaries", "edr-agent-"+id)
	if agent.OS == "windows" {
		binaryPath += ".exe"
	}
	if _, err := os.Stat(binaryPath); err == nil {
		os.Remove(binaryPath)
	}

	c.JSON(http.StatusOK, gin.H{"data": true})
}
    
// Helper function to compile the agent binary
func compileAgentBinary(agent models.Agent, serverURL string) error {
	// Create binaries directory if it doesn't exist
	binariesDir := "./Server/Binaries"
	if err := os.MkdirAll(binariesDir, os.ModePerm); err != nil {
		return err
	}

	// Determine output file name
	outputFile := filepath.Join(binariesDir, "edr-agent-"+strconv.Itoa(int(agent.ID)))

	// Set up the build command based on the target OS
	var cmd *exec.Cmd
	ldflags := "-X main.ServerURL=" + serverURL + " -X main.AgentID=" + strconv.Itoa(int(agent.ID))

	switch agent.OS {
	case "linux":
		cmd = exec.Command("go", "build", "-ldflags", ldflags, "-o", outputFile, "./Agent/LinuxAgent.go")
	case "windows":
		cmd = exec.Command("go", "build", "-ldflags", ldflags, "-o", outputFile+".exe", "./Agent/LinuxAgent.go")
	case "macos":
		cmd = exec.Command("go", "build", "-ldflags", ldflags, "-o", outputFile, "./Agent/LinuxAgent.go")
	default:
		return nil
	}

	// Set environment variables for cross-compilation if needed
	env := os.Environ()
	if agent.OS == "windows" {
		env = append(env, "GOOS=windows")
	} else if agent.OS == "macos" {
		env = append(env, "GOOS=darwin")
	}
	cmd.Env = env

	// Run the build command
	output, err := cmd.CombinedOutput()
	if err != nil {
		return err
	}

	// Log the output for debugging
	if len(output) > 0 {
		// Log the output somewhere
	}

	return nil
}
