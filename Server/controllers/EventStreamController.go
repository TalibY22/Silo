package controllers

import (
	"io"
	"net/http"
	"time"

	"edr/Server/realtime"

	"github.com/gin-gonic/gin"
)

// StreamLogs provides a Server-Sent Events (SSE) stream of live logs and alerts to the UI.
func StreamLogs(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	ch := realtime.GlobalHub.SubscribeEvents()
	defer realtime.GlobalHub.UnsubscribeEvents(ch)

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	c.Stream(func(w io.Writer) bool {
		select {
		case msg, ok := <-ch:
			if !ok {
				return false
			}
			c.SSEvent("message", msg)
			return true
		case <-ticker.C:
			c.SSEvent("ping", "keepalive")
			return true
		case <-c.Request.Context().Done():
			return false
		}
	})
}

// StreamCommands provides an SSE stream for agents to receive commands immediately.
func StreamCommands(c *gin.Context) {
	agentID := c.Query("agent_id")
	if agentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agent_id required"})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	ch := realtime.GlobalHub.SubscribeCommands(agentID)
	defer realtime.GlobalHub.UnsubscribeCommands(agentID, ch)

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	c.Stream(func(w io.Writer) bool {
		select {
		case msg, ok := <-ch:
			if !ok {
				return false
			}
			c.SSEvent("command", msg)
			return true
		case <-ticker.C:
			c.SSEvent("ping", "keepalive")
			return true
		case <-c.Request.Context().Done():
			return false
		}
	})
}
