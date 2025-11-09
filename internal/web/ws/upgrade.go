package ws

import (
	"net/http"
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
	log *logger.Logger
}

// Upgrade upgrades an HTTP request to a WebSocket connection.
func Upgrade(w http.ResponseWriter, r *http.Request, log *logger.Logger) (*Connection, error) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return nil, err
	}
	conn := &Connection{Conn: c, log: log.WithComponent("ws-conn")}
	// Set initial read deadline; pong handler will extend.
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(appData string) error {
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

// StartPingLoop launches a goroutine that periodically sends ping frames until the connection closes.
func (c *Connection) StartPingLoop(stop <-chan struct{}) {
	ticker := time.NewTicker(pingPeriod)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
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
	return c.WriteJSON(v)
}
