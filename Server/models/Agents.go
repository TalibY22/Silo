package models

import (
	"time"
)

type Agent struct {
	ID           uint      `json:"id" gorm:"primary_key"`
	Name         string    `json:"name" gorm:"not null"`
	Hostname     string    `json:"hostname"`
	OS           string    `json:"os" gorm:"not null;default:'unknown'"`
	OSVersion    string    `json:"os_version"`
	Architecture string    `json:"architecture"`
	Status       string    `json:"status" gorm:"not null;default:'offline'"`
	Isolated     bool      `json:"isolated" gorm:"default:false"`
	LastSeen     time.Time `json:"last_seen"`
	IpAddress    string    `json:"ip_address"`
	MacAddress   string    `json:"mac_address"`
	CpuUsage     float64   `json:"cpu_usage"`
	MemUsage     float64   `json:"mem_usage"`
	DiskUsage    float64   `json:"disk_usage"`
	ApiKey       string    `json:"-"` // Per-agent auth token (never exposed in list)
	ServerURL    string    `json:"server_url"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type CreateAgent struct {
	Name        string `json:"name" binding:"required"`
	OS          string `json:"os" binding:"required"`
	Status      string `json:"status" binding:"required"`
	Description string `json:"description"`
	IpAddress   string `json:"ip_address"`
	MacAddress  string `json:"mac_address"`
	ServerURL   string `json:"server_url"`
}

type AgentHeartbeat struct {
	AgentID      string  `json:"agent_id"`
	Hostname     string  `json:"hostname"`
	OSVersion    string  `json:"os_version"`
	Architecture string  `json:"architecture"`
	IpAddress    string  `json:"ip_address"`
	MacAddress   string  `json:"mac_address"`
	CpuUsage     float64 `json:"cpu_usage"`
	MemUsage     float64 `json:"mem_usage"`
	DiskUsage    float64 `json:"disk_usage"`
	Isolated     bool    `json:"isolated"`
}
