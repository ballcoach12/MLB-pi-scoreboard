package weather

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/api/weather"
	"mlb-led-scoreboard/internal/models"
)

// LocalService manages local weather data retrieval and caching
type LocalService struct {
	client       *weather.Client
	config       LocalConfig
	logger       Logger
	cache        *WeatherCache
	isRunning    bool
	mutex        sync.RWMutex
	stopChan     chan struct{}
	updateTicker *time.Ticker
	subscribers  []chan WeatherUpdate
	subMutex     sync.RWMutex
}

// LocalConfig holds configuration for local weather service
type LocalConfig struct {
	DefaultLocation LocationConfig `json:"default_location"` // Default location for weather
	UpdateInterval  time.Duration  `json:"update_interval"`  // How often to fetch weather
	ForecastEnabled bool           `json:"forecast_enabled"` // Enable forecast fetching
	ForecastDays    int            `json:"forecast_days"`    // Number of forecast days
	CacheEnabled    bool           `json:"cache_enabled"`    // Enable weather caching
	CacheTTL        time.Duration  `json:"cache_ttl"`        // Cache time-to-live
	Units           string         `json:"units"`            // "imperial" or "metric"
	RetryAttempts   int            `json:"retry_attempts"`   // Number of retry attempts
	RetryDelay      time.Duration  `json:"retry_delay"`      // Delay between retries
	FallbackEnabled bool           `json:"fallback_enabled"` // Use cached data when API fails
}

// LocationConfig represents location configuration
type LocationConfig struct {
	City      string  `json:"city"`      // City name
	State     string  `json:"state"`     // State/province
	Country   string  `json:"country"`   // Country code
	Latitude  float64 `json:"latitude"`  // Latitude coordinate
	Longitude float64 `json:"longitude"` // Longitude coordinate
	Name      string  `json:"name"`      // Display name
}

// WeatherUpdate represents a weather data update
type WeatherUpdate struct {
	Current    *models.WeatherData      `json:"current"`
	Forecast   []models.WeatherForecast `json:"forecast"`
	Location   LocationConfig           `json:"location"`
	UpdateTime time.Time                `json:"update_time"`
	Error      error                    `json:"error,omitempty"`
}

// WeatherCache manages cached weather data
type WeatherCache struct {
	current    *models.WeatherData
	forecast   []models.WeatherForecast
	lastUpdate time.Time
	ttl        time.Duration
	mutex      sync.RWMutex
}

// Logger interface for local weather service
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// DefaultLocalConfig returns default configuration for local weather service
func DefaultLocalConfig() LocalConfig {
	return LocalConfig{
		DefaultLocation: LocationConfig{
			City:    "New York",
			State:   "NY",
			Country: "US",
			Name:    "New York City",
		},
		UpdateInterval:  10 * time.Minute,
		ForecastEnabled: true,
		ForecastDays:    3,
		CacheEnabled:    true,
		CacheTTL:        5 * time.Minute,
		Units:           "imperial",
		RetryAttempts:   3,
		RetryDelay:      30 * time.Second,
		FallbackEnabled: true,
	}
}

// NewLocalService creates a new local weather service
func NewLocalService(client *weather.Client, config LocalConfig, logger Logger) *LocalService {
	return &LocalService{
		client:      client,
		config:      config,
		logger:      logger,
		cache:       NewWeatherCache(config.CacheTTL),
		stopChan:    make(chan struct{}),
		subscribers: make([]chan WeatherUpdate, 0),
	}
}

// NewWeatherCache creates a new weather cache
func NewWeatherCache(ttl time.Duration) *WeatherCache {
	return &WeatherCache{
		ttl: ttl,
	}
}

// Start begins the local weather service
func (ls *LocalService) Start(ctx context.Context) error {
	ls.mutex.Lock()
	defer ls.mutex.Unlock()

	if ls.isRunning {
		return fmt.Errorf("local weather service already running")
	}

	ls.logger.Info("Starting local weather service for %s", ls.config.DefaultLocation.Name)

	ls.isRunning = true
	ls.updateTicker = time.NewTicker(ls.config.UpdateInterval)

	// Start update goroutine
	go ls.updateLoop(ctx)

	// Perform initial weather fetch
	go func() {
		if err := ls.fetchWeather(ctx); err != nil {
			ls.logger.Error("Initial weather fetch failed: %v", err)
		}
	}()

	return nil
}

// Stop halts the local weather service
func (ls *LocalService) Stop() error {
	ls.mutex.Lock()
	defer ls.mutex.Unlock()

	if !ls.isRunning {
		return nil
	}

	ls.logger.Info("Stopping local weather service")
	ls.isRunning = false

	if ls.updateTicker != nil {
		ls.updateTicker.Stop()
	}

	close(ls.stopChan)
	return nil
}

// Subscribe adds a subscriber to receive weather updates
func (ls *LocalService) Subscribe() <-chan WeatherUpdate {
	ls.subMutex.Lock()
	defer ls.subMutex.Unlock()

	ch := make(chan WeatherUpdate, 5) // Buffer for updates
	ls.subscribers = append(ls.subscribers, ch)

	ls.logger.Debug("Added weather subscriber (total: %d)", len(ls.subscribers))

	// Send current cached data to new subscriber
	go func() {
		if current, forecast := ls.cache.Get(); current != nil {
			update := WeatherUpdate{
				Current:    current,
				Forecast:   forecast,
				Location:   ls.config.DefaultLocation,
				UpdateTime: ls.cache.lastUpdate,
			}

			select {
			case ch <- update:
			default:
				ls.logger.Warn("Failed to send initial weather to new subscriber")
			}
		}
	}()

	return ch
}

// Unsubscribe removes a subscriber
func (ls *LocalService) Unsubscribe(ch <-chan WeatherUpdate) {
	ls.subMutex.Lock()
	defer ls.subMutex.Unlock()

	for i, subscriber := range ls.subscribers {
		if subscriber == ch {
			// Remove from slice
			ls.subscribers = append(ls.subscribers[:i], ls.subscribers[i+1:]...)
			close(subscriber)
			ls.logger.Debug("Removed weather subscriber (total: %d)", len(ls.subscribers))
			break
		}
	}
}

// GetCurrentWeather returns the most recent weather data
func (ls *LocalService) GetCurrentWeather() (*models.WeatherData, error) {
	current, _ := ls.cache.Get()
	if current == nil {
		return nil, fmt.Errorf("no weather data available")
	}
	return current, nil
}

// GetForecast returns the most recent forecast data
func (ls *LocalService) GetForecast() ([]models.WeatherForecast, error) {
	_, forecast := ls.cache.Get()
	if len(forecast) == 0 {
		return nil, fmt.Errorf("no forecast data available")
	}
	return forecast, nil
}

// GetWeatherByLocation retrieves weather for a specific location
func (ls *LocalService) GetWeatherByLocation(ctx context.Context, location LocationConfig) (*models.WeatherData, error) {
	// Use coordinates if available
	if location.Latitude != 0 && location.Longitude != 0 {
		return ls.client.GetCurrentWeather(ctx, location.Latitude, location.Longitude)
	}

	// Fall back to city-based lookup
	if location.City != "" {
		return ls.client.GetWeatherByCity(ctx, location.City, location.State, location.Country)
	}

	return nil, fmt.Errorf("insufficient location data")
}

// updateLoop is the main loop that fetches weather data
func (ls *LocalService) updateLoop(ctx context.Context) {
	defer ls.logger.Info("Weather update loop stopped")

	for {
		select {
		case <-ctx.Done():
			return
		case <-ls.stopChan:
			return
		case <-ls.updateTicker.C:
			if err := ls.fetchWeather(ctx); err != nil {
				ls.logger.Error("Failed to fetch weather data: %v", err)
			}
		}
	}
}

// fetchWeather retrieves weather data with retry logic
func (ls *LocalService) fetchWeather(ctx context.Context) error {
	ls.logger.Debug("Fetching weather data for %s", ls.config.DefaultLocation.Name)

	var current *models.WeatherData
	var forecast []models.WeatherForecast
	var err error

	// Retry logic for current weather
	for attempt := 1; attempt <= ls.config.RetryAttempts; attempt++ {
		current, err = ls.GetWeatherByLocation(ctx, ls.config.DefaultLocation)
		if err == nil {
			break
		}

		if attempt < ls.config.RetryAttempts {
			ls.logger.Warn("Weather fetch attempt %d failed: %v, retrying in %v",
				attempt, err, ls.config.RetryDelay)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(ls.config.RetryDelay):
			}
		}
	}

	// Fetch forecast if enabled and current weather succeeded
	if ls.config.ForecastEnabled && current != nil {
		location := ls.config.DefaultLocation
		if location.Latitude != 0 && location.Longitude != 0 {
			forecastData, forecastErr := ls.client.GetWeatherForecast(
				ctx, location.Latitude, location.Longitude, ls.config.ForecastDays)

			if forecastErr != nil {
				ls.logger.Warn("Failed to fetch forecast: %v", forecastErr)
			} else {
				forecast = forecastData
			}
		}
	}

	// Handle fetch results
	if err != nil {
		if ls.config.FallbackEnabled {
			// Use cached data if available
			cachedCurrent, cachedForecast := ls.cache.Get()
			if cachedCurrent != nil {
				ls.logger.Warn("Using cached weather data due to fetch failure: %v", err)
				ls.notifySubscribers(WeatherUpdate{
					Current:    cachedCurrent,
					Forecast:   cachedForecast,
					Location:   ls.config.DefaultLocation,
					UpdateTime: ls.cache.lastUpdate,
					Error:      err,
				})
				return nil
			}
		}

		// No fallback data available
		ls.notifySubscribers(WeatherUpdate{
			Location:   ls.config.DefaultLocation,
			UpdateTime: time.Now(),
			Error:      err,
		})
		return err
	}

	// Update cache and notify subscribers
	if ls.config.CacheEnabled {
		ls.cache.Update(current, forecast)
	}

	update := WeatherUpdate{
		Current:    current,
		Forecast:   forecast,
		Location:   ls.config.DefaultLocation,
		UpdateTime: time.Now(),
	}

	ls.notifySubscribers(update)

	ls.logger.Info("Weather data updated: %s, %.1f°F",
		current.Current.Condition, current.Current.Temperature)

	return nil
}

// notifySubscribers sends updates to all subscribers
func (ls *LocalService) notifySubscribers(update WeatherUpdate) {
	ls.subMutex.RLock()
	defer ls.subMutex.RUnlock()

	for _, subscriber := range ls.subscribers {
		select {
		case subscriber <- update:
		default:
			ls.logger.Warn("Weather subscriber channel full, dropping update")
		}
	}
}

// UpdateConfig updates the service configuration
func (ls *LocalService) UpdateConfig(config LocalConfig) {
	ls.config = config
	ls.cache.ttl = config.CacheTTL

	if ls.updateTicker != nil {
		ls.updateTicker.Reset(config.UpdateInterval)
	}

	ls.logger.Info("Local weather service configuration updated")
}

// GetStats returns service statistics
func (ls *LocalService) GetStats() map[string]interface{} {
	current, forecast := ls.cache.Get()

	return map[string]interface{}{
		"is_running":      ls.isRunning,
		"has_current":     current != nil,
		"forecast_count":  len(forecast),
		"last_update":     ls.cache.lastUpdate.Format(time.RFC3339),
		"cache_valid":     ls.cache.IsValid(),
		"subscribers":     len(ls.subscribers),
		"update_interval": ls.config.UpdateInterval.String(),
		"location":        ls.config.DefaultLocation.Name,
	}
}

// Weather cache methods

// Get returns cached weather data if still valid
func (wc *WeatherCache) Get() (*models.WeatherData, []models.WeatherForecast) {
	wc.mutex.RLock()
	defer wc.mutex.RUnlock()

	if !wc.isValidLocked() {
		return nil, nil
	}

	return wc.current, wc.forecast
}

// Update stores new weather data in cache
func (wc *WeatherCache) Update(current *models.WeatherData, forecast []models.WeatherForecast) {
	wc.mutex.Lock()
	defer wc.mutex.Unlock()

	wc.current = current
	wc.forecast = forecast
	wc.lastUpdate = time.Now()
}

// IsValid returns true if cached data is still valid
func (wc *WeatherCache) IsValid() bool {
	wc.mutex.RLock()
	defer wc.mutex.RUnlock()
	return wc.isValidLocked()
}

// isValidLocked checks validity without acquiring lock
func (wc *WeatherCache) isValidLocked() bool {
	if wc.current == nil {
		return false
	}

	return time.Since(wc.lastUpdate) < wc.ttl
}

// Clear removes all cached data
func (wc *WeatherCache) Clear() {
	wc.mutex.Lock()
	defer wc.mutex.Unlock()

	wc.current = nil
	wc.forecast = nil
	wc.lastUpdate = time.Time{}
}
