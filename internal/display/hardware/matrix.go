package hardware

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"runtime"
	"sync"
	"time"
)

// Common colors for LED matrices
var (
	ColorBlack   = color.RGBA{0, 0, 0, 255}
	ColorWhite   = color.RGBA{255, 255, 255, 255}
	ColorRed     = color.RGBA{255, 0, 0, 255}
	ColorGreen   = color.RGBA{0, 255, 0, 255}
	ColorBlue    = color.RGBA{0, 0, 255, 255}
	ColorYellow  = color.RGBA{255, 255, 0, 255}
	ColorCyan    = color.RGBA{0, 255, 255, 255}
	ColorMagenta = color.RGBA{255, 0, 255, 255}
	ColorOrange  = color.RGBA{255, 165, 0, 255}
)

// Matrix represents a hardware LED matrix interface with go-rpi-rgb-led-matrix bindings (FR-027)
type Matrix struct {
	config       MatrixConfig
	gpioManager  *GPIOManager
	hardwareInfo *HardwareInfo
	canvas       *MatrixCanvas
	mutex        sync.RWMutex
	initialized  bool
	brightness   int
	logger       Logger

	// Runtime matrix instance (would be C library handle in production)
	matrixHandle uintptr
	canvasHandle uintptr
}

// Logger interface for hardware operations
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// NewMatrix creates a new LED matrix instance
func NewMatrix(config MatrixConfig, logger Logger) (*Matrix, error) {
	if logger == nil {
		return nil, fmt.Errorf("logger is required")
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid matrix configuration: %w", err)
	}

	gpioManager := NewGPIOManager(&config)

	// Detect hardware capabilities (FR-002)
	hardwareInfo, err := gpioManager.DetectHardware()
	if err != nil {
		return nil, fmt.Errorf("hardware detection failed: %w", err)
	}

	if !hardwareInfo.IsSupported {
		return nil, fmt.Errorf("hardware not supported: %s", hardwareInfo.ErrorMessage)
	}

	// Create matrix canvas
	canvas := NewMatrixCanvas(config.GetTotalWidth(), config.GetTotalHeight())

	matrix := &Matrix{
		config:       config,
		gpioManager:  gpioManager,
		hardwareInfo: hardwareInfo,
		canvas:       canvas,
		brightness:   config.Brightness,
		logger:       logger,
	}

	logger.Info("Matrix created: %s", config.String())
	logger.Info("Hardware: %s", hardwareInfo.BoardModel)

	if len(hardwareInfo.Warnings) > 0 {
		for _, warning := range hardwareInfo.Warnings {
			logger.Warn("Hardware warning: %s", warning)
		}
	}

	if len(hardwareInfo.Recommendations) > 0 {
		for _, rec := range hardwareInfo.Recommendations {
			logger.Info("Hardware recommendation: %s", rec)
		}
	}

	return matrix, nil
}

// Initialize initializes the LED matrix hardware (FR-027)
func (m *Matrix) Initialize() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.initialized {
		return fmt.Errorf("matrix already initialized")
	}

	// Validate GPIO configuration (FR-025)
	if err := m.gpioManager.ValidateGPIOConfiguration(); err != nil {
		return fmt.Errorf("GPIO validation failed: %w", err)
	}

	m.logger.Info("Initializing LED matrix hardware...")

	// Check platform support
	if runtime.GOOS != "linux" || (runtime.GOARCH != "arm" && runtime.GOARCH != "arm64") {
		m.logger.Warn("Running on unsupported platform %s/%s - using simulation mode",
			runtime.GOOS, runtime.GOARCH)
		return m.initializeSimulation()
	}

	// In production, this would initialize the rpi-rgb-led-matrix library:
	// return m.initializeHardware()

	// For now, use simulation
	return m.initializeSimulation()
}

// initializeSimulation initializes simulation mode for development
func (m *Matrix) initializeSimulation() error {
	m.logger.Info("Matrix initialized in simulation mode")
	m.logger.Info("Matrix configuration: %s", m.config.String())
	m.logger.Info("GPIO mapping: %s", m.config.HardwareMapping)

	m.initialized = true
	return nil
}

// initializeHardware would initialize actual hardware (FR-027)
func (m *Matrix) initializeHardware() error {
	// In production, this would contain CGO calls to rpi-rgb-led-matrix:
	/*
		Configuration:
		- Create RGBLedMatrixOptions struct
		- Set matrix dimensions (rows, cols, chain_length, parallel)
		- Configure PWM settings (pwm_bits, pwm_lsb_nanoseconds)
		- Set GPIO mapping and hardware settings
		- Initialize matrix with led_matrix_create_from_options()
		- Create offscreen canvas with led_matrix_create_offscreen_canvas()

		Error handling:
		- Check for initialization failures
		- Validate hardware compatibility
		- Handle permission issues (require root or gpio group)

		Example CGO integration:
		```c
		struct RGBLedMatrixOptions options;
		memset(&options, 0, sizeof(options));
		options.rows = m.config.Rows;
		options.cols = m.config.Cols;
		options.chain_length = m.config.ChainLen;
		options.parallel = m.config.Parallel;
		options.pwm_bits = m.config.PWMBits;
		options.pwm_lsb_nanoseconds = m.config.PWMLSBNanosec;
		options.brightness = m.config.Brightness;
		options.hardware_mapping = m.config.HardwareMapping;
		options.gpio_slowdown = m.config.GPIOSlowdown;

		struct RGBLedMatrix* matrix = led_matrix_create_from_options(&options, NULL, NULL);
		if (!matrix) {
			return "Failed to create matrix";
		}

		struct LedCanvas* canvas = led_matrix_create_offscreen_canvas(matrix);
		if (!canvas) {
			led_matrix_delete(matrix);
			return "Failed to create canvas";
		}
		```
	*/

	m.logger.Info("Hardware matrix initialization not yet implemented")
	return fmt.Errorf("hardware matrix requires rpi-rgb-led-matrix library integration")
}

// Close shuts down the LED matrix
func (m *Matrix) Close() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if !m.initialized {
		return nil
	}

	m.logger.Info("Shutting down LED matrix")

	// In production, this would clean up hardware resources:
	// - led_matrix_delete(matrix)
	// - Release GPIO pins
	// - Clean up any background threads

	m.initialized = false
	m.logger.Info("LED matrix shut down")
	return nil
}

// Clear clears the matrix display
func (m *Matrix) Clear() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if !m.initialized {
		return fmt.Errorf("matrix not initialized")
	}

	m.canvas.Clear()
	m.logger.Debug("Matrix cleared")
	return nil
}

// Show displays the current canvas on the LED matrix
func (m *Matrix) Show() error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if !m.initialized {
		return fmt.Errorf("matrix not initialized")
	}

	// In production, this would swap buffers and display:
	// canvas = led_matrix_swap_on_vsync(matrix, canvas)

	m.logger.Debug("Matrix display updated")
	return nil
}

// SetBrightness adjusts the matrix brightness
func (m *Matrix) SetBrightness(brightness int) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if brightness < 1 || brightness > 100 {
		return fmt.Errorf("brightness must be between 1 and 100, got %d", brightness)
	}

	if !m.initialized {
		return fmt.Errorf("matrix not initialized")
	}

	m.brightness = brightness

	// In production, this would set hardware brightness:
	// led_matrix_set_brightness(matrix, brightness)

	m.logger.Debug("Matrix brightness set to %d%%", brightness)
	return nil
}

// GetBrightness returns the current brightness
func (m *Matrix) GetBrightness() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return m.brightness
}

// SetPixel sets a single pixel on the matrix
func (m *Matrix) SetPixel(x, y int, c color.Color) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if !m.initialized {
		return fmt.Errorf("matrix not initialized")
	}

	// Bounds checking
	if x < 0 || x >= m.config.GetTotalWidth() || y < 0 || y >= m.config.GetTotalHeight() {
		return nil // Silently ignore out-of-bounds pixels
	}

	m.canvas.Set(x, y, c)

	// In production, this would set pixel on hardware:
	// r, g, b, _ := c.RGBA()
	// led_canvas_set_pixel(canvas, x, y, uint8(r>>8), uint8(g>>8), uint8(b>>8))

	return nil
}

// GetPixel gets the color of a pixel from the canvas
func (m *Matrix) GetPixel(x, y int) color.Color {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if x < 0 || x >= m.config.GetTotalWidth() || y < 0 || y >= m.config.GetTotalHeight() {
		return color.RGBA{0, 0, 0, 255} // Black for out-of-bounds
	}

	return m.canvas.At(x, y)
}

// GetCanvas returns the matrix canvas for drawing operations
func (m *Matrix) GetCanvas() *MatrixCanvas {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return m.canvas
}

// GetConfig returns the matrix configuration
func (m *Matrix) GetConfig() MatrixConfig {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return m.config
}

// GetHardwareInfo returns detected hardware information
func (m *Matrix) GetHardwareInfo() *HardwareInfo {
	return m.hardwareInfo
}

// IsInitialized returns whether the matrix is initialized
func (m *Matrix) IsInitialized() bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return m.initialized
}

// GetDimensions returns matrix dimensions
func (m *Matrix) GetDimensions() (width, height int) {
	return m.config.GetTotalWidth(), m.config.GetTotalHeight()
}

// WaitForRefresh waits for the next display refresh cycle
func (m *Matrix) WaitForRefresh(ctx context.Context) error {
	if !m.initialized {
		return fmt.Errorf("matrix not initialized")
	}

	// Calculate refresh interval based on PWM frequency
	refreshRate := m.config.PWMFrequency
	if refreshRate <= 0 {
		refreshRate = 60 // Default to 60Hz
	}

	refreshInterval := time.Second / time.Duration(refreshRate)

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(refreshInterval):
		return nil
	}
}

// GetRefreshRate returns the current refresh rate in Hz
func (m *Matrix) GetRefreshRate() int {
	if m.config.PWMFrequency > 0 {
		return m.config.PWMFrequency
	}
	return 60 // Default refresh rate
}

// MatrixCanvas provides a drawing surface for the LED matrix
type MatrixCanvas struct {
	width  int
	height int
	pixels [][]color.Color
	mutex  sync.RWMutex
}

// NewMatrixCanvas creates a new matrix canvas
func NewMatrixCanvas(width, height int) *MatrixCanvas {
	pixels := make([][]color.Color, height)
	for y := range pixels {
		pixels[y] = make([]color.Color, width)
		for x := range pixels[y] {
			pixels[y][x] = color.RGBA{0, 0, 0, 255} // Initialize to black
		}
	}

	return &MatrixCanvas{
		width:  width,
		height: height,
		pixels: pixels,
	}
}

// Set sets a pixel color
func (c *MatrixCanvas) Set(x, y int, col color.Color) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if x >= 0 && x < c.width && y >= 0 && y < c.height {
		c.pixels[y][x] = col
	}
}

// At returns the color at the given coordinates
func (c *MatrixCanvas) At(x, y int) color.Color {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if x >= 0 && x < c.width && y >= 0 && y < c.height {
		return c.pixels[y][x]
	}
	return color.RGBA{0, 0, 0, 255}
}

// Clear clears the canvas to black
func (c *MatrixCanvas) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	black := color.RGBA{0, 0, 0, 255}
	for y := 0; y < c.height; y++ {
		for x := 0; x < c.width; x++ {
			c.pixels[y][x] = black
		}
	}
}

// FillRect fills a rectangle with the given color
func (c *MatrixCanvas) FillRect(x, y, width, height int, col color.Color) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			px, py := x+dx, y+dy
			if px >= 0 && px < c.width && py >= 0 && py < c.height {
				c.pixels[py][px] = col
			}
		}
	}
}

// DrawRect draws a rectangle outline with the given color
func (c *MatrixCanvas) DrawRect(x, y, width, height int, col color.Color) {
	// Draw top and bottom lines
	for dx := 0; dx < width; dx++ {
		c.Set(x+dx, y, col)          // Top
		c.Set(x+dx, y+height-1, col) // Bottom
	}

	// Draw left and right lines
	for dy := 0; dy < height; dy++ {
		c.Set(x, y+dy, col)         // Left
		c.Set(x+width-1, y+dy, col) // Right
	}
}

// Bounds returns the canvas bounds
func (c *MatrixCanvas) Bounds() image.Rectangle {
	return image.Rect(0, 0, c.width, c.height)
}

// ColorModel returns the color model
func (c *MatrixCanvas) ColorModel() color.Model {
	return color.RGBAModel
}

// Width returns canvas width
func (c *MatrixCanvas) Width() int {
	return c.width
}

// Height returns canvas height
func (c *MatrixCanvas) Height() int {
	return c.height
}

// GetPixelData returns a copy of the pixel data for external processing
func (c *MatrixCanvas) GetPixelData() [][]color.Color {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Create a deep copy
	data := make([][]color.Color, c.height)
	for y := range data {
		data[y] = make([]color.Color, c.width)
		copy(data[y], c.pixels[y])
	}

	return data
}

// Production Integration Notes:
//
// To integrate with the actual rpi-rgb-led-matrix library, this implementation would:
//
// 1. Add CGO build tags and includes:
//    // +build linux,arm linux,arm64
//    /*
//    #cgo CFLAGS: -I./rpi-rgb-led-matrix/include -I./rpi-rgb-led-matrix/include/led-matrix
//    #cgo LDFLAGS: -L./rpi-rgb-led-matrix/lib -lrgbmatrix -lstdc++
//    #include "led-matrix-c.h"
//    #include <stdlib.h>
//    */
//    import "C"
//
// 2. Replace simulation methods with actual hardware calls:
//    - Initialize(): Use C.led_matrix_create_from_options()
//    - SetPixel(): Use C.led_canvas_set_pixel()
//    - Show(): Use C.led_matrix_swap_on_vsync()
//    - SetBrightness(): Use C.led_matrix_set_brightness()
//    - Close(): Use C.led_matrix_delete()
//
// 3. Handle hardware-specific configuration:
//    - GPIO pin mapping validation
//    - PWM timing optimization
//    - Chain and parallel configuration
//    - Hardware detection and capabilities
//
// 4. Add proper error handling for hardware operations:
//    - GPIO access permissions
//    - Hardware initialization failures
//    - Real-time constraints and timing
//
// This stub provides the complete API surface while allowing development
// and testing without requiring actual Raspberry Pi hardware.
