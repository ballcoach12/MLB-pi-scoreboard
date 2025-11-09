package display

import (
	"context"
	"fmt"
	"image"
	"image/color"

	"mlb-led-scoreboard/internal/assets/logos"
)

// Display represents a LED matrix display interface
type Display interface {
	// Hardware control
	Initialize() error
	Close() error
	Clear() error
	Show() error
	SetBrightness(brightness int) error

	// Drawing primitives
	SetPixel(x, y int, c color.Color) error
	GetPixel(x, y int) color.Color
	DrawLine(x1, y1, x2, y2 int, c color.Color) error
	DrawRect(x, y, width, height int, c color.Color) error
	FillRect(x, y, width, height int, c color.Color) error
	DrawCircle(x, y, radius int, c color.Color) error
	FillCircle(x, y, radius int, c color.Color) error

	// Text rendering
	DrawText(text string, x, y int, c color.Color, font Font) error
	MeasureText(text string, font Font) (width, height int)

	// Image operations
	DrawImage(img image.Image, x, y int) error
	DrawImageScaled(img image.Image, x, y, width, height int) error

	// Buffer operations
	GetCanvas() Canvas
	SwapBuffers() error

	// Properties
	Width() int
	Height() int
	ColorModel() color.Model
}

// Canvas represents a drawable surface
type Canvas interface {
	// Drawing operations
	Set(x, y int, c color.Color)
	At(x, y int) color.Color
	Clear()

	// Text operations
	DrawText(text string, x, y int, c color.Color, font Font) error

	// Shape operations
	DrawLine(x1, y1, x2, y2 int, c color.Color)
	DrawRect(x, y, width, height int, c color.Color)
	FillRect(x, y, width, height int, c color.Color)
	DrawCircle(x, y, radius int, c color.Color)
	FillCircle(x, y, radius int, c color.Color)

	// Properties
	Bounds() image.Rectangle
	ColorModel() color.Model
}

// Font represents a font for text rendering
type Font interface {
	// Font properties
	Name() string
	Size() int
	Height() int

	// Text measurement
	MeasureString(text string) (width, height int)

	// Character operations
	DrawChar(canvas Canvas, char rune, x, y int, c color.Color) (width int)
	GetCharWidth(char rune) int
}

// Color represents common colors used in displays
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

// DisplayConfig represents display configuration
type DisplayConfig struct {
	// Hardware settings
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Chains       int    `json:"chains"`
	Parallel     int    `json:"parallel"`
	PWMBits      int    `json:"pwm_bits"`
	PWMFreq      int    `json:"pwm_freq"`
	GPIOMapping  string `json:"gpio_mapping"`
	SlowdownGPIO int    `json:"slowdown_gpio"`

	// Display settings
	Brightness   int  `json:"brightness"`
	HardwareSync bool `json:"hardware_sync"`
	ShowRefresh  bool `json:"show_refresh"`
	InvertColors bool `json:"invert_colors"`

	// Software emulation
	Emulation     bool   `json:"emulation"`
	EmulationFile string `json:"emulation_file"`
	ConsoleOutput bool   `json:"console_output"`

	// Team logo settings
	LogoConfig logos.LogoConfig `json:"logo_config"`
}

// DefaultDisplayConfig returns default display configuration
func DefaultDisplayConfig() DisplayConfig {
	return DisplayConfig{
		Width:         64,
		Height:        32,
		Chains:        1,
		Parallel:      1,
		PWMBits:       11,
		PWMFreq:       1200,
		GPIOMapping:   "regular",
		SlowdownGPIO:  1,
		Brightness:    80,
		HardwareSync:  false,
		ShowRefresh:   false,
		InvertColors:  false,
		Emulation:     true, // Enable emulation by default for development
		EmulationFile: "display_output.png",
		ConsoleOutput: false, // Set to true to output to terminal instead of PNG
		LogoConfig:    logos.DefaultLogoConfig(),
	}
}

// Service represents the display management service
type Service struct {
	display      Display
	config       DisplayConfig
	logger       Logger
	ctx          context.Context
	cancel       context.CancelFunc
	frameHandler func(Canvas) // Callback hook for frame capture
}

// Logger interface for display service
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// NewService creates a new display service
func NewService(config DisplayConfig, logger Logger) (*Service, error) {
	ctx, cancel := context.WithCancel(context.Background())

	service := &Service{
		config: config,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}

	return service, nil
}

// Initialize initializes the display service
func (s *Service) Initialize() error {
	var display Display
	var err error

	if s.config.Emulation {
		// Use software emulation
		display, err = NewEmulatedDisplay(s.config, s.logger)
	} else {
		// Use hardware display (would integrate with rpi-rgb-led-matrix)
		display, err = NewHardwareDisplay(s.config, s.logger)
	}

	if err != nil {
		return err
	}

	s.display = display

	if err := s.display.Initialize(); err != nil {
		return err
	}

	s.logger.Info("Display service initialized: %dx%d, emulation=%v",
		s.config.Width, s.config.Height, s.config.Emulation)

	return nil
}

// GetDisplay returns the underlying display interface
func (s *Service) GetDisplay() Display {
	return s.display
}

// Clear clears the display
func (s *Service) Clear() error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.Clear()
}

// Show updates the display with current buffer contents
func (s *Service) Show() error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	err := s.display.Show()

	// After successful display update, invoke frame handler if registered
	if err == nil && s.frameHandler != nil {
		s.logger.Info("!!! Calling frame handler after successful Show() !!!")
		s.frameHandler(s.display.GetCanvas())
	} else if err == nil {
		s.logger.Info("!!! Frame handler is nil, not calling !!!")
	}

	return err
}

// SetFrameHandler registers a callback to be invoked after each successful Show().
// Used for web emulation frame capture without creating import cycles.
func (s *Service) SetFrameHandler(handler func(Canvas)) {
	s.frameHandler = handler
}

// SetBrightness adjusts display brightness
func (s *Service) SetBrightness(brightness int) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}

	if brightness < 1 || brightness > 100 {
		return ErrInvalidBrightness
	}

	s.config.Brightness = brightness
	return s.display.SetBrightness(brightness)
}

// GetCanvas returns the drawing canvas
func (s *Service) GetCanvas() Canvas {
	if s.display == nil {
		return nil
	}
	return s.display.GetCanvas()
}

// Dimensions returns display dimensions
func (s *Service) Dimensions() (width, height int) {
	if s.display == nil {
		return s.config.Width, s.config.Height
	}
	return s.display.Width(), s.display.Height()
}

// Close shuts down the display service
func (s *Service) Close() error {
	s.cancel()

	if s.display != nil {
		if err := s.display.Clear(); err != nil {
			s.logger.Warn("Failed to clear display during shutdown: %v", err)
		}

		if err := s.display.Close(); err != nil {
			s.logger.Error("Failed to close display: %v", err)
			return err
		}
	}

	s.logger.Info("Display service closed")
	return nil
}

// Display interface delegation methods - these allow Service to satisfy the Display interface

func (s *Service) SetPixel(x, y int, c color.Color) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.SetPixel(x, y, c)
}

func (s *Service) GetPixel(x, y int) color.Color {
	if s.display == nil {
		return color.Black
	}
	return s.display.GetPixel(x, y)
}

func (s *Service) DrawLine(x1, y1, x2, y2 int, c color.Color) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.DrawLine(x1, y1, x2, y2, c)
}

func (s *Service) DrawRect(x, y, width, height int, c color.Color) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.DrawRect(x, y, width, height, c)
}

func (s *Service) FillRect(x, y, width, height int, c color.Color) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.FillRect(x, y, width, height, c)
}

func (s *Service) DrawCircle(x, y, radius int, c color.Color) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.DrawCircle(x, y, radius, c)
}

func (s *Service) FillCircle(x, y, radius int, c color.Color) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.FillCircle(x, y, radius, c)
}

func (s *Service) DrawText(text string, x, y int, c color.Color, font Font) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.DrawText(text, x, y, c, font)
}

func (s *Service) MeasureText(text string, font Font) (width, height int) {
	if s.display == nil {
		return 0, 0
	}
	return s.display.MeasureText(text, font)
}

func (s *Service) DrawImage(img image.Image, x, y int) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.DrawImage(img, x, y)
}

func (s *Service) DrawImageScaled(img image.Image, x, y, width, height int) error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.DrawImageScaled(img, x, y, width, height)
}

func (s *Service) SwapBuffers() error {
	if s.display == nil {
		return ErrDisplayNotInitialized
	}
	return s.display.SwapBuffers()
}

func (s *Service) Width() int {
	if s.display == nil {
		return s.config.Width
	}
	return s.display.Width()
}

func (s *Service) Height() int {
	if s.display == nil {
		return s.config.Height
	}
	return s.display.Height()
}

func (s *Service) ColorModel() color.Model {
	if s.display == nil {
		return color.RGBAModel
	}
	return s.display.ColorModel()
}

// Common display errors
var (
	ErrDisplayNotInitialized = fmt.Errorf("display not initialized")
	ErrInvalidBrightness     = fmt.Errorf("brightness must be between 1 and 100")
	ErrInvalidDimensions     = fmt.Errorf("invalid display dimensions")
	ErrHardwareNotSupported  = fmt.Errorf("hardware display not supported on this platform")
)
