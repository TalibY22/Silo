package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"edr/Server/middleware"
	"edr/Server/models"
	"edr/Server/realtime"

	"github.com/gin-gonic/gin"
)

// StartScheduler runs due ScheduledJobs every 30 seconds.
func StartScheduler() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		var jobs []models.ScheduledJob
		models.DB.Where("enabled = ?", true).Find(&jobs)
		now := time.Now()

		for _, job := range jobs {
			interval := job.IntervalMinutes
			if interval <= 0 {
				interval = 60
			}
			if job.LastRunAt != nil && now.Sub(*job.LastRunAt) < time.Duration(interval)*time.Minute {
				continue
			}

			if job.TargetGroup != "" {
				var targets []models.Agent
				models.DB.Where("group_tag = ?", job.TargetGroup).Find(&targets)
				for _, ag := range targets {
					cmd := models.Command{AgentID: ag.ID, Command: job.Command, Status: "pending"}
					if err := models.DB.Create(&cmd).Error; err == nil {
						realtime.GlobalHub.NotifyCommand(strconv.Itoa(int(ag.ID)), cmd)
					}
				}
			} else {
				cmd := models.Command{AgentID: job.TargetAgentID, Command: job.Command, Status: "pending"}
				if err := models.DB.Create(&cmd).Error; err == nil {
					realtime.GlobalHub.NotifyCommand(strconv.Itoa(int(job.TargetAgentID)), cmd)
				}
			}

			models.DB.Model(&job).Update("last_run_at", &now)
		}
	}
}

func ShowJobs(c *gin.Context) {
	var jobs []models.ScheduledJob
	models.DB.Order("id desc").Find(&jobs)
	c.JSON(http.StatusOK, gin.H{"data": jobs})
}

func CreateJob(c *gin.Context) {
	var job models.ScheduledJob
	if err := c.ShouldBindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if job.IntervalMinutes <= 0 {
		job.IntervalMinutes = 60
	}
	if err := models.DB.Create(&job).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	middleware.RecordAudit(c, "create_job", job.Name, fmt.Sprintf("cmd=%s every %dm", job.Command, job.IntervalMinutes))
	c.JSON(http.StatusOK, gin.H{"data": job})
}

func ToggleJob(c *gin.Context) {
	var job models.ScheduledJob
	if err := models.DB.First(&job, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}
	job.Enabled = !job.Enabled
	models.DB.Save(&job)
	c.JSON(http.StatusOK, gin.H{"data": job})
}

func DeleteJob(c *gin.Context) {
	models.DB.Delete(&models.ScheduledJob{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"data": true})
}

func ShowPlaybooks(c *gin.Context) {
	var pbs []models.Playbook
	models.DB.Order("id desc").Find(&pbs)
	c.JSON(http.StatusOK, gin.H{"data": pbs})
}

func CreatePlaybook(c *gin.Context) {
	var pb models.Playbook
	if err := c.ShouldBindJSON(&pb); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := models.DB.Create(&pb).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	middleware.RecordAudit(c, "create_playbook", pb.RuleCode, pb.ActionCommand)
	c.JSON(http.StatusOK, gin.H{"data": pb})
}

func TogglePlaybook(c *gin.Context) {
	var pb models.Playbook
	if err := models.DB.First(&pb, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Playbook not found"})
		return
	}
	pb.Enabled = !pb.Enabled
	models.DB.Save(&pb)
	c.JSON(http.StatusOK, gin.H{"data": pb})
}

func DeletePlaybook(c *gin.Context) {
	models.DB.Delete(&models.Playbook{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"data": true})
}

func ShowMalwareHashes(c *gin.Context) {
	var hashes []models.MalwareHash
	models.DB.Order("id desc").Find(&hashes)
	c.JSON(http.StatusOK, gin.H{"data": hashes})
}

func CreateMalwareHash(c *gin.Context) {
	var h models.MalwareHash
	if err := c.ShouldBindJSON(&h); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := models.DB.Create(&h).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Duplicate or invalid hash"})
		return
	}
	middleware.RecordAudit(c, "add_malware_hash", h.Name, h.SHA256)
	c.JSON(http.StatusOK, gin.H{"data": h})
}

func DeleteMalwareHash(c *gin.Context) {
	models.DB.Delete(&models.MalwareHash{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"data": true})
}

func ShowAllowedUSBs(c *gin.Context) {
	var list []models.AllowedUSB
	q := models.DB.Order("id desc")
	if agentID := c.Query("agent_id"); agentID != "" {
		q = q.Where("agent_id = ? OR agent_id = '' OR agent_id = '*'", agentID)
	}
	q.Find(&list)
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func CreateAllowedUSB(c *gin.Context) {
	var u models.AllowedUSB
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := models.DB.Create(&u).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	middleware.RecordAudit(c, "allow_usb", u.DeviceName, "Agent: "+u.AgentID)
	c.JSON(http.StatusOK, gin.H{"data": u})
}

func DeleteAllowedUSB(c *gin.Context) {
	models.DB.Delete(&models.AllowedUSB{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"data": true})
}
