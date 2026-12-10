package controllers

import (
	"net/http"

	"edr/Server/middleware"
	"edr/Server/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func ShowUsers(c *gin.Context) {
	var users []models.User
	models.DB.Order("id asc").Find(&users)
	c.JSON(http.StatusOK, gin.H{"data": users})
}

func CreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Role     string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Role != "admin" && req.Role != "operator" && req.Role != "readonly" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Role must be admin, operator, or readonly"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	u := models.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		Role:         req.Role,
	}
	if err := models.DB.Create(&u).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username already exists or invalid"})
		return
	}

	middleware.RecordAudit(c, "create_user", u.Username, "Role: "+u.Role)
	c.JSON(http.StatusOK, gin.H{"data": u})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	var u models.User
	if err := models.DB.First(&u, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	currentUser, _ := c.Get("user")
	if u.Username == currentUser {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete your own account"})
		return
	}
	models.DB.Delete(&u)
	middleware.RecordAudit(c, "delete_user", u.Username, "Removed user")
	c.JSON(http.StatusOK, gin.H{"data": true})
}

func ShowAuditLogs(c *gin.Context) {
	var logs []models.AuditLog
	models.DB.Order("id desc").Limit(200).Find(&logs)
	c.JSON(http.StatusOK, gin.H{"data": logs})
}
