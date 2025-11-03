package display

import (
	"fmt"
	"image/color"
	"strings"

	"mlb-led-scoreboard/internal/assets/logos"
	"mlb-led-scoreboard/internal/display/terminal"
)

// ConsoleRenderer provides terminal-based LED matrix display emulation
type ConsoleRenderer struct {
	config        DisplayConfig
	logger        *ConsoleAwareLogger
	capabilities  terminal.TerminalCapabilities
	buffer        *terminal.FrameBuffer
	colorRenderer *terminal.ColorRenderer
	logoRenderer  *terminal.LogoRenderer
	initialized   bool
}

// NewConsoleRenderer creates a new console renderer instance
func NewConsoleRenderer(config DisplayConfig, logger Logger) (*ConsoleRenderer, error) {
	if config.Width <= 0 || config.Height <= 0 {
		return nil, ErrInvalidDimensions
	}

	// Create console-aware logger wrapper
	consoleLogger := NewConsoleAwareLogger(logger)

	renderer := &ConsoleRenderer{
		config:      config,
		logger:      consoleLogger,
		initialized: false,
	}

	return renderer, nil
}

// Initialize sets up terminal detection and console renderer
func (r *ConsoleRenderer) Initialize() error {
	r.logger.Debug("Initializing console renderer")

	// Enable console mode to suppress logging output
	r.logger.SetConsoleMode(true)

	// Detect terminal capabilities
	caps, err := terminal.DetectTerminalCapabilities()
	if err != nil {
		r.logger.SetConsoleMode(false) // Restore logging for error
		return fmt.Errorf("failed to detect terminal capabilities: %w", err)
	}
	r.capabilities = caps

	// Validate capabilities
	if err := caps.ValidateCapabilities(); err != nil {
		r.logger.SetConsoleMode(false) // Restore logging for error
		return fmt.Errorf("terminal capabilities insufficient: %w", err)
	}

	// Calculate display dimensions (clipped to terminal size)
	displayWidth := r.config.Width
	displayHeight := r.config.Height

	if displayWidth > caps.Width {
		displayWidth = caps.Width
		r.logger.Warn("Clipping display width from %d to %d to fit terminal", r.config.Width, caps.Width)
	}
	if displayHeight > caps.Height {
		displayHeight = caps.Height
		r.logger.Warn("Clipping display height from %d to %d to fit terminal", r.config.Height, caps.Height)
	}

	// Initialize frame buffer
	buffer, err := terminal.NewFrameBuffer(displayWidth, displayHeight)
	if err != nil {
		return fmt.Errorf("failed to create frame buffer: %w", err)
	}
	r.buffer = buffer

	// Initialize color renderer
	r.colorRenderer = terminal.NewColorRenderer(caps)

	// Initialize logo renderer
	r.logoRenderer = terminal.NewLogoRenderer(r.colorRenderer, r.config.LogoConfig, caps)

	// Set up terminal for display
	fmt.Print(terminal.HideCursor())
	fmt.Print(terminal.ClearScreen())

	r.initialized = true
	r.logger.Info("Console renderer initialized: %s", caps.String())

	return nil
}

// RenderFrame converts LED matrix pixels to terminal output
func (r *ConsoleRenderer) RenderFrame(pixels [][]color.Color) error {
	if !r.initialized {
		return fmt.Errorf("console renderer not initialized")
	}

	// Skip update if frame rate limiting is active
	if !r.buffer.ShouldUpdate() {
		return nil
	}

	// Convert pixels to terminal cells
	height := len(pixels)
	if height == 0 {
		return fmt.Errorf("no pixel data provided")
	}
	width := len(pixels[0])

	// Clear screen and position cursor at top-left
	fmt.Print(terminal.ClearScreen())
	fmt.Print(terminal.MoveCursor(1, 1))

	// Convert pixels to terminal cells and render row by row
	bufWidth, bufHeight := r.buffer.GetDimensions()

	// Render each row as a complete line
	for y := 0; y < height && y < bufHeight; y++ {
		// Build the complete row string
		var rowBuilder strings.Builder

		for x := 0; x < width && x < bufWidth; x++ {
			if x < len(pixels[y]) {
				cell := r.colorRenderer.ConvertPixelToCell(pixels[y][x])
				rowBuilder.WriteString(r.colorRenderer.RenderCell(cell))
			} else {
				rowBuilder.WriteString(" ") // Fill with spaces for missing pixels
			}
		}

		// Output the complete row
		fmt.Print(rowBuilder.String())
		fmt.Print("\033[0m") // Reset colors at end of row

		// Move to next line (except for last row)
		if y < height-1 && y < bufHeight-1 {
			fmt.Print("\n")
		}
	}

	return nil
}

// UpdatePixel updates a single pixel in the terminal display
func (r *ConsoleRenderer) UpdatePixel(x, y int, c color.Color) error {
	if !r.initialized {
		return fmt.Errorf("console renderer not initialized")
	}

	// Convert color to terminal cell
	cell := r.colorRenderer.ConvertPixelToCell(c)

	// Update buffer
	if err := r.buffer.SetPixel(x, y, cell); err != nil {
		return fmt.Errorf("failed to update pixel: %w", err)
	}

	// Render immediately for single pixel updates
	fmt.Print(terminal.MoveCursor(y+1, x+1))
	fmt.Print(r.colorRenderer.RenderCell(cell))

	return nil
}

// Clear resets the terminal display
func (r *ConsoleRenderer) Clear() error {
	if !r.initialized {
		return fmt.Errorf("console renderer not initialized")
	}

	// Clear terminal
	fmt.Print(terminal.ClearScreen())

	// Clear buffer
	r.buffer.Clear()
	r.buffer.Commit()

	return nil
}

// GetCapabilities returns the detected terminal capabilities
func (r *ConsoleRenderer) GetCapabilities() terminal.TerminalCapabilities {
	return r.capabilities
}

// IsAvailable checks if console output is possible
func (r *ConsoleRenderer) IsAvailable() bool {
	return r.initialized && r.capabilities.IsTerminal
}

// RenderTeamLogo renders a team logo at the specified position
func (r *ConsoleRenderer) RenderTeamLogo(teamCode string, x, y int) error {
	if !r.initialized {
		return fmt.Errorf("console renderer not initialized")
	}

	// Get logo cells from logo renderer
	cells, err := r.logoRenderer.RenderTeamLogo(teamCode, x, y)
	if err != nil {
		return fmt.Errorf("failed to render team logo: %w", err)
	}

	// Update buffer with logo cells
	for _, cell := range cells {
		if err := r.buffer.SetPixel(cell.X, cell.Y, cell.Cell); err != nil {
			r.logger.Warn("Failed to set logo pixel at (%d,%d): %v", cell.X, cell.Y, err)
			continue
		}
	}

	// Render changes to terminal
	changes := r.buffer.GetDiff()
	for _, change := range changes {
		fmt.Print(terminal.MoveCursor(change.Y+1, change.X+1))
		fmt.Print(r.colorRenderer.RenderCell(change.Cell))
	}

	// Commit changes
	r.buffer.Commit()

	return nil
}

// GetLogoDimensions returns the dimensions for a team logo
func (r *ConsoleRenderer) GetLogoDimensions(teamCode string) (width, height int, err error) {
	if !r.initialized {
		return 0, 0, fmt.Errorf("console renderer not initialized")
	}

	return r.logoRenderer.GetLogoDimensions(teamCode)
}

// RenderLogoPreview displays a preview of all team logos
func (r *ConsoleRenderer) RenderLogoPreview() error {
	if !r.initialized {
		return fmt.Errorf("console renderer not initialized")
	}

	// Get preview from logo renderer
	preview, err := r.logoRenderer.RenderLogoPreview()
	if err != nil {
		return fmt.Errorf("failed to generate logo preview: %w", err)
	}

	// Clear screen and display preview
	fmt.Print(terminal.ClearScreen())
	fmt.Print(preview)

	return nil
}

// UpdateLogoConfig updates the logo configuration
func (r *ConsoleRenderer) UpdateLogoConfig(config ...interface{}) error {
	// This would be used to update logo settings at runtime
	return r.logoRenderer.ValidateLogoConfig()
}

// GetLogoConfig returns the current logo configuration
func (r *ConsoleRenderer) GetLogoConfig() logos.LogoConfig {
	return r.logoRenderer.GetLogoConfig()
}

// EnableSilentMode enables or disables silent console mode (suppress logging)
func (r *ConsoleRenderer) EnableSilentMode(silent bool) {
	if r.logger != nil {
		r.logger.SetConsoleMode(silent)
	}
}

// Close cleans up the console renderer and restores terminal
func (r *ConsoleRenderer) Close() error {
	if r.initialized {
		// Restore terminal state
		fmt.Print(terminal.ResetTerminal())
		fmt.Print(terminal.ClearScreen())

		// Restore normal logging
		r.logger.SetConsoleMode(false)

		r.initialized = false
	}
	return nil
}
