package emulator

import (
	"mlb-led-scoreboard/internal/logger"
	"sync"
)

var (
	globalHub     *Hub
	globalHubOnce sync.Once
	globalHubLog  *logger.Logger
)

// InitHub initializes the global emulator hub. Must be called before GetHub.
// Safe to call multiple times; only first call has effect.
func InitHub(log *logger.Logger) {
	globalHubOnce.Do(func() {
		globalHubLog = log
		globalHub = NewHub(log, 2)
		log.Info("Emulator frame hub initialized")
	})
}

// GetHub returns the global hub instance. Panics if InitHub was not called.
func GetHub() *Hub {
	if globalHub == nil {
		panic("emulator hub not initialized; call InitHub first")
	}
	return globalHub
}

// PublishFrame publishes a frame to the global hub. No-op if hub not initialized.
func PublishFrame(frame *DisplayFrame) {
	if globalHub != nil {
		globalHub.Publish(frame)
	}
}
