package display

import (
	"context"
	"fmt"
	"sync"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// Service implements the DisplayService interface with hardware/emulation mode switching (FR-016)
type Service struct {
	// Core display components
	display       display.Display
	displayConfig display.DisplayConfig

	// Service state
	initialized   bool
	emulationMode bool
	brightness    int
	capabilities  DisplayCapabilities

	// Threading and safety
	mutex  sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
	logger Logger
}

// Logger interface for display service
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// HardwareConfig represents hardware configuration for display initialization
type HardwareConfig struct {
	Width         int    `json:"width"`
	Height        int    `json:"height"`
	Chains        int    `json:"chains"`
	Parallel      int    `json:"parallel"`
	Brightness    int    `json:"brightness"`
	PWMBits       int    `json:"pwm_bits"`
	PWMFreq       int    `json:"pwm_freq"`
	GPIOMapping   string `json:"gpio_mapping"`
	SlowdownGPIO  int    `json:"slowdown_gpio"`
	EmulationMode bool   `json:"emulation_mode"`
}

// DisplayCapabilities represents display hardware capabilities
type DisplayCapabilities struct {
	Width      int      `json:"width"`
	Height     int      `json:"height"`
	ColorDepth int      `json:"color_depth"`
	MaxRefresh int      `json:"max_refresh"`
	Features   []string `json:"features"`
}

// Layout represents a display layout configuration
type Layout struct {
	Name      string            `json:"name"`
	Width     int               `json:"width"`
	Height    int               `json:"height"`
	Regions   map[string]Region `json:"regions"`
	FontSizes map[string]int    `json:"font_sizes"`
	Colors    map[string]string `json:"colors"`
	Spacing   LayoutSpacing     `json:"spacing"`
}

// Region defines a rectangular area within a layout
type Region struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// LayoutSpacing defines spacing parameters for layouts
type LayoutSpacing struct {
	Padding int `json:"padding"`
	Margin  int `json:"margin"`
	LineGap int `json:"line_gap"`
}

// NewService creates a new display service instance
func NewService(logger Logger) *Service {
	ctx, cancel := context.WithCancel(context.Background())

	service := &Service{
		brightness:    80,   // Default brightness
		emulationMode: true, // Default to emulation for development
		logger:        logger,
		ctx:           ctx,
		cancel:        cancel,
	}

	return service
}

// Initialize initializes the display service with the given hardware configuration
func (s *Service) Initialize(ctx context.Context, config HardwareConfig) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.initialized {
		return fmt.Errorf("display service already initialized")
	}

	s.logger.Info("Initializing display service...")

	// Convert HardwareConfig to DisplayConfig
	s.displayConfig = display.DisplayConfig{
		Width:         config.Width,
		Height:        config.Height,
		Chains:        config.Chains,
		Parallel:      config.Parallel,
		PWMBits:       config.PWMBits,
		PWMFreq:       config.PWMFreq,
		GPIOMapping:   config.GPIOMapping,
		SlowdownGPIO:  config.SlowdownGPIO,
		Brightness:    config.Brightness,
		Emulation:     config.EmulationMode,
		ConsoleOutput: false, // Default to PNG output
		EmulationFile: "display_output.png",
	}

	s.emulationMode = config.EmulationMode
	s.brightness = config.Brightness

	// Initialize display based on mode (FR-016)
	var err error
	if s.emulationMode {
		s.logger.Info("Creating emulated display %dx%d", config.Width, config.Height)
		s.display, err = display.NewEmulatedDisplay(s.displayConfig, s.logger)
	} else {
		s.logger.Info("Creating hardware display %dx%d", config.Width, config.Height)
		s.display, err = display.NewHardwareDisplay(s.displayConfig, s.logger)
	}

	if err != nil {
		return fmt.Errorf("failed to create display: %w", err)
	}

	// Initialize the display
	if err := s.display.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize display: %w", err)
	}

	// Set up capabilities
	s.capabilities = DisplayCapabilities{
		Width:      config.Width,
		Height:     config.Height,
		ColorDepth: 24, // RGB 8-bits per channel
		MaxRefresh: 60, // Typical LED matrix refresh rate
		Features:   s.getFeatures(),
	}

	s.initialized = true
	s.logger.Info("Display service initialized successfully (emulation=%v)", s.emulationMode)

	return nil
}

// SetBrightness adjusts display brightness (1-100 range)
func (s *Service) SetBrightness(brightness int) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.initialized {
		return fmt.Errorf("display service not initialized")
	}

	if brightness < 1 || brightness > 100 {
		return fmt.Errorf("brightness must be between 1 and 100, got %d", brightness)
	}

	if err := s.display.SetBrightness(brightness); err != nil {
		return fmt.Errorf("failed to set brightness: %w", err)
	}

	s.brightness = brightness
	s.displayConfig.Brightness = brightness
	s.logger.Debug("Display brightness set to %d%%", brightness)

	return nil
}

// Clear clears the display
func (s *Service) Clear() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.initialized {
		return fmt.Errorf("display service not initialized")
	}

	if err := s.display.Clear(); err != nil {
		return fmt.Errorf("failed to clear display: %w", err)
	}

	s.logger.Debug("Display cleared")
	return nil
}

// Close shuts down the display service
func (s *Service) Close() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.initialized {
		return nil
	}

	s.logger.Info("Closing display service...")

	// Cancel context
	s.cancel()

	// Close display
	if s.display != nil {
		if err := s.display.Close(); err != nil {
			s.logger.Error("Error closing display: %v", err)
			return err
		}
	}

	s.initialized = false
	s.logger.Info("Display service closed")
	return nil
}

// GetCapabilities returns display capabilities
func (s *Service) GetCapabilities() DisplayCapabilities {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.capabilities
}

// TestHardware tests display hardware functionality
func (s *Service) TestHardware() error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if !s.initialized {
		return fmt.Errorf("display service not initialized")
	}

	s.logger.Info("Testing display hardware...")

	// Test basic operations
	if err := s.display.Clear(); err != nil {
		return fmt.Errorf("hardware test failed - clear: %w", err)
	}

	// Test pixel setting
	canvas := s.display.GetCanvas()
	if canvas == nil {
		return fmt.Errorf("hardware test failed - no canvas available")
	}

	// Test basic drawing
	canvas.Set(0, 0, display.ColorRed)
	canvas.Set(1, 1, display.ColorGreen)
	canvas.Set(2, 2, display.ColorBlue)

	// Test display update
	if err := s.display.Show(); err != nil {
		return fmt.Errorf("hardware test failed - show: %w", err)
	}

	// Clear after test
	if err := s.display.Clear(); err != nil {
		s.logger.Warn("Failed to clear display after hardware test: %v", err)
	}

	s.logger.Info("Display hardware test completed successfully")
	return nil
}

// SetEmulationMode switches between hardware and emulation mode (FR-016)
func (s *Service) SetEmulationMode(enabled bool) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.emulationMode == enabled {
		s.logger.Debug("Emulation mode already set to %v", enabled)
		return nil
	}

	s.logger.Info("Switching emulation mode from %v to %v", s.emulationMode, enabled)

	// Close current display
	if s.display != nil {
		if err := s.display.Close(); err != nil {
			s.logger.Warn("Error closing current display: %v", err)
		}
	}

	// Update configuration
	s.emulationMode = enabled
	s.displayConfig.Emulation = enabled

	// Create new display with updated mode
	var newDisplay display.Display
	var err error
	if enabled {
		newDisplay, err = display.NewEmulatedDisplay(s.displayConfig, s.logger)
	} else {
		newDisplay, err = display.NewHardwareDisplay(s.displayConfig, s.logger)
	}

	if err != nil {
		// Restore previous display mode on failure
		s.emulationMode = !enabled
		s.displayConfig.Emulation = !enabled
		return fmt.Errorf("failed to switch to emulation mode %v: %w", enabled, err)
	}

	// Initialize new display
	if err := newDisplay.Initialize(); err != nil {
		// Restore previous display mode on failure
		s.emulationMode = !enabled
		s.displayConfig.Emulation = !enabled
		return fmt.Errorf("failed to initialize display in emulation mode %v: %w", enabled, err)
	}

	// Only update the display if everything succeeded
	s.display = newDisplay

	// Update capabilities
	s.capabilities.Features = s.getFeatures()

	s.logger.Info("Successfully switched to emulation mode %v", enabled)
	return nil
}

// IsInitialized returns whether the service is initialized
func (s *Service) IsInitialized() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.initialized
}

// IsEmulationMode returns whether emulation mode is active
func (s *Service) IsEmulationMode() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.emulationMode
}

// GetBrightness returns current brightness level
func (s *Service) GetBrightness() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.brightness
}

// GetDisplay returns the underlying display interface (for advanced operations)
func (s *Service) GetDisplay() display.Display {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.display
}

// getFeatures returns available display features based on current mode
func (s *Service) getFeatures() []string {
	features := []string{
		"brightness_control",
		"hardware_test",
		"clear_display",
	}

	if s.emulationMode {
		features = append(features, []string{
			"emulation_mode",
			"png_output",
			"development_mode",
		}...)
	} else {
		features = append(features, []string{
			"hardware_mode",
			"led_matrix",
			"gpio_control",
		}...)
	}

	return features
}

// Content rendering methods implementing DisplayService interface

// RenderGame renders game information using the specified layout
func (s *Service) RenderGame(game *models.Game, layout Layout) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if !s.initialized {
		return fmt.Errorf("display service not initialized")
	}

	if game == nil {
		return fmt.Errorf("game is nil")
	}

	s.logger.Debug("Rendering game: %s vs %s (%s)",
		game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation, game.Status)

	// Clear display for new content
	if err := s.display.Clear(); err != nil {
		return fmt.Errorf("failed to clear display: %w", err)
	}

	canvas := s.display.GetCanvas()
	if canvas == nil {
		return fmt.Errorf("no canvas available")
	}

	// Render based on game status
	switch game.Status {
	case models.StatusPreview:
		return s.renderPreviewGame(canvas, game, layout)
	case models.StatusLive:
		return s.renderLiveGame(canvas, game, layout)
	case models.StatusFinal:
		return s.renderFinalGame(canvas, game, layout)
	case models.StatusPostponed, models.StatusCancelled:
		return s.renderPostponedGame(canvas, game, layout)
	default:
		return s.renderGenericGame(canvas, game, layout)
	}
}

// RenderStandings renders division standings using the specified layout
func (s *Service) RenderStandings(standings []models.Division, layout Layout) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if !s.initialized {
		return fmt.Errorf("display service not initialized")
	}

	if len(standings) == 0 {
		return fmt.Errorf("no standings data provided")
	}

	s.logger.Debug("Rendering standings for %d divisions", len(standings))

	// Clear display
	if err := s.display.Clear(); err != nil {
		return fmt.Errorf("failed to clear display: %w", err)
	}

	canvas := s.display.GetCanvas()
	if canvas == nil {
		return fmt.Errorf("no canvas available")
	}

	return s.renderStandingsContent(canvas, standings, layout)
}

// RenderNews renders news items using the specified layout
func (s *Service) RenderNews(items []models.NewsItem, layout Layout) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if !s.initialized {
		return fmt.Errorf("display service not initialized")
	}

	if len(items) == 0 {
		return fmt.Errorf("no news items provided")
	}

	s.logger.Debug("Rendering %d news items", len(items))

	// Clear display
	if err := s.display.Clear(); err != nil {
		return fmt.Errorf("failed to clear display: %w", err)
	}

	canvas := s.display.GetCanvas()
	if canvas == nil {
		return fmt.Errorf("no canvas available")
	}

	return s.renderNewsContent(canvas, items, layout)
}

// RenderWeather renders weather information using the specified layout
func (s *Service) RenderWeather(weather *models.Weather, layout Layout) error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if !s.initialized {
		return fmt.Errorf("display service not initialized")
	}

	if weather == nil {
		return fmt.Errorf("weather data is nil")
	}

	s.logger.Debug("Rendering weather: %s, %d°F", weather.Condition, weather.Temperature)

	// Clear display
	if err := s.display.Clear(); err != nil {
		return fmt.Errorf("failed to clear display: %w", err)
	}

	canvas := s.display.GetCanvas()
	if canvas == nil {
		return fmt.Errorf("no canvas available")
	}

	return s.renderWeatherContent(canvas, weather, layout)
}
