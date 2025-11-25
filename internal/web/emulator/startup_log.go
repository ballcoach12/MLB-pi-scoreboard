package emulator

import (
	"fmt"

	"mlb-led-scoreboard/internal/logger"
)

// LogStartupInfo logs emulator startup information with a clickable URL.
func LogStartupInfo(log *logger.Logger, port int, matrixSize MatrixSize) {
	log.Info("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Info("  MLB LED Matrix Emulator Started")
	log.Info("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Info("")
	log.Info("  Matrix Size:     %s", matrixSize.String())
	log.Info("  Web Server:      http://localhost:%d", port)
	log.Info("  WebSocket:       ws://localhost:%d/api/emulation/frames", port)
	log.Info("")
	log.Info("  Open in browser: http://localhost:%d", port)
	log.Info("")
	log.Info("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

// GetEmulatorURL returns the emulator URL for the given port.
func GetEmulatorURL(port int) string {
	return fmt.Sprintf("http://localhost:%d", port)
}
