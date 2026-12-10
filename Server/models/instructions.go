package models

import "time"

type Command struct {
	Id         uint       `json:"id" gorm:"primary_key"`
	AgentID    uint       `json:"agent_id" gorm:"not null;default:0"` // 0 = broadcast to all agents
	Command    string     `json:"command" binding:"required"`
	Arguments  string     `json:"arguments"`
	Status     string     `json:"status" gorm:"default:'pending'"`
	CreatedAt  time.Time  `json:"created_at" gorm:"autoCreateTime"`
	ExecutedAt *time.Time `json:"executed_at"`
}

type CreateCommand struct {
	Id        uint   `json:"id" gorm:"primary_key"`
	Command   string `json:"command" binding:"required"`
	Arguments string `json:"arguments"`
}

type CreateAgentCommand struct {
	AgentID   uint   `json:"agent_id"` // 0 = broadcast to all agents
	Group     string `json:"group"`    // optional group_tag target
	Command   string `json:"command" binding:"required"`
	Arguments string `json:"arguments"`
}

type Output struct {
	Id            uint      `json:"id" gorm:"primary_key"`
	CommandID     uint      `json:"command_id"`
	AgentID       string    `json:"agent_id" binding:"required"`
	Given_command string    `json:"given_command"`
	Output        string    `json:"output" binding:"required"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// CommandExecution tracks which agents have already executed a broadcast (agent_id=0) command.
type CommandExecution struct {
	ID         uint      `json:"id" gorm:"primary_key"`
	CommandID  uint      `json:"command_id" gorm:"index:idx_cmd_agent,unique"`
	AgentID    uint      `json:"agent_id" gorm:"index:idx_cmd_agent,unique"`
	ExecutedAt time.Time `json:"executed_at" gorm:"autoCreateTime"`
}
