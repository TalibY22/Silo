package models

import "time"

type User struct {
	ID           uint      `json:"id" gorm:"primary_key"`
	Username     string    `json:"username" gorm:"uniqueIndex;not null"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role" gorm:"not null;default:'operator'"` // admin, operator, readonly
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
}

type AuditLog struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	Action    string    `json:"action"`
	Target    string    `json:"target"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}
