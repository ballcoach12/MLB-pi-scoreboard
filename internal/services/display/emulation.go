package display

import (
	"fmt"
	"image/color"

	"mlb-led-scoreboard/internal/display"
)

// EmulationService provides emulation-specific display functionality
type EmulationService struct {
	service *Service
}

// NewEmulationService creates a new emulation service wrapper
func NewEmulationService(service *Service) *EmulationService {
	return &EmulationService{
		service: service,
	}
}

// EnableEmulation enables emulation mode (FR-016)
func (e *EmulationService) EnableEmulation() error {
	return e.service.SetEmulationMode(true)
}

// DisableEmulation disables emulation mode and switches to hardware
func (e *EmulationService) DisableEmulation() error {
	return e.service.SetEmulationMode(false)
}

// IsEmulationActive returns whether emulation mode is currently active
func (e *EmulationService) IsEmulationActive() bool {
	return e.service.IsEmulationMode()
}

// GetEmulationOutput returns the current emulation output file path
func (e *EmulationService) GetEmulationOutput() string {
	if e.service.display == nil {
		return ""
	}

	// This would return the emulation file path in a real implementation
	return e.service.displayConfig.EmulationFile
}

// SetEmulationOutput configures the emulation output file
func (e *EmulationService) SetEmulationOutput(filename string) error {
	if !e.service.IsEmulationMode() {
		return fmt.Errorf("emulation mode not active")
	}

	e.service.displayConfig.EmulationFile = filename
	e.service.logger.Info("Emulation output file set to: %s", filename)
	return nil
}

// EnableConsoleOutput enables console-based emulation output
func (e *EmulationService) EnableConsoleOutput() error {
	if !e.service.IsEmulationMode() {
		return fmt.Errorf("emulation mode not active")
	}

	e.service.displayConfig.ConsoleOutput = true
	e.service.logger.Info("Console output enabled for emulation")
	return nil
}

// DisableConsoleOutput disables console-based emulation output
func (e *EmulationService) DisableConsoleOutput() error {
	if !e.service.IsEmulationMode() {
		return fmt.Errorf("emulation mode not active")
	}

	e.service.displayConfig.ConsoleOutput = false
	e.service.logger.Info("Console output disabled for emulation")
	return nil
}

// TestEmulationRendering performs emulation-specific rendering tests
func (e *EmulationService) TestEmulationRendering() error {
	if !e.service.IsEmulationMode() {
		return fmt.Errorf("emulation mode not active")
	}

	e.service.logger.Info("Testing emulation rendering...")

	// Clear display
	if err := e.service.Clear(); err != nil {
		return fmt.Errorf("failed to clear display: %w", err)
	}

	canvas := e.service.display.GetCanvas()
	if canvas == nil {
		return fmt.Errorf("no canvas available")
	}

	// Test different colors and patterns
	colors := []color.Color{
		display.ColorRed,
		display.ColorGreen,
		display.ColorBlue,
		display.ColorYellow,
		display.ColorCyan,
		display.ColorMagenta,
		display.ColorWhite,
	}

	// Draw color bars
	width, height := e.service.capabilities.Width, e.service.capabilities.Height
	barWidth := width / len(colors)

	for i, col := range colors {
		x := i * barWidth
		for dx := 0; dx < barWidth && x+dx < width; dx++ {
			for dy := 0; dy < height/2; dy++ {
				canvas.Set(x+dx, dy, col)
			}
		}
	}

	// Draw test pattern in bottom half
	for x := 0; x < width; x++ {
		for y := height / 2; y < height; y++ {
			if (x+y)%2 == 0 {
				canvas.Set(x, y, display.ColorWhite)
			} else {
				canvas.Set(x, y, display.ColorBlack)
			}
		}
	}

	// Update display
	if err := e.service.display.Show(); err != nil {
		return fmt.Errorf("failed to show display: %w", err)
	}

	e.service.logger.Info("Emulation rendering test completed")
	return nil
}

// GetEmulationCapabilities returns capabilities specific to emulation mode
func (e *EmulationService) GetEmulationCapabilities() EmulationCapabilities {
	return EmulationCapabilities{
		OutputFormats:   []string{"png", "console"},
		MaxResolution:   [2]int{128, 64}, // Maximum supported resolution
		ColorDepth:      24,
		RefreshRateHz:   60,
		MemoryBuffering: true,
		Features: []string{
			"png_export",
			"console_preview",
			"pixel_perfect_emulation",
			"development_mode",
		},
	}
}

// EmulationCapabilities represents emulation-specific capabilities
type EmulationCapabilities struct {
	OutputFormats   []string `json:"output_formats"`
	MaxResolution   [2]int   `json:"max_resolution"`
	ColorDepth      int      `json:"color_depth"`
	RefreshRateHz   int      `json:"refresh_rate_hz"`
	MemoryBuffering bool     `json:"memory_buffering"`
	Features        []string `json:"features"`
}

// EmulationStats provides statistics about emulation performance
type EmulationStats struct {
	FramesRendered   int64   `json:"frames_rendered"`
	PixelsDrawn      int64   `json:"pixels_drawn"`
	AverageFrameTime float64 `json:"average_frame_time_ms"`
	MemoryUsageMB    float64 `json:"memory_usage_mb"`
	OutputFileSize   int64   `json:"output_file_size_bytes"`
}

// GetEmulationStats returns performance statistics for emulation mode
func (e *EmulationService) GetEmulationStats() EmulationStats {
	// In a real implementation, these would be tracked
	return EmulationStats{
		FramesRendered:   0,     // Would track actual frames
		PixelsDrawn:      0,     // Would track actual pixel operations
		AverageFrameTime: 16.67, // ~60fps
		MemoryUsageMB:    2.0,   // Estimated memory usage
		OutputFileSize:   0,     // Would check actual file size
	}
}
