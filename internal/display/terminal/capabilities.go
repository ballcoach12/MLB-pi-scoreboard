package terminal

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"
)

// TerminalCapabilities represents detected terminal features and limitations
type TerminalCapabilities struct {
	IsTerminal         bool `json:"is_terminal"`
	SupportsColor      bool `json:"supports_color"`
	Supports24BitColor bool `json:"supports_24bit_color"`
	Width              int  `json:"width"`
	Height             int  `json:"height"`
	SupportsUnicode    bool `json:"supports_unicode"`
}

// DetectTerminalCapabilities analyzes the current terminal environment
func DetectTerminalCapabilities() (TerminalCapabilities, error) {
	caps := TerminalCapabilities{}

	// Check if output is connected to a terminal
	caps.IsTerminal = term.IsTerminal(int(os.Stdout.Fd()))

	if !caps.IsTerminal {
		return caps, fmt.Errorf("output is not connected to a terminal")
	}

	// Get terminal dimensions
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		// Fallback to environment variables
		width = getEnvInt("COLUMNS", 80)
		height = getEnvInt("LINES", 24)
	}
	caps.Width = width
	caps.Height = height

	// Detect color support
	caps.SupportsColor = detectColorSupport()
	caps.Supports24BitColor = detect24BitColorSupport()

	// Detect Unicode support (assume true for most modern terminals)
	caps.SupportsUnicode = detectUnicodeSupport()

	return caps, nil
}

// detectColorSupport checks if terminal supports ANSI colors
func detectColorSupport() bool {
	// Check various environment variables that indicate color support
	colorTerm := os.Getenv("COLORTERM")
	term := os.Getenv("TERM")

	// COLORTERM is the most reliable indicator
	if colorTerm != "" {
		return true
	}

	// Check TERM for color indicators
	if strings.Contains(term, "color") ||
		strings.Contains(term, "256") ||
		strings.Contains(term, "truecolor") {
		return true
	}

	// Known color-capable terminals
	colorTerms := []string{
		"xterm", "screen", "tmux", "rxvt", "konsole",
		"gnome", "mate", "vte", "mintty", "cygwin",
	}

	for _, colorTerm := range colorTerms {
		if strings.Contains(term, colorTerm) {
			return true
		}
	}

	return false
}

// detect24BitColorSupport checks for 24-bit (true color) support
func detect24BitColorSupport() bool {
	colorTerm := os.Getenv("COLORTERM")

	// Explicit 24-bit color support indicators
	return colorTerm == "truecolor" || colorTerm == "24bit"
}

// detectUnicodeSupport checks if terminal supports Unicode block characters
func detectUnicodeSupport() bool {
	// Most modern terminals support Unicode
	// Check for known problematic environments
	term := os.Getenv("TERM")

	// Basic terminals that might not support Unicode well
	if term == "dumb" || term == "vt100" || term == "vt220" {
		return false
	}

	// Check if we're in a minimal environment
	if os.Getenv("LANG") == "C" && os.Getenv("LC_ALL") == "C" {
		return false
	}

	// Default to true for most cases
	return true
}

// getEnvInt retrieves an integer environment variable with fallback
func getEnvInt(name string, fallback int) int {
	if val := os.Getenv(name); val != "" {
		if i, err := strconv.Atoi(val); err == nil && i > 0 {
			return i
		}
	}
	return fallback
}

// ValidateCapabilities checks if capabilities are sufficient for console display
func (caps TerminalCapabilities) ValidateCapabilities() error {
	if !caps.IsTerminal {
		return fmt.Errorf("console display requires interactive terminal")
	}

	if caps.Width < 10 || caps.Height < 5 {
		return fmt.Errorf("terminal too small for display (%dx%d)", caps.Width, caps.Height)
	}

	return nil
}

// String returns a human-readable description of capabilities
func (caps TerminalCapabilities) String() string {
	colorSupport := "No"
	if caps.Supports24BitColor {
		colorSupport = "24-bit"
	} else if caps.SupportsColor {
		colorSupport = "8/256-color"
	}

	unicode := "No"
	if caps.SupportsUnicode {
		unicode = "Yes"
	}

	return fmt.Sprintf("Terminal: %dx%d, Color: %s, Unicode: %s",
		caps.Width, caps.Height, colorSupport, unicode)
}
