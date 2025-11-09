package ws

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/logger"

	"github.com/gorilla/websocket"
)

// Upgrader configuration for WebSocket connections.
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// TODO: In production restrict origins. For dev allow all.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Connection wraps a gorilla websocket with ping/pong and logging.
type Connection struct {
	*websocket.Conn
	log              *logger.Logger
	mu               sync.RWMutex
	id               string
	connectedAt      time.Time
	lastPingAt       time.Time
	lastPongAt       time.Time
	messagesSent     uint64
	messagesReceived uint64
	pingLatency      time.Duration
	isAlive          bool
}

// Upgrade upgrades an HTTP request to a WebSocket connection.
func Upgrade(w http.ResponseWriter, r *http.Request, log *logger.Logger) (*Connection, error) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	conn := &Connection{
		Conn:             c,
		log:              log.WithComponent("ws-conn"),
		id:               generateConnectionID(),
		connectedAt:      now,
		lastPingAt:       now,
		lastPongAt:       now,
		messagesSent:     0,
		messagesReceived: 0,
		pingLatency:      0,
		isAlive:          true,
	}

	// Set initial read deadline; pong handler will extend.
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(appData string) error {
		conn.mu.Lock()
		conn.lastPongAt = time.Now()
		conn.pingLatency = conn.lastPongAt.Sub(conn.lastPingAt)
		conn.mu.Unlock()
		// Extend read deadline on each pong.
		_ = conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	return conn, nil
}

const (
	pongWait   = 60 * time.Second
	pingPeriod = 30 * time.Second // < pongWait to ensure timely ping/pong
	writeWait  = 10 * time.Second
)

// generateConnectionID creates a unique ID for connection tracking.
func generateConnectionID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// StartPingLoop launches a goroutine that periodically sends ping frames until the connection closes.
func (c *Connection) StartPingLoop(stop <-chan struct{}) {
	ticker := time.NewTicker(pingPeriod)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.mu.Lock()
				c.lastPingAt = time.Now()
				c.mu.Unlock()
				c.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(writeWait))
			case <-stop:
				return
			}
		}
	}()
}

// SafeWriteJSON writes JSON with a write deadline.
func (c *Connection) SafeWriteJSON(v interface{}) error {
	_ = c.SetWriteDeadline(time.Now().Add(writeWait))
	err := c.WriteJSON(v)
	if err == nil {
		c.mu.Lock()
		c.messagesSent++
		c.mu.Unlock()
	}
	return err
}
