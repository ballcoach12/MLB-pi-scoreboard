package display

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"sync"
)

// EmulatedDisplay provides software emulation of LED matrix display
type EmulatedDisplay struct {
	config          DisplayConfig
	logger          Logger
	canvas          *EmulatedCanvas
	mutex           sync.RWMutex
	filename        string
	consoleRenderer *ConsoleRenderer
}

// EmulatedCanvas implements Canvas interface for software emulation
type EmulatedCanvas struct {
	img    *image.RGBA
	bounds image.Rectangle
	mutex  sync.RWMutex
}

// NewEmulatedDisplay creates a new emulated display
func NewEmulatedDisplay(config DisplayConfig, logger Logger) (*EmulatedDisplay, error) {
	if config.Width <= 0 || config.Height <= 0 {
		return nil, ErrInvalidDimensions
	}

	filename := config.EmulationFile
	if filename == "" {
		filename = "display_output.png"
	}

	bounds := image.Rect(0, 0, config.Width, config.Height)
	img := image.NewRGBA(bounds)

	// Initialize with black background
	draw.Draw(img, bounds, &image.Uniform{ColorBlack}, image.Point{}, draw.Src)

	canvas := &EmulatedCanvas{
		img:    img,
		bounds: bounds,
	}

	display := &EmulatedDisplay{
		config:   config,
		logger:   logger,
		canvas:   canvas,
		filename: filename,
	}

	// Initialize console renderer if console output is enabled
	if config.ConsoleOutput {
		consoleRenderer, err := NewConsoleRenderer(config, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create console renderer: %w", err)
		}
		display.consoleRenderer = consoleRenderer
	}

	return display, nil
}

// Initialize initializes the emulated display
func (d *EmulatedDisplay) Initialize() error {
	d.logger.Debug("Initializing emulated display %dx%d", d.config.Width, d.config.Height)

	// Initialize console renderer if present
	if d.consoleRenderer != nil {
		if err := d.consoleRenderer.Initialize(); err != nil {
			return fmt.Errorf("failed to initialize console renderer: %w", err)
		}
	}

	return d.Clear()
}

// Close closes the emulated display
func (d *EmulatedDisplay) Close() error {
	d.logger.Debug("Closing emulated display")

	// Clean up console renderer if present
	if d.consoleRenderer != nil {
		if err := d.consoleRenderer.Close(); err != nil {
			d.logger.Error("Failed to close console renderer: %v", err)
		}
	}

	return nil
}

// Clear clears the display
func (d *EmulatedDisplay) Clear() error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.canvas.Clear()
	return nil
}

// Show saves the current display state to file (for emulation)
func (d *EmulatedDisplay) Show() error {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	// If console output is enabled, render to terminal
	if d.config.ConsoleOutput && d.consoleRenderer != nil {
		// Convert canvas to pixel array
		pixels := d.canvasToPixels()

		// Render to console (logging is suppressed inside console renderer)
		if err := d.consoleRenderer.RenderFrame(pixels); err != nil {
			return fmt.Errorf("failed to render to console: %w", err)
		}

		// Don't log debug messages when console is active
		return nil
	}

	// Default behavior: save current state to PNG file
	file, err := os.Create(d.filename)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	if err := png.Encode(file, d.canvas.img); err != nil {
		return fmt.Errorf("failed to encode PNG: %w", err)
	}

	d.logger.Debug("Display output saved to %s", d.filename)
	return nil
}

// canvasToPixels converts the internal canvas to a 2D color array for console rendering
func (d *EmulatedDisplay) canvasToPixels() [][]color.Color {
	width := d.canvas.bounds.Dx()
	height := d.canvas.bounds.Dy()

	pixels := make([][]color.Color, height)
	for y := 0; y < height; y++ {
		pixels[y] = make([]color.Color, width)
		for x := 0; x < width; x++ {
			pixels[y][x] = d.canvas.img.At(x, y)
		}
	}

	return pixels
}

// SetBrightness sets the display brightness (emulated)
func (d *EmulatedDisplay) SetBrightness(brightness int) error {
	if brightness < 1 || brightness > 100 {
		return ErrInvalidBrightness
	}

	d.config.Brightness = brightness
	d.logger.Debug("Set brightness to %d%% (emulated)", brightness)
	return nil
}

// Drawing primitives

// SetPixel sets a single pixel
func (d *EmulatedDisplay) SetPixel(x, y int, c color.Color) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	if x < 0 || x >= d.config.Width || y < 0 || y >= d.config.Height {
		return fmt.Errorf("pixel coordinates out of bounds: (%d, %d)", x, y)
	}

	d.canvas.Set(x, y, c)
	return nil
}

// GetPixel gets a single pixel color
func (d *EmulatedDisplay) GetPixel(x, y int) color.Color {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	return d.canvas.At(x, y)
}

// DrawLine draws a line between two points
func (d *EmulatedDisplay) DrawLine(x1, y1, x2, y2 int, c color.Color) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.canvas.DrawLine(x1, y1, x2, y2, c)
	return nil
}

// DrawRect draws a rectangle outline
func (d *EmulatedDisplay) DrawRect(x, y, width, height int, c color.Color) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.canvas.DrawRect(x, y, width, height, c)
	return nil
}

// FillRect draws a filled rectangle
func (d *EmulatedDisplay) FillRect(x, y, width, height int, c color.Color) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.canvas.FillRect(x, y, width, height, c)
	return nil
}

// DrawCircle draws a circle outline
func (d *EmulatedDisplay) DrawCircle(x, y, radius int, c color.Color) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.canvas.DrawCircle(x, y, radius, c)
	return nil
}

// FillCircle draws a filled circle
func (d *EmulatedDisplay) FillCircle(x, y, radius int, c color.Color) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.canvas.FillCircle(x, y, radius, c)
	return nil
}

// Text rendering (basic implementation)
func (d *EmulatedDisplay) DrawText(text string, x, y int, c color.Color, font Font) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	return d.canvas.DrawText(text, x, y, c, font)
}

func (d *EmulatedDisplay) MeasureText(text string, font Font) (width, height int) {
	if font == nil {
		return len(text) * 6, 8 // Default simple font metrics
	}
	return font.MeasureString(text)
}

// Image operations
func (d *EmulatedDisplay) DrawImage(img image.Image, x, y int) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	bounds := img.Bounds()
	destRect := bounds.Add(image.Pt(x, y))
	draw.Draw(d.canvas.img, destRect, img, bounds.Min, draw.Over)
	return nil
}

func (d *EmulatedDisplay) DrawImageScaled(img image.Image, x, y, width, height int) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// Create a temporary scaled image
	scaledImg := image.NewRGBA(image.Rect(0, 0, width, height))

	// Simple nearest-neighbor scaling
	srcBounds := img.Bounds()
	srcWidth := srcBounds.Dx()
	srcHeight := srcBounds.Dy()

	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			srcX := (dx * srcWidth) / width
			srcY := (dy * srcHeight) / height
			scaledImg.Set(dx, dy, img.At(srcBounds.Min.X+srcX, srcBounds.Min.Y+srcY))
		}
	}

	// Draw the scaled image
	destRect := image.Rect(x, y, x+width, y+height)
	draw.Draw(d.canvas.img, destRect, scaledImg, image.Point{}, draw.Over)
	return nil
}

// Buffer operations
func (d *EmulatedDisplay) GetCanvas() Canvas {
	return d.canvas
}

func (d *EmulatedDisplay) SwapBuffers() error {
	// In emulation, we just call Show
	return d.Show()
}

// Properties
func (d *EmulatedDisplay) Width() int {
	return d.config.Width
}

func (d *EmulatedDisplay) Height() int {
	return d.config.Height
}

func (d *EmulatedDisplay) ColorModel() color.Model {
	return color.RGBAModel
}

// EmulatedCanvas implementation

// Set sets a pixel color
func (c *EmulatedCanvas) Set(x, y int, col color.Color) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if x >= 0 && x < c.bounds.Dx() && y >= 0 && y < c.bounds.Dy() {
		c.img.Set(x, y, col)
	}
}

// At gets a pixel color
func (c *EmulatedCanvas) At(x, y int) color.Color {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if x >= 0 && x < c.bounds.Dx() && y >= 0 && y < c.bounds.Dy() {
		return c.img.At(x, y)
	}
	return ColorBlack
}

// Clear clears the canvas
func (c *EmulatedCanvas) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	draw.Draw(c.img, c.bounds, &image.Uniform{ColorBlack}, image.Point{}, draw.Src)
}

// DrawText draws text (basic implementation)
func (c *EmulatedCanvas) DrawText(text string, x, y int, col color.Color, font Font) error {
	if font != nil {
		// Use provided font
		currentX := x
		for _, char := range text {
			width := font.DrawChar(c, char, currentX, y, col)
			currentX += width
		}
	} else {
		// Simple fallback - draw basic pixels for each character
		currentX := x
		for i := 0; i < len(text); i++ {
			// Very basic character rendering (just rectangles)
			c.FillRect(currentX, y, 4, 6, col)
			currentX += 6
		}
	}
	return nil
}

// Shape drawing methods

// DrawLine implements Bresenham's line algorithm
func (c *EmulatedCanvas) DrawLine(x1, y1, x2, y2 int, col color.Color) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	dx := abs(x2 - x1)
	dy := abs(y2 - y1)

	var sx, sy int
	if x1 < x2 {
		sx = 1
	} else {
		sx = -1
	}
	if y1 < y2 {
		sy = 1
	} else {
		sy = -1
	}

	err := dx - dy
	x, y := x1, y1

	for {
		c.img.Set(x, y, col)

		if x == x2 && y == y2 {
			break
		}

		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
}

// DrawRect draws a rectangle outline
func (c *EmulatedCanvas) DrawRect(x, y, width, height int, col color.Color) {
	// Draw four lines to make rectangle
	c.DrawLine(x, y, x+width-1, y, col)                   // Top
	c.DrawLine(x, y+height-1, x+width-1, y+height-1, col) // Bottom
	c.DrawLine(x, y, x, y+height-1, col)                  // Left
	c.DrawLine(x+width-1, y, x+width-1, y+height-1, col)  // Right
}

// FillRect fills a rectangle
func (c *EmulatedCanvas) FillRect(x, y, width, height int, col color.Color) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	rect := image.Rect(x, y, x+width, y+height)
	draw.Draw(c.img, rect, &image.Uniform{col}, image.Point{}, draw.Src)
}

// DrawCircle draws a circle outline using midpoint circle algorithm
func (c *EmulatedCanvas) DrawCircle(centerX, centerY, radius int, col color.Color) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	x := radius
	y := 0
	err := 0

	for x >= y {
		c.img.Set(centerX+x, centerY+y, col)
		c.img.Set(centerX+y, centerY+x, col)
		c.img.Set(centerX-y, centerY+x, col)
		c.img.Set(centerX-x, centerY+y, col)
		c.img.Set(centerX-x, centerY-y, col)
		c.img.Set(centerX-y, centerY-x, col)
		c.img.Set(centerX+y, centerY-x, col)
		c.img.Set(centerX+x, centerY-y, col)

		if err <= 0 {
			y++
			err += 2*y + 1
		}

		if err > 0 {
			x--
			err -= 2*x + 1
		}
	}
}

// FillCircle fills a circle
func (c *EmulatedCanvas) FillCircle(centerX, centerY, radius int, col color.Color) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				c.img.Set(centerX+x, centerY+y, col)
			}
		}
	}
}

// Bounds returns the canvas bounds
func (c *EmulatedCanvas) Bounds() image.Rectangle {
	return c.bounds
}

// ColorModel returns the color model
func (c *EmulatedCanvas) ColorModel() color.Model {
	return color.RGBAModel
}

// Helper function
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
