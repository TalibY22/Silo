package controllers

import (
	"edr/Server/models"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"mime/multipart"

	"github.com/gin-gonic/gin"
)

var uploaddir = "./Server/Uploads"

// function to stor files receieced from agents
func StoreFiles(c *gin.Context) {

	var file *multipart.FileHeader
	var err error

	file, err = c.FormFile("file")
	if err != nil {

		file, err = c.FormFile("screenshot")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No file received: " + err.Error()})
			return
		}
	}

	//tie a file to a agent/bot
	agentID := c.PostForm("agent")
	if agentID == "" {
		agentID = c.PostForm("agent_id")
		if agentID == "" {

			agentID = "unknown"
		}
	}

	if err := os.MkdirAll(uploaddir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create upload directory: " + err.Error()})
		return
	}

	timestamp := time.Now().Format("20060102-150405")
	filename := filepath.Base(file.Filename)

	if _, err := c.FormFile("screenshot"); err == nil {
		filename = "screenshot-" + agentID + "-" + timestamp + filepath.Ext(file.Filename)
	} else {

		ext := filepath.Ext(filename)
		basename := filename[:len(filename)-len(ext)]
		filename = basename + "-" + timestamp + ext
	}

	dst := filepath.Join(uploaddir, filename)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file: " + err.Error()})
		return
	}

	fileURL := "/uploads/" + filename

	fileRecord := models.Files{
		Filename: filename,
		FileUrl:  fileURL,
		Agent:    agentID,
	}

	if err := models.DB.Create(&fileRecord).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file metadata: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "File uploaded successfully",
		"file":    filename,
		"url":     fileURL,
	})
}

// ShowFiles retrieves file records, optionally filtered by agent ID
func ShowFiles(c *gin.Context) {
	var files []models.Files
	agentID := c.Query("agent_id")

	query := models.DB
	if agentID != "" {
		query = query.Where("agent = ?", agentID)
	}

	if err := query.Find(&files).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve files: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": files})
}
