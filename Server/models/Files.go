package models

import "time"

type Files struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	Filename  string    `json:"Filename"`
	FileUrl   string    `json:"FileUrl"`
	Agent     string    `json:"Agent"`
	Category  string    `json:"category" gorm:"default:'extracted'"` // screenshot, recording, extracted
	Size      int64     `json:"size"`
	SHA256    string    `json:"sha256"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}

type GetFile struct {
	AgentID int `json:"agent_id" binding:"required"`
}
