package emulator

import (
	"fmt"
	"os/exec"
	"runtime"

	"mlb-led-scoreboard/internal/logger"
)

// LaunchBrowser attempts to open the given URL in the default system browser.
// Returns an error if the browser cannot be launched.
func LaunchBrowser(url string, log *logger.Logger) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		// Try common Linux browsers in order of preference
		browsers := []string{"xdg-open", "x-www-browser", "firefox", "google-chrome", "chromium"}
		for _, browser := range browsers {
			if _, err := exec.LookPath(browser); err == nil {
				cmd = exec.Command(browser, url)
				break
			}
		}
		if cmd == nil {
			return fmt.Errorf("no suitable browser found on Linux (tried: %v)", browsers)
		}

	case "darwin":
		cmd = exec.Command("open", url)

	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)

	default:
		return fmt.Errorf("unsupported platform for browser launch: %s", runtime.GOOS)
	}

	log.Info("Launching browser: %s", url)

	// Start browser in background (don't wait for it to exit)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to launch browser: %w", err)
	}

	log.Debug("Browser launched successfully (PID: %d)", cmd.Process.Pid)
	return nil
}
