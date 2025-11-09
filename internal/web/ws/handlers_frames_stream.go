package ws

import (
	"net/http"

	"mlb-led-scoreboard/internal/logger"
	"mlb-led-scoreboard/internal/web/emulator"
)

// NewFramesStreamHandler creates an HTTP handler that upgrades to WebSocket
// and streams DisplayFrame updates from the emulator hub.
func NewFramesStreamHandler(log *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Upgrade HTTP connection to WebSocket
		conn, err := Upgrade(w, r, log)
		if err != nil {
			log.Error("Failed to upgrade WebSocket: %v", err)
			return
		}
		defer conn.Close()

		// Subscribe to frame hub
		hub := emulator.GetHub()
		id, frameCh, unsubscribe := hub.Subscribe()
		defer unsubscribe()

		log.Info("WebSocket client %s connected for frame stream", id)

		// Track client connection in session manager
		sessionMgr := emulator.GetSessionManager()
		sessionMgr.IncrementClientCount()
		defer sessionMgr.DecrementClientCount()

		// Start ping loop for keepalive
		stop := make(chan struct{})
		defer close(stop)
		conn.StartPingLoop(stop)

		// Read loop (consume client messages, detect close)
		done := make(chan struct{})
		go func() {
			defer close(done)
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					log.Debug("WebSocket read error (client disconnect): %v", err)
					return
				}
			}
		}()

		// Write loop: stream frames to client
		for {
			select {
			case frame, ok := <-frameCh:
				if !ok {
					log.Info("Frame channel closed for client %s", id)
					return
				}
				if err := conn.SafeWriteJSON(frame); err != nil {
					log.Warn("Failed to send frame to client %s: %v", id, err)
					return
				}
			case <-done:
				log.Info("WebSocket client %s disconnected", id)
				return
			}
		}
	}
}
