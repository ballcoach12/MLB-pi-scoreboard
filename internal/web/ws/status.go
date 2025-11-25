package ws

import (
	"encoding/json"
	"time"
)

// StatusMessage represents a connection status update sent to clients
type StatusMessage struct {
	Type      string     `json:"type"`      // "status"
	Status    string     `json:"status"`    // "connected", "disconnected", "reconnecting"
	Timestamp int64      `json:"timestamp"` // Unix timestamp in milliseconds
	Message   string     `json:"message,omitempty"`
	Data      StatusData `json:"data,omitempty"`
}

// StatusData contains additional status information
type StatusData struct {
	ServerTime   int64  `json:"server_time,omitempty"`   // Server timestamp
	ClientCount  int    `json:"client_count,omitempty"`  // Number of connected clients
	FrameCount   uint64 `json:"frame_count,omitempty"`   // Total frames sent
	Uptime       int64  `json:"uptime,omitempty"`        // Server uptime in seconds
	PingLatency  int64  `json:"ping_latency,omitempty"`  // Last ping latency in ms
	ConnectionID string `json:"connection_id,omitempty"` // Unique connection identifier
}

// NewStatusMessage creates a new status message
func NewStatusMessage(status, message string, data StatusData) *StatusMessage {
	return &StatusMessage{
		Type:      "status",
		Status:    status,
		Timestamp: time.Now().UnixMilli(),
		Message:   message,
		Data:      data,
	}
}

// ToJSON converts the status message to JSON bytes
func (sm *StatusMessage) ToJSON() ([]byte, error) {
	return json.Marshal(sm)
}

// SendStatusUpdate sends a status message to the WebSocket connection
func (c *Connection) SendStatusUpdate(status, message string, data StatusData) error {
	statusMsg := NewStatusMessage(status, message, data)
	return c.SafeWriteJSON(statusMsg)
}

// SendHealthStatus is a convenience method that sends a health status update
func (c *Connection) SendHealthStatus() error {
	status := c.GetStatus()
	data := StatusData{
		ServerTime:   time.Now().UnixMilli(),
		PingLatency:  status.PingLatency.Milliseconds(),
		ConnectionID: status.ID,
	}
	return c.SendStatusUpdate("connected", "Health check", data)
}

// ConnectionStatus represents the current state of a WebSocket connection
type ConnectionStatus struct {
	ID               string        `json:"id"`
	ConnectedAt      time.Time     `json:"connected_at"`
	LastPingAt       time.Time     `json:"last_ping_at"`
	LastPongAt       time.Time     `json:"last_pong_at"`
	MessagesSent     uint64        `json:"messages_sent"`
	MessagesReceived uint64        `json:"messages_received"`
	PingLatency      time.Duration `json:"ping_latency"`
	IsAlive          bool          `json:"is_alive"`
}

// GetStatus returns the current connection status
func (c *Connection) GetStatus() *ConnectionStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return &ConnectionStatus{
		ID:               c.id,
		ConnectedAt:      c.connectedAt,
		LastPingAt:       c.lastPingAt,
		LastPongAt:       c.lastPongAt,
		MessagesSent:     c.messagesSent,
		MessagesReceived: c.messagesReceived,
		PingLatency:      c.pingLatency,
		IsAlive:          c.isAlive,
	}
}

// UpdatePingStats updates ping-related statistics
func (c *Connection) UpdatePingStats(latency time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.lastPingAt = time.Now()
	c.lastPongAt = time.Now()
	c.pingLatency = latency
	c.isAlive = true
}

// MarkMessageSent increments the sent message counter
func (c *Connection) MarkMessageSent() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messagesSent++
}

// MarkMessageReceived increments the received message counter
func (c *Connection) MarkMessageReceived() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messagesReceived++
}

// HealthCheck performs a health check and returns whether connection is healthy
func (c *Connection) HealthCheck() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Connection is unhealthy if no pong received in 2x pong wait period
	if time.Since(c.lastPongAt) > pongWait*2 {
		return false
	}

	return c.isAlive
}
