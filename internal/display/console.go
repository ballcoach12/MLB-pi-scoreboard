package display

import (
	"fmt"
	"image/color"

	"mlb-led-scoreboard/internal/display/terminal"
)

// ConsoleRenderer provides terminal-based LED matrix display emulation
type ConsoleRenderer struct {
	config        DisplayConfig
	logger        Logger
	capabilities  terminal.TerminalCapabilities
	buffer        *terminal.FrameBuffer
	colorRenderer *terminal.ColorRenderer
	initialized   bool
}

// NewConsoleRenderer creates a new console renderer instance
func NewConsoleRenderer(config DisplayConfig, logger Logger) (*ConsoleRenderer, error) {
	if config.Width <= 0 || config.Height <= 0 {
		return nil, ErrInvalidDimensions
	}

	renderer := &ConsoleRenderer{
		config:      config,
		logger:      logger,
		initialized: false,
	}

	return renderer, nil
}

// Initialize sets up terminal detection and console renderer
func (r *ConsoleRenderer) Initialize() error {
	r.logger.Debug("Initializing console renderer")

	// Detect terminal capabilities
	caps, err := terminal.DetectTerminalCapabilities()
	if err != nil {
		return fmt.Errorf("failed to detect terminal capabilities: %w", err)
	}
	r.capabilities = caps

	// Validate capabilities
	if err := caps.ValidateCapabilities(); err != nil {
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

	// Clear current buffer
	r.buffer.Clear()

	// Convert each pixel to terminal cell
	bufWidth, bufHeight := r.buffer.GetDimensions()
	for y := 0; y < height && y < bufHeight; y++ {
		for x := 0; x < width && x < bufWidth; x++ {
			if x < len(pixels[y]) {
				cell := r.colorRenderer.ConvertPixelToCell(pixels[y][x])
				if err := r.buffer.SetPixel(x, y, cell); err != nil {
					return fmt.Errorf("failed to set pixel (%d,%d): %w", x, y, err)
				}
			}
		}
	}

	// Get changes and render to terminal
	changes := r.buffer.GetDiff()
	if len(changes) > 0 {
		for _, change := range changes {
			// Position cursor and render cell
			fmt.Print(terminal.MoveCursor(change.Y+1, change.X+1))
			fmt.Print(r.colorRenderer.RenderCell(change.Cell))
		}

		// Commit changes
		r.buffer.Commit()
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

// Close cleans up the console renderer and restores terminal
func (r *ConsoleRenderer) Close() error {
	if r.initialized {
		// Restore terminal state
		fmt.Print(terminal.ResetTerminal())
		fmt.Print(terminal.ClearScreen())
		r.initialized = false
	}
	return nil
}
