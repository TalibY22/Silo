package notifications

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"edr/Server/models"
)

// SendAlertWebhook dispatches a notification to Slack, Discord, or any JSON webhook configured via SILO_WEBHOOK_URL.
func SendAlertWebhook(alert models.Alert) {
	webhookURL := strings.TrimSpace(os.Getenv("SILO_WEBHOOK_URL"))
	if webhookURL == "" {
		return
	}

	summary := fmt.Sprintf("[SILO EDR] %s Alert (%s) on Agent #%s: %s — %s",
		strings.ToUpper(alert.Severity), alert.RuleID, alert.AgentID, alert.Title, alert.Description)

	payload := map[string]interface{}{
		"text":    summary, // Slack format
		"content": summary, // Discord format
		"alert":   alert,   // Generic JSON consumers
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(webhookURL, "application/json", bytes.NewBuffer(body))
	if err == nil {
		resp.Body.Close()
	}
}
