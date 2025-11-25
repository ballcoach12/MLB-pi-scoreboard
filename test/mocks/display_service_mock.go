package mocks

import (
	"context"
	"image"
	"image/color"
	"sync"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/display/layouts"
	"mlb-led-scoreboard/internal/models"
)

// MockDisplayService provides a mock implementation of the display service interface
type MockDisplayService struct {
	// Configuration
	Width         int
	Height        int
	Brightness    int
	Initialized   bool
	EmulationMode bool

	// Rendered content tracking
	RenderedGames     []models.Game
	RenderedStandings []models.Division
	RenderedNews      []models.NewsItem
	RenderedWeather   []*models.WeatherData

	// Canvas operations
	CanvasOperations []CanvasOperation

	// Error simulation
	ReturnError  error
	MethodErrors map[string]error

	// Call tracking
	CallCount      map[string]int
	LastCalledWith map[string][]interface{}

	// Thread safety
	mu sync.RWMutex
}

// CanvasOperation represents a drawing operation on the canvas
type CanvasOperation struct {
	Type       string      // "SetPixel", "DrawText", "DrawRect", "Clear", etc.
	Parameters interface{} // Operation-specific parameters
	Timestamp  string
}

// SetPixelParams represents parameters for SetPixel operation
type SetPixelParams struct {
	X, Y  int
	Color color.RGBA
}

// DrawTextParams represents parameters for DrawText operation
type DrawTextParams struct {
	X, Y     int
	Text     string
	Color    color.RGBA
	FontSize int
}

// DrawRectParams represents parameters for DrawRect operation
type DrawRectParams struct {
	Rect  image.Rectangle
	Color color.RGBA
	Fill  bool
}

// NewMockDisplayService creates a new mock display service
func NewMockDisplayService(width, height int) *MockDisplayService {
	return &MockDisplayService{
		Width:             width,
		Height:            height,
		Brightness:        50,
		Initialized:       false,
		EmulationMode:     false,
		RenderedGames:     make([]models.Game, 0),
		RenderedStandings: make([]models.Division, 0),
		RenderedNews:      make([]models.NewsItem, 0),
		RenderedWeather:   make([]*models.WeatherData, 0),
		CanvasOperations:  make([]CanvasOperation, 0),
		MethodErrors:      make(map[string]error),
		CallCount:         make(map[string]int),
		LastCalledWith:    make(map[string][]interface{}),
	}
}

// Display Service Interface Implementation

// Initialize mock implementation
func (m *MockDisplayService) Initialize(ctx context.Context, config display.DisplayConfig) error {
	m.trackCall("Initialize", []interface{}{ctx, config})

	if err := m.getMethodError("Initialize"); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.Initialized = true
	m.Width = config.Width
	m.Height = config.Height

	return nil
}

// SetBrightness mock implementation
func (m *MockDisplayService) SetBrightness(brightness int) error {
	m.trackCall("SetBrightness", []interface{}{brightness})

	if err := m.getMethodError("SetBrightness"); err != nil {
		return err
	}

	if brightness < 1 || brightness > 100 {
		return &MockError{Code: "BRIGHTNESS_INVALID", Message: "brightness must be between 1 and 100"}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.Brightness = brightness

	return nil
}

// Clear mock implementation
func (m *MockDisplayService) Clear() error {
	m.trackCall("Clear", []interface{}{})

	if err := m.getMethodError("Clear"); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.addCanvasOperation("Clear", nil)

	return nil
}

// Close mock implementation
func (m *MockDisplayService) Close() error {
	m.trackCall("Close", []interface{}{})

	if err := m.getMethodError("Close"); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.Initialized = false

	return nil
}

// RenderGame mock implementation
func (m *MockDisplayService) RenderGame(game *models.Game, layout layouts.Layout) error {
	m.trackCall("RenderGame", []interface{}{game, layout})

	if err := m.getMethodError("RenderGame"); err != nil {
		return err
	}

	if !m.Initialized {
		return &MockError{Code: "DISPLAY_NOT_INITIALIZED", Message: "display service not initialized"}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.RenderedGames = append(m.RenderedGames, *game)
	m.addCanvasOperation("RenderGame", map[string]interface{}{
		"game_id": game.ID,
		"status":  game.Status,
		"home":    game.HomeTeam.Name,
		"away":    game.AwayTeam.Name,
	})

	return nil
}

// RenderStandings mock implementation
func (m *MockDisplayService) RenderStandings(standings []models.Division, layout layouts.Layout) error {
	m.trackCall("RenderStandings", []interface{}{standings, layout})

	if err := m.getMethodError("RenderStandings"); err != nil {
		return err
	}

	if !m.Initialized {
		return &MockError{Code: "DISPLAY_NOT_INITIALIZED", Message: "display service not initialized"}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.RenderedStandings = append(m.RenderedStandings, standings...)
	m.addCanvasOperation("RenderStandings", map[string]interface{}{
		"divisions_count": len(standings),
	})

	return nil
}

// RenderNews mock implementation
func (m *MockDisplayService) RenderNews(items []models.NewsItem, layout layouts.Layout) error {
	m.trackCall("RenderNews", []interface{}{items, layout})

	if err := m.getMethodError("RenderNews"); err != nil {
		return err
	}

	if !m.Initialized {
		return &MockError{Code: "DISPLAY_NOT_INITIALIZED", Message: "display service not initialized"}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.RenderedNews = append(m.RenderedNews, items...)
	m.addCanvasOperation("RenderNews", map[string]interface{}{
		"news_count": len(items),
	})

	return nil
}

// RenderWeather mock implementation
func (m *MockDisplayService) RenderWeather(weather *models.WeatherData, layout layouts.Layout) error {
	m.trackCall("RenderWeather", []interface{}{weather, layout})

	if err := m.getMethodError("RenderWeather"); err != nil {
		return err
	}

	if !m.Initialized {
		return &MockError{Code: "DISPLAY_NOT_INITIALIZED", Message: "display service not initialized"}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.RenderedWeather = append(m.RenderedWeather, weather)
	m.addCanvasOperation("RenderWeather", map[string]interface{}{
		"location":    weather.Location.City,
		"temperature": weather.Current.Temperature,
		"condition":   weather.Current.Condition,
	})

	return nil
}

// DisplayCapabilities represents display capabilities for mocking
type DisplayCapabilities struct {
	Width      int      `json:"width"`
	Height     int      `json:"height"`
	ColorDepth int      `json:"color_depth"`
	MaxRefresh int      `json:"max_refresh"`
	Features   []string `json:"features"`
}

// GetCapabilities mock implementation
func (m *MockDisplayService) GetCapabilities() DisplayCapabilities {
	m.trackCall("GetCapabilities", []interface{}{})

	m.mu.RLock()
	defer m.mu.RUnlock()

	return DisplayCapabilities{
		Width:      m.Width,
		Height:     m.Height,
		ColorDepth: 24,
		MaxRefresh: 60,
		Features:   []string{"text", "graphics", "colors", "emulation"},
	}
}

// TestHardware mock implementation
func (m *MockDisplayService) TestHardware() error {
	m.trackCall("TestHardware", []interface{}{})

	if err := m.getMethodError("TestHardware"); err != nil {
		return err
	}

	// Simulate hardware test
	m.addCanvasOperation("TestHardware", map[string]interface{}{
		"test_pattern": "checkerboard",
	})

	return nil
}

// SetEmulationMode mock implementation
func (m *MockDisplayService) SetEmulationMode(enabled bool) error {
	m.trackCall("SetEmulationMode", []interface{}{enabled})

	if err := m.getMethodError("SetEmulationMode"); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.EmulationMode = enabled

	return nil
}

// GetCanvas returns a mock canvas for testing
func (m *MockDisplayService) GetCanvas() display.Canvas {
	return NewMockCanvas(m.Width, m.Height, m)
}

// Mock configuration methods

// SetError sets a global error that all methods will return
func (m *MockDisplayService) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = err
}

// SetMethodError sets an error for a specific method
func (m *MockDisplayService) SetMethodError(method string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.MethodErrors[method] = err
}

// ClearErrors clears all configured errors
func (m *MockDisplayService) ClearErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = nil
	m.MethodErrors = make(map[string]error)
}

// Verification methods

// GetCallCount returns the number of times a method was called
func (m *MockDisplayService) GetCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.CallCount[method]
}

// WasCalled returns true if the method was called at least once
func (m *MockDisplayService) WasCalled(method string) bool {
	return m.GetCallCount(method) > 0
}

// GetLastCallArgs returns the arguments from the last call to the method
func (m *MockDisplayService) GetLastCallArgs(method string) []interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.LastCalledWith[method]
}

// GetRenderedGamesCount returns the number of games that were rendered
func (m *MockDisplayService) GetRenderedGamesCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.RenderedGames)
}

// GetLastRenderedGame returns the last game that was rendered
func (m *MockDisplayService) GetLastRenderedGame() *models.Game {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.RenderedGames) == 0 {
		return nil
	}

	game := m.RenderedGames[len(m.RenderedGames)-1]
	return &game
}

// GetCanvasOperations returns all canvas operations
func (m *MockDisplayService) GetCanvasOperations() []CanvasOperation {
	m.mu.RLock()
	defer m.mu.RUnlock()

	operations := make([]CanvasOperation, len(m.CanvasOperations))
	copy(operations, m.CanvasOperations)
	return operations
}

// Reset clears all tracking data
func (m *MockDisplayService) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.RenderedGames = make([]models.Game, 0)
	m.RenderedStandings = make([]models.Division, 0)
	m.RenderedNews = make([]models.NewsItem, 0)
	m.RenderedWeather = make([]*models.WeatherData, 0)
	m.CanvasOperations = make([]CanvasOperation, 0)
	m.CallCount = make(map[string]int)
	m.LastCalledWith = make(map[string][]interface{})
}

// Helper methods

func (m *MockDisplayService) trackCall(method string, args []interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount[method]++
	m.LastCalledWith[method] = args
}

func (m *MockDisplayService) getMethodError(method string) error {
	if m.ReturnError != nil {
		return m.ReturnError
	}

	if err, exists := m.MethodErrors[method]; exists {
		return err
	}

	return nil
}

func (m *MockDisplayService) addCanvasOperation(opType string, params interface{}) {
	op := CanvasOperation{
		Type:       opType,
		Parameters: params,
		Timestamp:  "mock-timestamp",
	}
	m.CanvasOperations = append(m.CanvasOperations, op)
}

// MockCanvas provides a mock canvas implementation for testing
type MockCanvas struct {
	width      int
	height     int
	pixels     [][]color.RGBA
	operations []CanvasOperation
	display    *MockDisplayService
	mu         sync.RWMutex
}

// NewMockCanvas creates a new mock canvas
func NewMockCanvas(width, height int, display *MockDisplayService) *MockCanvas {
	pixels := make([][]color.RGBA, height)
	for i := range pixels {
		pixels[i] = make([]color.RGBA, width)
	}

	return &MockCanvas{
		width:      width,
		height:     height,
		pixels:     pixels,
		operations: make([]CanvasOperation, 0),
		display:    display,
	}
}

// Canvas interface implementation

// Width returns canvas width
func (c *MockCanvas) Width() int {
	return c.width
}

// Height returns canvas height
func (c *MockCanvas) Height() int {
	return c.height
}

// Set sets a pixel color (Canvas interface)
func (c *MockCanvas) Set(x, y int, col color.Color) {
	rgba := col.(color.RGBA)
	c.mu.Lock()
	defer c.mu.Unlock()

	if x >= 0 && x < c.width && y >= 0 && y < c.height {
		c.pixels[y][x] = rgba
	}

	c.operations = append(c.operations, CanvasOperation{
		Type:       "Set",
		Parameters: SetPixelParams{X: x, Y: y, Color: rgba},
		Timestamp:  "mock-timestamp",
	})
}

// At gets a pixel color (Canvas interface)
func (c *MockCanvas) At(x, y int) color.Color {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if x >= 0 && x < c.width && y >= 0 && y < c.height {
		return c.pixels[y][x]
	}

	return color.RGBA{}
}

// DrawText draws text on the canvas (Canvas interface)
func (c *MockCanvas) DrawText(text string, x, y int, textColor color.Color, font display.Font) error {
	rgba := textColor.(color.RGBA)
	c.mu.Lock()
	defer c.mu.Unlock()

	c.operations = append(c.operations, CanvasOperation{
		Type: "DrawText",
		Parameters: DrawTextParams{
			X:        x,
			Y:        y,
			Text:     text,
			Color:    rgba,
			FontSize: font.Size(),
		},
		Timestamp: "mock-timestamp",
	})

	return nil
}

// DrawLine draws a line (Canvas interface)
func (c *MockCanvas) DrawLine(x1, y1, x2, y2 int, lineColor color.Color) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.operations = append(c.operations, CanvasOperation{
		Type: "DrawLine",
		Parameters: map[string]interface{}{
			"x1": x1, "y1": y1, "x2": x2, "y2": y2,
			"color": lineColor,
		},
		Timestamp: "mock-timestamp",
	})
}

// DrawRect draws a rectangle (Canvas interface)
func (c *MockCanvas) DrawRect(x, y, width, height int, rectColor color.Color) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.operations = append(c.operations, CanvasOperation{
		Type: "DrawRect",
		Parameters: map[string]interface{}{
			"x": x, "y": y, "width": width, "height": height,
			"color": rectColor, "fill": false,
		},
		Timestamp: "mock-timestamp",
	})
}

// FillRect fills a rectangle (Canvas interface)
func (c *MockCanvas) FillRect(x, y, width, height int, rectColor color.Color) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.operations = append(c.operations, CanvasOperation{
		Type: "FillRect",
		Parameters: map[string]interface{}{
			"x": x, "y": y, "width": width, "height": height,
			"color": rectColor, "fill": true,
		},
		Timestamp: "mock-timestamp",
	})
}

// DrawCircle draws a circle (Canvas interface)
func (c *MockCanvas) DrawCircle(x, y, radius int, circleColor color.Color) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.operations = append(c.operations, CanvasOperation{
		Type: "DrawCircle",
		Parameters: map[string]interface{}{
			"x": x, "y": y, "radius": radius,
			"color": circleColor, "fill": false,
		},
		Timestamp: "mock-timestamp",
	})
}

// FillCircle fills a circle (Canvas interface)
func (c *MockCanvas) FillCircle(x, y, radius int, circleColor color.Color) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.operations = append(c.operations, CanvasOperation{
		Type: "FillCircle",
		Parameters: map[string]interface{}{
			"x": x, "y": y, "radius": radius,
			"color": circleColor, "fill": true,
		},
		Timestamp: "mock-timestamp",
	})
}

// Bounds returns the canvas bounds (Canvas interface)
func (c *MockCanvas) Bounds() image.Rectangle {
	return image.Rect(0, 0, c.width, c.height)
}

// ColorModel returns the color model (Canvas interface)
func (c *MockCanvas) ColorModel() color.Model {
	return color.RGBAModel
}

// Clear clears the canvas
func (c *MockCanvas) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Reset all pixels to black
	for y := range c.pixels {
		for x := range c.pixels[y] {
			c.pixels[y][x] = color.RGBA{}
		}
	}

	c.operations = append(c.operations, CanvasOperation{
		Type:       "Clear",
		Parameters: nil,
		Timestamp:  "mock-timestamp",
	})
}

// GetOperations returns all canvas operations
func (c *MockCanvas) GetOperations() []CanvasOperation {
	c.mu.RLock()
	defer c.mu.RUnlock()

	operations := make([]CanvasOperation, len(c.operations))
	copy(operations, c.operations)
	return operations
}

// GetPixelMatrix returns the current pixel state
func (c *MockCanvas) GetPixelMatrix() [][]color.RGBA {
	c.mu.RLock()
	defer c.mu.RUnlock()

	matrix := make([][]color.RGBA, c.height)
	for y := range matrix {
		matrix[y] = make([]color.RGBA, c.width)
		copy(matrix[y], c.pixels[y])
	}

	return matrix
}
