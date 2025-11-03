package renderers

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// WeatherInfoRenderer handles the display of weather information
type WeatherInfoRenderer struct {
	display     display.Display
	config      WeatherRenderConfig
	logger      Logger
	weatherData *models.WeatherData
	forecast    []models.WeatherForecast
	isActive    bool
	mutex       sync.RWMutex
	stopChan    chan struct{}
	updateChan  chan WeatherUpdate
	lastUpdate  time.Time
}

// WeatherRenderConfig holds configuration for weather rendering
type WeatherRenderConfig struct {
	DisplayDuration    time.Duration `json:"display_duration"`    // How long weather displays
	Units              string        `json:"units"`               // "imperial" or "metric"
	ShowForecast       bool          `json:"show_forecast"`       // Show forecast information
	ShowFeelsLike      bool          `json:"show_feels_like"`     // Display "feels like" temperature
	ShowHumidity       bool          `json:"show_humidity"`       // Display humidity percentage
	ShowWindSpeed      bool          `json:"show_wind_speed"`     // Display wind information
	ShowPressure       bool          `json:"show_pressure"`       // Display atmospheric pressure
	AnimateTransitions bool          `json:"animate_transitions"` // Animate between weather elements
	FontSize           int           `json:"font_size"`           // Font size for weather text
	TemperatureColor   color.Color   `json:"temperature_color"`   // Color for temperature display
	ConditionColor     color.Color   `json:"condition_color"`     // Color for weather conditions
	DetailColor        color.Color   `json:"detail_color"`        // Color for weather details
	IconColor          color.Color   `json:"icon_color"`          // Color for weather icons
	BackgroundColor    color.Color   `json:"background_color"`    // Background color
	UpdateInterval     time.Duration `json:"update_interval"`     // How often to update display
	LocationDisplay    string        `json:"location_display"`    // How to display location ("full", "short", "none")
	RotateElements     bool          `json:"rotate_elements"`     // Rotate through different weather elements
	ElementDuration    time.Duration `json:"element_duration"`    // Duration for each weather element
}

// WeatherUpdate represents an update to weather information
type WeatherUpdate struct {
	Current  *models.WeatherData      `json:"current"`
	Forecast []models.WeatherForecast `json:"forecast"`
}

// WeatherElement represents different displayable weather elements
type WeatherElement int

const (
	ElementCurrent WeatherElement = iota
	ElementFeelsLike
	ElementHumidity
	ElementWind
	ElementPressure
	ElementForecast
)

// DefaultWeatherRenderConfig returns default configuration for weather rendering
func DefaultWeatherRenderConfig() WeatherRenderConfig {
	return WeatherRenderConfig{
		DisplayDuration:    12 * time.Second,
		Units:              "imperial", // Fahrenheit for US audiences
		ShowForecast:       true,
		ShowFeelsLike:      true,
		ShowHumidity:       true,
		ShowWindSpeed:      true,
		ShowPressure:       false, // Skip pressure to save space
		AnimateTransitions: false, // Keep simple for LED matrix
		FontSize:           8,
		TemperatureColor:   color.RGBA{255, 255, 0, 255},   // Yellow
		ConditionColor:     color.RGBA{0, 255, 255, 255},   // Cyan
		DetailColor:        color.RGBA{255, 255, 255, 255}, // White
		IconColor:          color.RGBA{0, 255, 0, 255},     // Green
		BackgroundColor:    color.RGBA{0, 0, 0, 255},       // Black
		UpdateInterval:     2 * time.Second,
		LocationDisplay:    "short", // Show abbreviated location
		RotateElements:     true,
		ElementDuration:    4 * time.Second,
	}
}

// NewWeatherInfoRenderer creates a new weather information renderer
func NewWeatherInfoRenderer(display display.Display, config WeatherRenderConfig, logger Logger) *WeatherInfoRenderer {
	return &WeatherInfoRenderer{
		display:    display,
		config:     config,
		logger:     logger,
		stopChan:   make(chan struct{}),
		updateChan: make(chan WeatherUpdate, 5), // Buffer for weather updates
	}
}

// Start begins the weather information rendering
func (wr *WeatherInfoRenderer) Start(ctx context.Context) error {
	wr.mutex.Lock()
	defer wr.mutex.Unlock()

	if wr.isActive {
		return fmt.Errorf("weather renderer already active")
	}

	wr.isActive = true
	wr.logger.Info("Starting weather information renderer")

	// Start the rendering goroutine
	go wr.renderLoop(ctx)

	return nil
}

// Stop halts the weather information rendering
func (wr *WeatherInfoRenderer) Stop() error {
	wr.mutex.Lock()
	defer wr.mutex.Unlock()

	if !wr.isActive {
		return nil
	}

	wr.logger.Info("Stopping weather information renderer")
	wr.isActive = false

	close(wr.stopChan)
	return nil
}

// UpdateWeather updates the weather data to be displayed
func (wr *WeatherInfoRenderer) UpdateWeather(current *models.WeatherData, forecast []models.WeatherForecast) {
	wr.logger.Debug("Updating weather renderer with new data")

	update := WeatherUpdate{
		Current:  current,
		Forecast: forecast,
	}

	select {
	case wr.updateChan <- update:
		wr.lastUpdate = time.Now()
	default:
		wr.logger.Warn("Weather update channel full, dropping update")
	}
}

// renderLoop is the main rendering loop that handles weather display
func (wr *WeatherInfoRenderer) renderLoop(ctx context.Context) {
	defer wr.logger.Info("Weather renderer loop stopped")

	ticker := time.NewTicker(wr.config.UpdateInterval)
	defer ticker.Stop()

	var currentElement WeatherElement = ElementCurrent
	elementStart := time.Now()

	for {
		select {
		case <-ctx.Done():
			return
		case <-wr.stopChan:
			return
		case update := <-wr.updateChan:
			wr.weatherData = update.Current
			wr.forecast = update.Forecast
			wr.logger.Debug("Weather renderer received data update")

		case <-ticker.C:
			if wr.weatherData == nil {
				// No weather data to display
				wr.renderNoWeather()
				continue
			}

			// Check if it's time to rotate to next element
			if wr.config.RotateElements && time.Since(elementStart) > wr.config.ElementDuration {
				currentElement = wr.getNextElement(currentElement)
				elementStart = time.Now()
				wr.logger.Debug("Rotating to weather element: %v", currentElement)
			}

			// Render current weather element
			if err := wr.renderWeatherElement(currentElement); err != nil {
				wr.logger.Error("Failed to render weather element %v: %v", currentElement, err)
			}
		}
	}
}

// renderWeatherElement renders a specific weather element
func (wr *WeatherInfoRenderer) renderWeatherElement(element WeatherElement) error {
	canvas := wr.display.GetCanvas()
	bounds := canvas.Bounds()

	// Clear the canvas
	canvas.Clear()

	// Get font for rendering
	font := wr.getFont()

	switch element {
	case ElementCurrent:
		return wr.renderCurrentWeather(canvas, bounds, font)
	case ElementFeelsLike:
		if wr.config.ShowFeelsLike {
			return wr.renderFeelsLike(canvas, bounds, font)
		}
		return wr.renderCurrentWeather(canvas, bounds, font)
	case ElementHumidity:
		if wr.config.ShowHumidity {
			return wr.renderHumidity(canvas, bounds, font)
		}
		return wr.renderCurrentWeather(canvas, bounds, font)
	case ElementWind:
		if wr.config.ShowWindSpeed {
			return wr.renderWind(canvas, bounds, font)
		}
		return wr.renderCurrentWeather(canvas, bounds, font)
	case ElementPressure:
		if wr.config.ShowPressure {
			return wr.renderPressure(canvas, bounds, font)
		}
		return wr.renderCurrentWeather(canvas, bounds, font)
	case ElementForecast:
		if wr.config.ShowForecast && len(wr.forecast) > 0 {
			return wr.renderForecast(canvas, bounds, font)
		}
		return wr.renderCurrentWeather(canvas, bounds, font)
	default:
		return wr.renderCurrentWeather(canvas, bounds, font)
	}
}

// renderCurrentWeather renders current temperature and conditions with weather icon
func (wr *WeatherInfoRenderer) renderCurrentWeather(canvas display.Canvas, bounds image.Rectangle, font display.Font) error {
	centerX := bounds.Max.X / 2

	// Get weather icon
	iconManager := NewWeatherIconManager(true) // Assume Unicode support
	icon := iconManager.GetIcon(wr.weatherData.Current.Condition)

	// Format temperature
	tempStr := wr.formatTemperature(wr.weatherData.Current.Temperature)

	// Calculate positions with icon
	iconY := bounds.Max.Y/2 - 8
	tempY := bounds.Max.Y/2 + 2
	conditionY := bounds.Max.Y/2 + 12

	// Draw weather icon
	iconStr := string(icon.Character)
	if err := canvas.DrawText(iconStr, centerX-3, iconY, icon.Color, font); err != nil {
		wr.logger.Warn("Failed to draw weather icon: %v", err)
		// Continue without icon
	}

	// Draw temperature
	if err := canvas.DrawText(tempStr, centerX-len(tempStr)*3, tempY, wr.config.TemperatureColor, font); err != nil {
		return fmt.Errorf("failed to draw temperature: %v", err)
	}

	// Draw abbreviated weather condition
	condition := wr.abbreviateCondition(wr.weatherData.Current.Condition)

	if err := canvas.DrawText(condition, centerX-len(condition)*3, conditionY, wr.config.ConditionColor, font); err != nil {
		return fmt.Errorf("failed to draw condition: %v", err)
	}

	// Draw location if enabled and there's space
	if wr.config.LocationDisplay != "none" && bounds.Max.Y >= 25 {
		locationStr := wr.formatLocation()
		locationY := bounds.Max.Y - 2

		if err := canvas.DrawText(locationStr, 2, locationY, wr.config.DetailColor, font); err != nil {
			wr.logger.Warn("Failed to draw location: %v", err)
		}
	}

	return wr.display.Show()
}

// renderFeelsLike renders the "feels like" temperature
func (wr *WeatherInfoRenderer) renderFeelsLike(canvas display.Canvas, bounds image.Rectangle, font display.Font) error {
	centerX := bounds.Max.X / 2

	feelsLikeStr := fmt.Sprintf("Feels %s", wr.formatTemperature(wr.weatherData.Current.FeelsLike))

	textY := bounds.Max.Y / 2
	textX := centerX - len(feelsLikeStr)*3

	if err := canvas.DrawText(feelsLikeStr, textX, textY, wr.config.TemperatureColor, font); err != nil {
		return fmt.Errorf("failed to draw feels like: %v", err)
	}

	return wr.display.Show()
}

// renderHumidity renders humidity information
func (wr *WeatherInfoRenderer) renderHumidity(canvas display.Canvas, bounds image.Rectangle, font display.Font) error {
	centerX := bounds.Max.X / 2

	humidityStr := fmt.Sprintf("Humidity %d%%", wr.weatherData.Current.Humidity)

	textY := bounds.Max.Y / 2
	textX := centerX - len(humidityStr)*3

	if err := canvas.DrawText(humidityStr, textX, textY, wr.config.DetailColor, font); err != nil {
		return fmt.Errorf("failed to draw humidity: %v", err)
	}

	return wr.display.Show()
}

// renderWind renders wind information
func (wr *WeatherInfoRenderer) renderWind(canvas display.Canvas, bounds image.Rectangle, font display.Font) error {
	centerX := bounds.Max.X / 2

	var windStr string
	if wr.config.Units == "metric" {
		windStr = fmt.Sprintf("Wind %.0f km/h", wr.weatherData.Current.WindSpeed*1.609) // Convert to km/h
	} else {
		windStr = fmt.Sprintf("Wind %.0f mph", wr.weatherData.Current.WindSpeed)
	}

	textY := bounds.Max.Y / 2
	textX := centerX - len(windStr)*3

	if err := canvas.DrawText(windStr, textX, textY, wr.config.DetailColor, font); err != nil {
		return fmt.Errorf("failed to draw wind: %v", err)
	}

	return wr.display.Show()
}

// renderPressure renders atmospheric pressure
func (wr *WeatherInfoRenderer) renderPressure(canvas display.Canvas, bounds image.Rectangle, font display.Font) error {
	centerX := bounds.Max.X / 2

	pressureStr := fmt.Sprintf("%.0f hPa", wr.weatherData.Current.Pressure)

	textY := bounds.Max.Y / 2
	textX := centerX - len(pressureStr)*3

	if err := canvas.DrawText(pressureStr, textX, textY, wr.config.DetailColor, font); err != nil {
		return fmt.Errorf("failed to draw pressure: %v", err)
	}

	return wr.display.Show()
}

// renderForecast renders forecast information
func (wr *WeatherInfoRenderer) renderForecast(canvas display.Canvas, bounds image.Rectangle, font display.Font) error {
	if len(wr.forecast) == 0 {
		return wr.renderCurrentWeather(canvas, bounds, font)
	}

	// Show next forecast period (usually next 3-hour period)
	nextForecast := wr.forecast[0]

	centerX := bounds.Max.X / 2

	// Format forecast time (e.g., "3PM")
	timeStr := nextForecast.Timestamp.Format("3PM")
	tempStr := wr.formatTemperature(nextForecast.Temperature)

	// Draw forecast time
	timeY := bounds.Max.Y/2 - 8
	if err := canvas.DrawText(timeStr, centerX-len(timeStr)*3, timeY, wr.config.DetailColor, font); err != nil {
		return fmt.Errorf("failed to draw forecast time: %v", err)
	}

	// Draw forecast temperature
	tempY := bounds.Max.Y/2 + 4
	if err := canvas.DrawText(tempStr, centerX-len(tempStr)*3, tempY, wr.config.TemperatureColor, font); err != nil {
		return fmt.Errorf("failed to draw forecast temp: %v", err)
	}

	return wr.display.Show()
}

// renderNoWeather displays a message when no weather data is available
func (wr *WeatherInfoRenderer) renderNoWeather() error {
	canvas := wr.display.GetCanvas()
	bounds := canvas.Bounds()

	canvas.Clear()

	noWeatherText := "No weather data"
	textX := (bounds.Max.X - len(noWeatherText)*6) / 2 // Center horizontally (approximate)
	textY := bounds.Max.Y / 2                          // Center vertically

	font := wr.getFont()

	if err := canvas.DrawText(noWeatherText, textX, textY, wr.config.DetailColor, font); err != nil {
		return fmt.Errorf("failed to draw no weather text: %v", err)
	}

	return wr.display.Show()
}

// getNextElement determines the next weather element to display
func (wr *WeatherInfoRenderer) getNextElement(current WeatherElement) WeatherElement {
	elements := []WeatherElement{ElementCurrent}

	if wr.config.ShowFeelsLike {
		elements = append(elements, ElementFeelsLike)
	}
	if wr.config.ShowHumidity {
		elements = append(elements, ElementHumidity)
	}
	if wr.config.ShowWindSpeed {
		elements = append(elements, ElementWind)
	}
	if wr.config.ShowPressure {
		elements = append(elements, ElementPressure)
	}
	if wr.config.ShowForecast {
		elements = append(elements, ElementForecast)
	}

	// Find current element index
	currentIndex := 0
	for i, element := range elements {
		if element == current {
			currentIndex = i
			break
		}
	}

	// Return next element (wrap around)
	nextIndex := (currentIndex + 1) % len(elements)
	return elements[nextIndex]
}

// formatTemperature formats temperature based on units configuration
func (wr *WeatherInfoRenderer) formatTemperature(temp float64) string {
	if wr.config.Units == "metric" {
		celsius := (temp - 32) * 5 / 9
		return fmt.Sprintf("%.0f°C", celsius)
	}
	return fmt.Sprintf("%.0f°F", temp)
}

// formatLocation formats location string based on display configuration
func (wr *WeatherInfoRenderer) formatLocation() string {
	if wr.weatherData == nil {
		return ""
	}

	location := wr.weatherData.Location

	switch wr.config.LocationDisplay {
	case "full":
		if location.Country != "" {
			return fmt.Sprintf("%s, %s", location.City, location.Country)
		}
		return location.City
	case "short":
		// Return just city name, truncated if needed
		city := location.City
		if len(city) > 10 {
			city = city[:10]
		}
		return city
	default:
		return ""
	}
}

// getFont returns the font to use for weather text rendering
func (wr *WeatherInfoRenderer) getFont() display.Font {
	// Would return actual font based on config.FontSize
	// For now, return nil and let display package handle default
	return nil
}

// IsActive returns whether the renderer is currently active
func (wr *WeatherInfoRenderer) IsActive() bool {
	wr.mutex.RLock()
	defer wr.mutex.RUnlock()
	return wr.isActive
}

// GetConfig returns the current renderer configuration
func (wr *WeatherInfoRenderer) GetConfig() WeatherRenderConfig {
	return wr.config
}

// UpdateConfig updates the renderer configuration
func (wr *WeatherInfoRenderer) UpdateConfig(config WeatherRenderConfig) {
	wr.config = config
	wr.logger.Info("Weather renderer configuration updated")
}

// GetLastUpdate returns the time of the last weather data update
func (wr *WeatherInfoRenderer) GetLastUpdate() time.Time {
	return wr.lastUpdate
}

// HasWeatherData returns true if weather data is available
func (wr *WeatherInfoRenderer) HasWeatherData() bool {
	wr.mutex.RLock()
	defer wr.mutex.RUnlock()
	return wr.weatherData != nil
}

// abbreviateCondition shortens weather condition names for display
func (wr *WeatherInfoRenderer) abbreviateCondition(condition string) string {
	// Common weather condition abbreviations for LED matrix display
	abbreviations := map[string]string{
		"Thunderstorm":  "Storm",
		"Heavy Rain":    "H.Rain",
		"Light Rain":    "L.Rain",
		"Partly Cloudy": "P.Cloudy",
		"Overcast":      "Overcast",
		"Light Snow":    "L.Snow",
		"Heavy Snow":    "H.Snow",
	}

	if abbr, exists := abbreviations[condition]; exists {
		return abbr
	}

	// If condition is too long, truncate it
	if len(condition) > 8 {
		return condition[:8]
	}

	return condition
}

// ConvertUnits converts temperature and other measurements between imperial and metric
func (wr *WeatherInfoRenderer) ConvertUnits(weatherData *models.WeatherData, toUnits string) *models.WeatherData {
	if weatherData == nil {
		return nil
	}

	// Create a copy to avoid modifying original data
	converted := *weatherData

	if toUnits == "metric" && wr.config.Units == "imperial" {
		// Convert Fahrenheit to Celsius
		converted.Current.Temperature = (weatherData.Current.Temperature - 32) * 5 / 9
		converted.Current.FeelsLike = (weatherData.Current.FeelsLike - 32) * 5 / 9
		// Convert mph to km/h
		converted.Current.WindSpeed = weatherData.Current.WindSpeed * 1.609344
	} else if toUnits == "imperial" && wr.config.Units == "metric" {
		// Convert Celsius to Fahrenheit
		converted.Current.Temperature = (weatherData.Current.Temperature * 9 / 5) + 32
		converted.Current.FeelsLike = (weatherData.Current.FeelsLike * 9 / 5) + 32
		// Convert km/h to mph
		converted.Current.WindSpeed = weatherData.Current.WindSpeed / 1.609344
	}

	return &converted
}

// SetUnits updates the display units configuration
func (wr *WeatherInfoRenderer) SetUnits(units string) {
	if units == "imperial" || units == "metric" {
		wr.config.Units = units
		wr.logger.Info("Weather display units updated to: %s", units)
	} else {
		wr.logger.Warn("Invalid weather units: %s, must be 'imperial' or 'metric'", units)
	}
}
