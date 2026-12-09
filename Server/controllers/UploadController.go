package controllers

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"edr/Server/models"
	"edr/Server/realtime"

	"github.com/gin-gonic/gin"
)

var uploaddir = "./Server/Uploads"

func detectFileCategory(filename string, isScreenshot bool) string {
	if isScreenshot {
		return "screenshot"
	}
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".mp4", ".webm", ".mkv", ".avi", ".mov":
		return "recording"
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return "screenshot"
	default:
		return "extracted"
	}
}

func computeHashes(path string) (shaHex string, md5Hex string, size int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", "", 0, err
	}
	defer f.Close()

	h256 := sha256.New()
	hMd5 := md5.New()
	n, err := io.Copy(io.MultiWriter(h256, hMd5), f)
	if err != nil {
		return "", "", 0, err
	}
	return hex.EncodeToString(h256.Sum(nil)), hex.EncodeToString(hMd5.Sum(nil)), n, nil
}

// StoreFiles stores files/screenshots/recordings received from agents.
func StoreFiles(c *gin.Context) {
	var file *multipart.FileHeader
	var err error
	isScreenshot := false

	file, err = c.FormFile("file")
	if err != nil {
		file, err = c.FormFile("screenshot")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No file received: " + err.Error()})
			return
		}
		isScreenshot = true
	}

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

	if isScreenshot {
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

	shaHex, _, size, _ := computeHashes(dst)
	category := detectFileCategory(filename, isScreenshot)
	fileURL := "/uploads/" + filename

	fileRecord := models.Files{
		Filename: filename,
		FileUrl:  fileURL,
		Agent:    agentID,
		Category: category,
		Size:     size,
		SHA256:   shaHex,
	}

	if err := models.DB.Create(&fileRecord).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file metadata: " + err.Error()})
		return
	}

	realtime.GlobalHub.PublishEvent("file", fileRecord)

	c.JSON(http.StatusOK, gin.H{
		"message": "File uploaded successfully",
		"file":    filename,
		"url":     fileURL,
		"data":    fileRecord,
	})
}

// ShowFiles retrieves file records, optionally filtered by agent ID or category.
func ShowFiles(c *gin.Context) {
	var files []models.Files
	query := models.DB.Order("id desc")

	if agentID := c.Query("agent_id"); agentID != "" {
		query = query.Where("agent = ?", agentID)
	}
	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}

	if err := query.Find(&files).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve files: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": files})
}

// DeleteFile deletes a file record and its stored file on disk.
func DeleteFile(c *gin.Context) {
	id := c.Param("id")
	var record models.Files
	if err := models.DB.First(&record, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	diskPath := filepath.Join(uploaddir, record.Filename)
	_ = os.Remove(diskPath)

	if err := models.DB.Delete(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": true})
}

// AnalyzeFile performs lightweight static analysis (hashes, file type, Shannon entropy, suspicious indicators).
func AnalyzeFile(c *gin.Context) {
	id := c.Param("id")
	var record models.Files
	if err := models.DB.First(&record, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	diskPath := filepath.Join(uploaddir, record.Filename)
	data, err := os.ReadFile(diskPath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File missing on disk: " + err.Error()})
		return
	}

	shaHex, md5Hex, size, _ := computeHashes(diskPath)
	entropy := shannonEntropy(data)
	magicType := detectMagicType(data)
	indicators := findSuspiciousIndicators(data)

	verdict := "clean"
	if len(indicators) >= 2 || entropy > 7.3 {
		verdict = "suspicious"
	} else if len(indicators) == 1 || entropy > 6.8 {
		verdict = "review"
	}

	c.JSON(http.StatusOK, gin.H{
		"file":       record,
		"sha256":     shaHex,
		"md5":        md5Hex,
		"size":       size,
		"entropy":    math.Round(entropy*100) / 100,
		"file_type":  magicType,
		"indicators": indicators,
		"verdict":    verdict,
		"vt_url":     "https://www.virustotal.com/gui/file/" + shaHex,
	})
}

func shannonEntropy(data []byte) float64 {
	if len(data) == 0 {
		return 0
	}
	var counts [256]int
	for _, b := range data {
		counts[b]++
	}
	var entropy float64
	n := float64(len(data))
	for _, count := range counts {
		if count == 0 {
			continue
		}
		p := float64(count) / n
		entropy -= p * math.Log2(p)
	}
	return entropy
}

func detectMagicType(data []byte) string {
	if len(data) >= 4 {
		if data[0] == 0x7f && data[1] == 'E' && data[2] == 'L' && data[3] == 'F' {
			return "ELF Executable"
		}
		if data[0] == 'M' && data[1] == 'Z' {
			return "PE / Windows Executable"
		}
		if data[0] == 'P' && data[1] == 'K' {
			return "ZIP Archive"
		}
		if data[0] == 0x89 && data[1] == 'P' && data[2] == 'N' && data[3] == 'G' {
			return "PNG Image"
		}
		if data[0] == '#' && data[1] == '!' {
			return "Shell / Script"
		}
	}
	return http.DetectContentType(data)
}

func findSuspiciousIndicators(data []byte) []string {
	// Cap scan to first 2MB for speed
	sample := data
	if len(sample) > 2*1024*1024 {
		sample = sample[:2*1024*1024]
	}
	lower := strings.ToLower(string(sample))
	patterns := []string{
		"/bin/sh", "/bin/bash", "powershell", "invoke-expression",
		"eval(", "base64", "wget ", "curl ", "nc -e", "chmod +x",
		"virtualalloc", "createremotethread", "mimikatz",
	}
	var found []string
	for _, p := range patterns {
		if strings.Contains(lower, p) {
			found = append(found, p)
		}
	}
	return found
}
