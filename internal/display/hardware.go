package display

import (
	"image"
	"image/color"

	"mlb-led-scoreboard/internal/display/hardware"
)

// HardwareDisplay provides hardware LED matrix display support using hardware matrix implementation
type HardwareDisplay struct {
	config DisplayConfig
	logger Logger
	canvas Canvas
	matrix *hardware.Matrix
}

// NewHardwareDisplay creates a new hardware display with proper matrix integration (FR-027)
func NewHardwareDisplay(config DisplayConfig, logger Logger) (*HardwareDisplay, error) {
	if config.Width <= 0 || config.Height <= 0 {
		return nil, ErrInvalidDimensions
	}

	// Convert DisplayConfig to MatrixConfig
	matrixConfig := hardware.MatrixConfig{
		Rows:            config.Height,
		Cols:            config.Width,
		ChainLen:        config.Chains,
		Parallel:        config.Parallel,
		PWMBits:         config.PWMBits,
		PWMLSBNanosec:   130, // Default PWM LSB nanoseconds
		PWMFrequency:    config.PWMFreq,
		GPIOSlowdown:    config.SlowdownGPIO,
		HardwareMapping: config.GPIOMapping,
		Brightness:      config.Brightness,
		LEDRGBSequence:  "RGB",
	}

	// Create hardware matrix (FR-027, FR-002)
	matrix, err := hardware.NewMatrix(matrixConfig, logger)
	if err != nil {
		return nil, err
	}

	// Create canvas adapter
	canvas := &HardwareCanvas{
		width:  config.Width,
		height: config.Height,
		matrix: matrix,
	}

	return &HardwareDisplay{
		config: config,
		logger: logger,
		canvas: canvas,
		matrix: matrix,
	}, nil
}

// Initialize initializes the hardware display
func (d *HardwareDisplay) Initialize() error {
	d.logger.Info("Initializing hardware LED matrix %dx%d", d.config.Width, d.config.Height)

	// Initialize the hardware matrix (FR-027)
	if err := d.matrix.Initialize(); err != nil {
		return err
	}

	d.logger.Info("Hardware display initialized successfully")
	return nil
}

// Close closes the hardware display
func (d *HardwareDisplay) Close() error {
	d.logger.Info("Closing hardware display")

	// Close the hardware matrix
	if d.matrix != nil {
		return d.matrix.Close()
	}

	return nil
}

// Clear clears the display
func (d *HardwareDisplay) Clear() error {
	d.logger.Debug("Clearing hardware display")

	// Clear the matrix buffer
	if d.matrix != nil {
		return d.matrix.Clear()
	}

	return nil
}

// Show updates the hardware display
func (d *HardwareDisplay) Show() error {
	d.logger.Debug("Updating hardware display")

	// Push buffer to LED matrix
	if d.matrix != nil {
		return d.matrix.Show()
	}

	return nil
}

// SetBrightness sets the hardware display brightness
func (d *HardwareDisplay) SetBrightness(brightness int) error {
	if brightness < 1 || brightness > 100 {
		return ErrInvalidBrightness
	}

	d.config.Brightness = brightness
	d.logger.Debug("Set hardware brightness to %d%%", brightness)

	// Adjust matrix brightness
	if d.matrix != nil {
		return d.matrix.SetBrightness(brightness)
	}

	return nil
}

// Hardware display drawing primitives (stubs)

func (d *HardwareDisplay) SetPixel(x, y int, c color.Color) error {
	// Set pixel on hardware matrix
	if d.matrix != nil {
		return d.matrix.SetPixel(x, y, c)
	}
	return nil
}

func (d *HardwareDisplay) GetPixel(x, y int) color.Color {
	// Read pixel from hardware matrix buffer
	if d.matrix != nil {
		return d.matrix.GetPixel(x, y)
	}
	return ColorBlack
}

func (d *HardwareDisplay) DrawLine(x1, y1, x2, y2 int, c color.Color) error {
	// In production, this would draw a line on the hardware matrix
	return nil
}

func (d *HardwareDisplay) DrawRect(x, y, width, height int, c color.Color) error {
	// In production, this would draw a rectangle on the hardware matrix
	return nil
}

func (d *HardwareDisplay) FillRect(x, y, width, height int, c color.Color) error {
	// In production, this would fill a rectangle on the hardware matrix
	return nil
}

func (d *HardwareDisplay) DrawCircle(x, y, radius int, c color.Color) error {
	// In production, this would draw a circle on the hardware matrix
	return nil
}

func (d *HardwareDisplay) FillCircle(x, y, radius int, c color.Color) error {
	// In production, this would fill a circle on the hardware matrix
	return nil
}

func (d *HardwareDisplay) DrawText(text string, x, y int, c color.Color, font Font) error {
	// In production, this would render text on the hardware matrix
	return nil
}

func (d *HardwareDisplay) MeasureText(text string, font Font) (width, height int) {
	// In production, this would measure text using the hardware font rendering
	if font != nil {
		return font.MeasureString(text)
	}
	return len(text) * 6, 8
}

func (d *HardwareDisplay) DrawImage(img image.Image, x, y int) error {
	// In production, this would draw an image on the hardware matrix
	return nil
}

func (d *HardwareDisplay) DrawImageScaled(img image.Image, x, y, width, height int) error {
	// In production, this would draw a scaled image on the hardware matrix
	return nil
}

func (d *HardwareDisplay) GetCanvas() Canvas {
	return d.canvas
}

func (d *HardwareDisplay) SwapBuffers() error {
	// In production, this would swap front/back buffers on the hardware matrix
	return d.Show()
}

func (d *HardwareDisplay) Width() int {
	return d.config.Width
}

func (d *HardwareDisplay) Height() int {
	return d.config.Height
}

func (d *HardwareDisplay) ColorModel() color.Model {
	return color.RGBAModel
}

// HardwareCanvas provides hardware canvas implementation using matrix
type HardwareCanvas struct {
	width  int
	height int
	matrix *hardware.Matrix
}

func (c *HardwareCanvas) Set(x, y int, col color.Color) {
	// Set pixel in hardware buffer
	if c.matrix != nil {
		c.matrix.SetPixel(x, y, col)
	}
}

func (c *HardwareCanvas) At(x, y int) color.Color {
	// Read pixel from hardware buffer
	if c.matrix != nil {
		return c.matrix.GetPixel(x, y)
	}
	return ColorBlack
}

func (c *HardwareCanvas) Clear() {
	// Clear hardware buffer
	if c.matrix != nil {
		c.matrix.Clear()
	}
}

func (c *HardwareCanvas) DrawText(text string, x, y int, col color.Color, font Font) error {
	// In production, this would render text to the hardware buffer
	return nil
}

func (c *HardwareCanvas) DrawLine(x1, y1, x2, y2 int, col color.Color) {
	// In production, this would draw a line to the hardware buffer
}

func (c *HardwareCanvas) DrawRect(x, y, width, height int, col color.Color) {
	// In production, this would draw a rectangle to the hardware buffer
}

func (c *HardwareCanvas) FillRect(x, y, width, height int, col color.Color) {
	// In production, this would fill a rectangle in the hardware buffer
}

func (c *HardwareCanvas) DrawCircle(x, y, radius int, col color.Color) {
	// In production, this would draw a circle to the hardware buffer
}

func (c *HardwareCanvas) FillCircle(x, y, radius int, col color.Color) {
	// In production, this would fill a circle in the hardware buffer
}

func (c *HardwareCanvas) Bounds() image.Rectangle {
	return image.Rect(0, 0, c.width, c.height)
}

func (c *HardwareCanvas) ColorModel() color.Model {
	return color.RGBAModel
}

// Production Integration Notes:
//
// To integrate with actual rpi-rgb-led-matrix hardware, this implementation would:
//
// 1. Add CGO imports for the C++ library:
//    /*
//    #cgo CFLAGS: -I./rpi-rgb-led-matrix/include
//    #cgo LDFLAGS: -L./rpi-rgb-led-matrix/lib -lrgbmatrix
//    #include "led-matrix-c.h"
//    */
//    import "C"
//
// 2. Initialize the matrix in Initialize():
//    options := C.struct_RGBLedMatrixOptions{}
//    options.rows = C.int(d.config.Height)
//    options.cols = C.int(d.config.Width)
//    options.chain_length = C.int(d.config.Chains)
//    options.parallel = C.int(d.config.Parallel)
//    options.pwm_bits = C.int(d.config.PWMBits)
//    options.pwm_lsb_nanoseconds = C.int(d.config.PWMFreq)
//
//    d.matrix = C.led_matrix_create_from_options(&options, nil, nil)
//    d.canvas = C.led_matrix_create_offscreen_canvas(d.matrix)
//
// 3. Implement drawing operations using the C API:
//    C.led_canvas_set_pixel(d.canvas, C.int(x), C.int(y), C.uint8_t(r), C.uint8_t(g), C.uint8_t(b))
//
// 4. Swap buffers in Show():
//    d.canvas = C.led_matrix_swap_on_vsync(d.matrix, d.canvas)
//
// 5. Add proper cleanup in Close():
//    C.led_matrix_delete(d.matrix)
//
// This stub implementation allows development and testing without requiring
// the actual Raspberry Pi hardware and rpi-rgb-led-matrix library.
