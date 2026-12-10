package models

import "time"

type ScheduledJob struct {
	ID              uint       `json:"id" gorm:"primary_key"`
	Name            string     `json:"name" binding:"required"`
	TargetAgentID   uint       `json:"target_agent_id"` // 0 if using TargetGroup or all
	TargetGroup     string     `json:"target_group"`
	Command         string     `json:"command" binding:"required"`
	IntervalMinutes int        `json:"interval_minutes" gorm:"default:60"`
	Enabled         bool       `json:"enabled" gorm:"default:true"`
	LastRunAt       *time.Time `json:"last_run_at"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime"`
}

type Playbook struct {
	ID            uint      `json:"id" gorm:"primary_key"`
	Name          string    `json:"name" binding:"required"`
	RuleCode      string    `json:"rule_code" binding:"required"`      // e.g. SILO-001
	ActionCommand string    `json:"action_command" binding:"required"` // e.g. screenshot, isolate-host
	Enabled       bool      `json:"enabled" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
}

type MalwareHash struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	SHA256    string    `json:"sha256" gorm:"uniqueIndex;not null"`
	Name      string    `json:"name" binding:"required"`
	Severity  string    `json:"severity" gorm:"default:'critical'"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}

type AllowedUSB struct {
	ID         uint      `json:"id" gorm:"primary_key"`
	AgentID    string    `json:"agent_id"` // empty or "*" = global allow
	DeviceName string    `json:"device_name" binding:"required"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
}
