package mocks

import (
	"context"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// MockWeatherClient provides a mock implementation of the weather API client
type MockWeatherClient struct {
	// Mock data storage
	WeatherData  map[string]*models.WeatherData
	VenueWeather map[string]*models.WeatherData

	// Error simulation
	ReturnError  error
	MethodErrors map[string]error

	// Call tracking
	CallCount      map[string]int
	LastCalledWith map[string][]interface{}

	// Behavior configuration
	SimulateLatency time.Duration

	// Thread safety
	mu sync.RWMutex
}

// NewMockWeatherClient creates a new mock weather API client
func NewMockWeatherClient() *MockWeatherClient {
	return &MockWeatherClient{
		WeatherData:    generateTestWeatherData(),
		VenueWeather:   make(map[string]*models.WeatherData),
		MethodErrors:   make(map[string]error),
		CallCount:      make(map[string]int),
		LastCalledWith: make(map[string][]interface{}),
	}
}

// GetCurrentWeather mock implementation (by coordinates)
func (m *MockWeatherClient) GetCurrentWeather(ctx context.Context, lat, lon float64) (*models.WeatherData, error) {
	m.trackCall("GetCurrentWeather", []interface{}{ctx, lat, lon})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetCurrentWeather"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Use a default location key for coordinates
	key := "default_coords"
	if weather, exists := m.WeatherData[key]; exists {
		weatherCopy := *weather
		weatherCopy.Location.Latitude = lat
		weatherCopy.Location.Longitude = lon
		return &weatherCopy, nil
	}

	// Return default weather data
	return generateDefaultWeather(lat, lon), nil
}

// GetWeatherByCity mock implementation
func (m *MockWeatherClient) GetWeatherByCity(ctx context.Context, city, state, country string) (*models.WeatherData, error) {
	m.trackCall("GetWeatherByCity", []interface{}{ctx, city, state, country})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetWeatherByCity"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Create a key from city/state
	key := city
	if state != "" {
		key += "_" + state
	}

	if weather, exists := m.WeatherData[key]; exists {
		weatherCopy := *weather
		return &weatherCopy, nil
	}

	// Return default weather data for the city
	return generateCityWeather(city, state, country), nil
}

// GetGameWeather mock implementation
func (m *MockWeatherClient) GetGameWeather(ctx context.Context, venue models.Venue) (*models.WeatherData, error) {
	m.trackCall("GetGameWeather", []interface{}{ctx, venue})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetGameWeather"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Use venue ID as key
	venueKey := venue.Name
	if weather, exists := m.VenueWeather[venueKey]; exists {
		weatherCopy := *weather
		return &weatherCopy, nil
	}

	// Return default venue weather
	return generateVenueWeather(venue), nil
}

// Mock configuration methods

// SetError sets a global error that all methods will return
func (m *MockWeatherClient) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = err
}

// SetMethodError sets an error for a specific method
func (m *MockWeatherClient) SetMethodError(method string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.MethodErrors[method] = err
}

// ClearErrors clears all configured errors
func (m *MockWeatherClient) ClearErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = nil
	m.MethodErrors = make(map[string]error)
}

// SetLatency configures artificial latency for all methods
func (m *MockWeatherClient) SetLatency(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SimulateLatency = duration
}

// SetWeatherForCity sets weather data for a specific city
func (m *MockWeatherClient) SetWeatherForCity(city, state string, weather *models.WeatherData) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := city
	if state != "" {
		key += "_" + state
	}

	m.WeatherData[key] = weather
}

// SetWeatherForVenue sets weather data for a specific venue
func (m *MockWeatherClient) SetWeatherForVenue(venueName string, weather *models.WeatherData) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.VenueWeather[venueName] = weather
}

// Verification methods

// GetCallCount returns the number of times a method was called
func (m *MockWeatherClient) GetCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.CallCount[method]
}

// WasCalled returns true if the method was called at least once
func (m *MockWeatherClient) WasCalled(method string) bool {
	return m.GetCallCount(method) > 0
}

// GetLastCallArgs returns the arguments from the last call to the method
func (m *MockWeatherClient) GetLastCallArgs(method string) []interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.LastCalledWith[method]
}

// Reset clears all call tracking data
func (m *MockWeatherClient) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount = make(map[string]int)
	m.LastCalledWith = make(map[string][]interface{})
}

// Helper methods

func (m *MockWeatherClient) trackCall(method string, args []interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount[method]++
	m.LastCalledWith[method] = args
}

func (m *MockWeatherClient) getMethodError(method string) error {
	if m.ReturnError != nil {
		return m.ReturnError
	}

	if err, exists := m.MethodErrors[method]; exists {
		return err
	}

	return nil
}

// Test data generators

func generateTestWeatherData() map[string]*models.WeatherData {
	return map[string]*models.WeatherData{
		"Boston_MA": {
			Location: models.Location{
				City:      "Boston",
				State:     "MA",
				Country:   "US",
				Latitude:  42.3601,
				Longitude: -71.0589,
			},
			Current: models.CurrentWeather{
				Temperature:   68.5,
				FeelsLike:     71.2,
				Humidity:      72,
				Pressure:      1015.3,
				Condition:     "Partly Cloudy",
				Description:   "scattered clouds",
				CloudCover:    35,
				Visibility:    16.1,
				UVIndex:       4.0,
				WindSpeed:     12.3,
				WindDirection: 245.0,
			},
			Timestamp: time.Now(),
		},
		"default_coords": {
			Location: models.Location{
				City:      "Default Location",
				Country:   "US",
				Latitude:  40.7128,
				Longitude: -74.0060,
			},
			Current: models.CurrentWeather{
				Temperature:   70.0,
				FeelsLike:     72.0,
				Humidity:      65,
				Pressure:      1013.25,
				Condition:     "Clear",
				Description:   "clear sky",
				CloudCover:    10,
				Visibility:    16.1,
				UVIndex:       5.0,
				WindSpeed:     8.5,
				WindDirection: 230.0,
			},
			Timestamp: time.Now(),
		},
	}
}

func generateDefaultWeather(lat, lon float64) *models.WeatherData {
	return &models.WeatherData{
		Location: models.Location{
			City:      "Unknown",
			Country:   "US",
			Latitude:  lat,
			Longitude: lon,
		},
		Current: models.CurrentWeather{
			Temperature:   70.0,
			FeelsLike:     72.0,
			Humidity:      65,
			Pressure:      1013.25,
			Condition:     "Clear",
			Description:   "clear sky",
			CloudCover:    10,
			Visibility:    16.1,
			UVIndex:       5.0,
			WindSpeed:     8.5,
			WindDirection: 230.0,
		},
		Timestamp: time.Now(),
	}
}

func generateCityWeather(city, state, country string) *models.WeatherData {
	return &models.WeatherData{
		Location: models.Location{
			City:    city,
			State:   state,
			Country: country,
		},
		Current: models.CurrentWeather{
			Temperature:   72.0,
			FeelsLike:     74.5,
			Humidity:      60,
			Pressure:      1012.5,
			Condition:     "Sunny",
			Description:   "sunny sky",
			CloudCover:    5,
			Visibility:    16.1,
			UVIndex:       6.0,
			WindSpeed:     7.2,
			WindDirection: 180.0,
		},
		Timestamp: time.Now(),
	}
}

func generateVenueWeather(venue models.Venue) *models.WeatherData {
	return &models.WeatherData{
		Location: venue.Location,
		Current: models.CurrentWeather{
			Temperature:   68.0,
			FeelsLike:     70.1,
			Humidity:      68,
			Pressure:      1014.8,
			Condition:     "Partly Cloudy",
			Description:   "few clouds",
			CloudCover:    20,
			Visibility:    16.1,
			UVIndex:       4.5,
			WindSpeed:     9.8,
			WindDirection: 200.0,
		},
		Timestamp: time.Now(),
	}
}
