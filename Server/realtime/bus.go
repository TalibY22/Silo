package realtime

import (
	"encoding/json"
	"sync"
)

type EventMessage struct {
	Type string      `json:"type"` // "log", "alert", "command"
	Data interface{} `json:"data"`
}

type Hub struct {
	mu          sync.RWMutex
	subscribers map[chan string]struct{}
	cmdSubs     map[string]map[chan string]struct{} // agentID -> channels
}

var GlobalHub = &Hub{
	subscribers: make(map[chan string]struct{}),
	cmdSubs:     make(map[string]map[chan string]struct{}),
}

// SubscribeEvents registers a dashboard SSE client for logs and alerts.
func (h *Hub) SubscribeEvents() chan string {
	ch := make(chan string, 64)
	h.mu.Lock()
	h.subscribers[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

// UnsubscribeEvents removes a dashboard SSE client.
func (h *Hub) UnsubscribeEvents(ch chan string) {
	h.mu.Lock()
	delete(h.subscribers, ch)
	close(ch)
	h.mu.Unlock()
}

// PublishEvent broadcasts a log or alert to all connected dashboard clients.
func (h *Hub) PublishEvent(eventType string, data interface{}) {
	payload, err := json.Marshal(EventMessage{
		Type: eventType,
		Data: data,
	})
	if err != nil {
		return
	}
	msg := string(payload)

	h.mu.RLock()
	for ch := range h.subscribers {
		select {
		case ch <- msg:
		default:
			// Drop slow consumer messages rather than blocking ingestion
		}
	}
	h.mu.RUnlock()
}

// SubscribeCommands registers an agent SSE client for instant command delivery.
func (h *Hub) SubscribeCommands(agentID string) chan string {
	ch := make(chan string, 16)
	h.mu.Lock()
	if h.cmdSubs[agentID] == nil {
		h.cmdSubs[agentID] = make(map[chan string]struct{})
	}
	h.cmdSubs[agentID][ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

// UnsubscribeCommands removes an agent SSE client.
func (h *Hub) UnsubscribeCommands(agentID string, ch chan string) {
	h.mu.Lock()
	if subs, ok := h.cmdSubs[agentID]; ok {
		delete(subs, ch)
		if len(subs) == 0 {
			delete(h.cmdSubs, agentID)
		}
	}
	close(ch)
	h.mu.Unlock()
}

// NotifyCommand wakes up a connected agent (or all agents if agentID == "0").
func (h *Hub) NotifyCommand(agentID string, data interface{}) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}
	msg := string(payload)

	h.mu.RLock()
	defer h.mu.RUnlock()

	if agentID == "0" {
		for _, subs := range h.cmdSubs {
			for ch := range subs {
				select {
				case ch <- msg:
				default:
				}
			}
		}
		return
	}

	if subs, ok := h.cmdSubs[agentID]; ok {
		for ch := range subs {
			select {
			case ch <- msg:
			default:
			}
		}
	}
}
