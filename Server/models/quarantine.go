package models

import "time"

type QuarantineItem struct {
	ID             uint      `json:"id" gorm:"primary_key"`
	AgentID        string    `json:"agent_id" binding:"required"`
	OriginalPath   string    `json:"original_path" binding:"required"`
	QuarantinePath string    `json:"quarantine_path" binding:"required"`
	SHA256         string    `json:"sha256"`
	OriginalMode   string    `json:"original_mode"`
	Status         string    `json:"status" gorm:"default:'quarantined'"` // quarantined, restored, deleted
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
