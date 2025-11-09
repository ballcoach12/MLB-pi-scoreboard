package emulator

import (
	"fmt"

	"mlb-led-scoreboard/internal/logger"
)

// DisplayMode represents the current display mode
type DisplayMode int

const (
	// ModePhysical indicates output to physical LED matrix
	ModePhysical DisplayMode = iota
	// ModeEmulation indicates output to web-based emulator
	ModeEmulation
	// ModeHybrid indicates output to both physical and emulator
	ModeHybrid
)

// String returns the string representation of the display mode
func (dm DisplayMode) String() string {
	switch dm {
	case ModePhysical:
		return "Physical LED Matrix"
	case ModeEmulation:
		return "Web-Based Emulation"
	case ModeHybrid:
		return "Hybrid (Physical + Emulation)"
	default:
		return "Unknown"
	}
}

// ShortString returns a short string representation for compact logging
func (dm DisplayMode) ShortString() string {
	switch dm {
	case ModePhysical:
		return "PHYSICAL"
	case ModeEmulation:
		return "EMULATION"
	case ModeHybrid:
		return "HYBRID"
	default:
		return "UNKNOWN"
	}
}

// Indicator returns a visual indicator character for the mode
func (dm DisplayMode) Indicator() string {
	switch dm {
	case ModePhysical:
		return "🔴" // Red circle for physical hardware
	case ModeEmulation:
		return "🟢" // Green circle for emulation
	case ModeHybrid:
		return "🟡" // Yellow circle for hybrid
	default:
		return "⚪" // White circle for unknown
	}
}

// ModeIndicator manages the current display mode state
type ModeIndicator struct {
	currentMode DisplayMode
	log         *logger.Logger
}

// NewModeIndicator creates a new mode indicator
func NewModeIndicator(isEmulation bool, isPhysical bool, log *logger.Logger) *ModeIndicator {
	var mode DisplayMode
	if isEmulation && isPhysical {
		mode = ModeHybrid
	} else if isEmulation {
		mode = ModeEmulation
	} else {
		mode = ModePhysical
	}

	mi := &ModeIndicator{
		currentMode: mode,
		log:         log,
	}

	mi.logModeInfo()
	return mi
}

// GetMode returns the current display mode
func (mi *ModeIndicator) GetMode() DisplayMode {
	return mi.currentMode
}

// GetModeString returns the string representation of the current mode
func (mi *ModeIndicator) GetModeString() string {
	return mi.currentMode.String()
}

// GetModeShortString returns the short string representation
func (mi *ModeIndicator) GetModeShortString() string {
	return mi.currentMode.ShortString()
}

// GetIndicator returns the visual indicator for the current mode
func (mi *ModeIndicator) GetIndicator() string {
	return mi.currentMode.Indicator()
}

// IsEmulation returns true if emulation mode is active
func (mi *ModeIndicator) IsEmulation() bool {
	return mi.currentMode == ModeEmulation || mi.currentMode == ModeHybrid
}

// IsPhysical returns true if physical hardware mode is active
func (mi *ModeIndicator) IsPhysical() bool {
	return mi.currentMode == ModePhysical || mi.currentMode == ModeHybrid
}

// logModeInfo logs the current mode information
func (mi *ModeIndicator) logModeInfo() {
	mi.log.Info("Display Mode: %s %s", mi.currentMode.Indicator(), mi.currentMode.String())
}

// FormatStatusLine returns a formatted status line for display
func (mi *ModeIndicator) FormatStatusLine() string {
	return fmt.Sprintf("[%s %s]", mi.currentMode.Indicator(), mi.currentMode.ShortString())
}
