package detection

import (
	"strconv"
	"strings"

	"edr/Server/models"
	"edr/Server/notifications"
	"edr/Server/realtime"
)

var severityRank = map[string]int{
	"low":      1,
	"medium":   2,
	"high":     3,
	"critical": 4,
}

// EvaluateLog checks an incoming log against all enabled DetectionRules.
// If matched, it enriches the log's RuleID/MitreID/Severity and creates an Alert.
func EvaluateLog(logEntry *models.Log) {
	var rules []models.DetectionRule
	if err := models.DB.Where("enabled = ?", true).Find(&rules).Error; err != nil {
		return
	}

	eventLower := strings.ToLower(logEntry.Event)
	detailsLower := strings.ToLower(logEntry.Details)

	for _, rule := range rules {
		eventMatch := rule.EventPattern == "" || rule.EventPattern == "*" ||
			strings.Contains(eventLower, strings.ToLower(rule.EventPattern))
		if !eventMatch {
			continue
		}

		detailMatch := rule.DetailPattern == "" ||
			strings.Contains(detailsLower, strings.ToLower(rule.DetailPattern))
		if !detailMatch {
			continue
		}

		// Rule matched
		logEntry.RuleID = rule.RuleCode
		logEntry.MitreID = rule.MitreID
		if severityRank[strings.ToLower(rule.Severity)] > severityRank[strings.ToLower(logEntry.Severity)] {
			logEntry.Severity = strings.ToLower(rule.Severity)
		}

		alert := models.Alert{
			AgentID:     logEntry.AgentId,
			LogID:       logEntry.Id,
			Title:       rule.Name,
			Description: logEntry.Details,
			Severity:    rule.Severity,
			RuleID:      rule.RuleCode,
			MitreID:     rule.MitreID,
			Status:      "open",
		}
		if err := models.DB.Create(&alert).Error; err == nil {
			realtime.GlobalHub.PublishEvent("alert", alert)
			sevLower := strings.ToLower(alert.Severity)
			if sevLower == "high" || sevLower == "critical" {
				go notifications.SendAlertWebhook(alert)
			}
			runMatchingPlaybooks(rule.RuleCode, logEntry.AgentId)
		}
		// One primary rule match per log is enough to avoid alert flooding
		break
	}
}

func runMatchingPlaybooks(ruleCode, agentIDStr string) {
	var playbooks []models.Playbook
	if err := models.DB.Where("rule_code = ? AND enabled = ?", ruleCode, true).Find(&playbooks).Error; err != nil {
		return
	}
	agentIDInt, err := strconv.Atoi(agentIDStr)
	if err != nil || agentIDInt <= 0 {
		return
	}
	for _, pb := range playbooks {
		cmd := models.Command{
			AgentID: uint(agentIDInt),
			Command: pb.ActionCommand,
			Status:  "pending",
		}
		if err := models.DB.Create(&cmd).Error; err == nil {
			realtime.GlobalHub.NotifyCommand(agentIDStr, cmd)
		}
	}
}
