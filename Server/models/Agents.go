package models

import (
	"time"
)

type Agent struct {
	ID               uint      `json:"id" gorm:"primary_key"`
	Name             string    `json:"name" gorm:"not null"`
	GroupTag         string    `json:"group_tag" gorm:"default:'default'"`
	Hostname         string    `json:"hostname"`
	OS               string    `json:"os" gorm:"not null;default:'unknown'"`
	OSVersion        string    `json:"os_version"`
	Architecture     string    `json:"architecture"`
	Status           string    `json:"status" gorm:"not null;default:'offline'"`
	Isolated         bool      `json:"isolated" gorm:"default:false"`
	LostMode         bool      `json:"lost_mode" gorm:"default:false"`
	LastSeen         time.Time `json:"last_seen"`
	IpAddress        string    `json:"ip_address"`
	MacAddress       string    `json:"mac_address"`
	CpuUsage         float64   `json:"cpu_usage"`
	MemUsage         float64   `json:"mem_usage"`
	DiskUsage        float64   `json:"disk_usage"`
	CpuModel         string    `json:"cpu_model"`
	TotalRAMMB       uint64    `json:"total_ram_mb"`
	SerialNumber     string    `json:"serial_number"`
	BatteryPct       int       `json:"battery_pct" gorm:"default:-1"`
	FirewallEnabled  bool      `json:"firewall_enabled"`
	DiskEncrypted    bool      `json:"disk_encrypted"`
	PendingUpdates   int       `json:"pending_updates"`
	ComplianceStatus string    `json:"compliance_status" gorm:"default:'unknown'"` // compliant, non_compliant, unknown
	ApiKey           string    `json:"-"`                                           // Per-agent auth token
	ServerURL        string    `json:"server_url"`
	Description      string    `json:"description"`
	CreatedAt        time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type CreateAgent struct {
	Name        string `json:"name" binding:"required"`
	GroupTag    string `json:"group_tag"`
	OS          string `json:"os" binding:"required"`
	Status      string `json:"status" binding:"required"`
	Description string `json:"description"`
	IpAddress   string `json:"ip_address"`
	MacAddress  string `json:"mac_address"`
	ServerURL   string `json:"server_url"`
}

type AgentHeartbeat struct {
	AgentID         string  `json:"agent_id"`
	Hostname        string  `json:"hostname"`
	OSVersion       string  `json:"os_version"`
	Architecture    string  `json:"architecture"`
	IpAddress       string  `json:"ip_address"`
	MacAddress      string  `json:"mac_address"`
	CpuUsage        float64 `json:"cpu_usage"`
	MemUsage        float64 `json:"mem_usage"`
	DiskUsage       float64 `json:"disk_usage"`
	CpuModel        string  `json:"cpu_model"`
	TotalRAMMB      uint64  `json:"total_ram_mb"`
	SerialNumber    string  `json:"serial_number"`
	BatteryPct      int     `json:"battery_pct"`
	FirewallEnabled *bool   `json:"firewall_enabled,omitempty"`
	DiskEncrypted   *bool   `json:"disk_encrypted,omitempty"`
	PendingUpdates  *int    `json:"pending_updates,omitempty"`
	Isolated        bool    `json:"isolated"`
	LostMode        bool    `json:"lost_mode"`
}
