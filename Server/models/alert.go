package models

import "time"

type Alert struct {
	ID          uint      `json:"id" gorm:"primary_key"`
	AgentID     string    `json:"agent_id"`
	LogID       uint      `json:"log_id"`
	Title       string    `json:"title" gorm:"not null"`
	Description string    `json:"description"`
	Severity    string    `json:"severity" gorm:"not null;default:'medium'"` // low, medium, high, critical
	RuleID      string    `json:"rule_id"`
	MitreID     string    `json:"mitre_id"`
	Status      string    `json:"status" gorm:"not null;default:'open'"` // open, investigating, resolved, false_positive
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type DetectionRule struct {
	ID            uint      `json:"id" gorm:"primary_key"`
	RuleCode      string    `json:"rule_code" gorm:"uniqueIndex"`
	Name          string    `json:"name" binding:"required"`
	Description   string    `json:"description"`
	EventPattern  string    `json:"event_pattern"`  // Substring or "*" for any event
	DetailPattern string    `json:"detail_pattern"` // Substring match on log.Details (case-insensitive)
	Severity      string    `json:"severity" gorm:"default:'medium'"`
	MitreID       string    `json:"mitre_id"`
	Enabled       bool      `json:"enabled" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
}
