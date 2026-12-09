package models

type Log struct {
	Id        uint   `json:"id" gorm:"primary_key"`
	AgentId   string `json:"agent_id" binding:"required"`
	Timestamp string `json:"timestamp" binding:"required"`
	Event     string `json:"event" binding:"required"`
	Details   string `json:"details" binding:"required"`
	Severity  string `json:"severity" gorm:"default:'low'"`
	RuleID    string `json:"rule_id"`
	MitreID   string `json:"mitre_id"`
	Metadata  string `json:"metadata"`
}

type CreateLog struct {
	AgentId        string      `json:"agent_id" binding:"required"`
	Timestamp      string      `json:"timestamp"`
	Event          string      `json:"event" binding:"required"`
	Details        string      `json:"details" binding:"required"`
	Severity       string      `json:"severity"`
	RuleID         string      `json:"rule_id"`
	MitreID        string      `json:"mitre_id"`
	AdditionalData interface{} `json:"additional_data"`
}
