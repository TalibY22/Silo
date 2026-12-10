package controllers

import (
	"net/http"

	"edr/Server/middleware"
	"edr/Server/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username and password required"})
		return
	}

	var user models.User
	if err := models.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	token, err := middleware.GenerateToken(user.Username, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	models.DB.Create(&models.AuditLog{
		Username: user.Username,
		Role:     user.Role,
		Action:   "login",
		Target:   "dashboard",
		Details:  "User signed in",
	})

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user.Username,
		"role":  user.Role,
	})
}

func Me(c *gin.Context) {
	user, _ := c.Get("user")
	role, _ := c.Get("role")
	c.JSON(http.StatusOK, gin.H{"user": user, "role": role})
}
