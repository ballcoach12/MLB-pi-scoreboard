package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"mlb-led-scoreboard/internal/errors"
	"mlb-led-scoreboard/internal/models"
)

// Client provides weather data from OpenWeatherMap API
type Client struct {
	httpClient *http.Client
	apiKey     string
	baseURL    string
	logger     Logger
}

// Logger interface for weather client
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// Config represents weather client configuration
type Config struct {
	APIKey    string
	BaseURL   string
	Timeout   time.Duration
	UserAgent string
}

// DefaultConfig returns default weather client configuration
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://api.openweathermap.org/data/2.5",
		Timeout:   15 * time.Second,
		UserAgent: "MLB-LED-Scoreboard/1.0",
	}
}

// NewClient creates a new weather API client
func NewClient(config Config, logger Logger) (*Client, error) {
	if config.APIKey == "" {
		return nil, errors.NewServiceError(
			errors.ErrConfigInvalid,
			"weather API key is required",
			"weather-api",
		)
	}

	if config.BaseURL == "" {
		config.BaseURL = DefaultConfig().BaseURL
	}

	if config.Timeout == 0 {
		config.Timeout = DefaultConfig().Timeout
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
		Transport: &userAgentTransport{
			Transport: http.DefaultTransport,
			UserAgent: config.UserAgent,
		},
	}

	return &Client{
		httpClient: httpClient,
		apiKey:     config.APIKey,
		baseURL:    config.BaseURL,
		logger:     logger,
	}, nil
}

// userAgentTransport wraps http.RoundTripper to set User-Agent
type userAgentTransport struct {
	Transport http.RoundTripper
	UserAgent string
}

func (t *userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.UserAgent != "" {
		req.Header.Set("User-Agent", t.UserAgent)
	}
	return t.Transport.RoundTrip(req)
}

// GetCurrentWeather retrieves current weather conditions
func (c *Client) GetCurrentWeather(ctx context.Context, lat, lon float64) (*models.WeatherData, error) {
	endpoint := fmt.Sprintf("%s/weather", c.baseURL)

	params := url.Values{}
	params.Add("lat", fmt.Sprintf("%.6f", lat))
	params.Add("lon", fmt.Sprintf("%.6f", lon))
	params.Add("appid", c.apiKey)
	params.Add("units", "imperial") // Fahrenheit for US audiences

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	c.logger.Debug("Fetching current weather: %s", fullURL)

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, errors.WrapError(err,
			errors.ErrWeatherAPIFailed,
			"failed to create weather request",
			"weather-api",
		)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, errors.WrapRetryableError(err,
			errors.ErrNetworkUnavailable,
			"failed to fetch weather data",
			"weather-api",
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.handleAPIError(resp)
	}

	var owmResp OpenWeatherMapCurrentResponse
	if err := json.NewDecoder(resp.Body).Decode(&owmResp); err != nil {
		return nil, errors.WrapError(err,
			errors.ErrDataParseFailed,
			"failed to parse weather response",
			"weather-api",
		)
	}

	weather := c.convertCurrentWeather(&owmResp)
	c.logger.Debug("Retrieved current weather for coordinates (%.6f, %.6f): %s, %.1f°F",
		lat, lon, weather.Current.Condition, weather.Current.Temperature)

	return weather, nil
}

// GetWeatherByCity retrieves current weather by city name
func (c *Client) GetWeatherByCity(ctx context.Context, city, state, country string) (*models.WeatherData, error) {
	endpoint := fmt.Sprintf("%s/weather", c.baseURL)

	// Construct city query string
	var cityQuery string
	if state != "" && country != "" {
		cityQuery = fmt.Sprintf("%s,%s,%s", city, state, country)
	} else if country != "" {
		cityQuery = fmt.Sprintf("%s,%s", city, country)
	} else {
		cityQuery = city
	}

	params := url.Values{}
	params.Add("q", cityQuery)
	params.Add("appid", c.apiKey)
	params.Add("units", "imperial")

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	c.logger.Debug("Fetching weather for city: %s", cityQuery)

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, errors.WrapError(err,
			errors.ErrWeatherAPIFailed,
			"failed to create weather request",
			"weather-api",
		)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, errors.WrapRetryableError(err,
			errors.ErrNetworkUnavailable,
			"failed to fetch weather data",
			"weather-api",
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.handleAPIError(resp)
	}

	var owmResp OpenWeatherMapCurrentResponse
	if err := json.NewDecoder(resp.Body).Decode(&owmResp); err != nil {
		return nil, errors.WrapError(err,
			errors.ErrDataParseFailed,
			"failed to parse weather response",
			"weather-api",
		)
	}

	weather := c.convertCurrentWeather(&owmResp)
	c.logger.Debug("Retrieved weather for city %s: %s, %.1f°F",
		cityQuery, weather.Current.Condition, weather.Current.Temperature)

	return weather, nil
}

// GetWeatherForecast retrieves weather forecast
func (c *Client) GetWeatherForecast(ctx context.Context, lat, lon float64, days int) ([]models.WeatherForecast, error) {
	endpoint := fmt.Sprintf("%s/forecast", c.baseURL)

	params := url.Values{}
	params.Add("lat", fmt.Sprintf("%.6f", lat))
	params.Add("lon", fmt.Sprintf("%.6f", lon))
	params.Add("appid", c.apiKey)
	params.Add("units", "imperial")

	// OpenWeatherMap free plan provides 5-day forecast with 3-hour intervals
	if days > 5 {
		days = 5
	}

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	c.logger.Debug("Fetching weather forecast: %s", fullURL)

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, errors.WrapError(err,
			errors.ErrWeatherAPIFailed,
			"failed to create forecast request",
			"weather-api",
		)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, errors.WrapRetryableError(err,
			errors.ErrNetworkUnavailable,
			"failed to fetch forecast data",
			"weather-api",
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.handleAPIError(resp)
	}

	var owmResp OpenWeatherMapForecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&owmResp); err != nil {
		return nil, errors.WrapError(err,
			errors.ErrDataParseFailed,
			"failed to parse forecast response",
			"weather-api",
		)
	}

	forecasts := c.convertForecastData(&owmResp, days)
	c.logger.Debug("Retrieved %d forecast periods for coordinates (%.6f, %.6f)",
		len(forecasts), lat, lon)

	return forecasts, nil
}

// GetGameWeather retrieves weather for a game venue
func (c *Client) GetGameWeather(ctx context.Context, venue models.Venue) (*models.WeatherData, error) {
	// Use venue coordinates if available
	if venue.Location.Latitude != 0 && venue.Location.Longitude != 0 {
		return c.GetCurrentWeather(ctx, venue.Location.Latitude, venue.Location.Longitude)
	}

	// Fallback to city-based lookup
	if venue.Location.City != "" {
		return c.GetWeatherByCity(ctx, venue.Location.City, venue.Location.State, venue.Location.Country)
	}

	return nil, errors.NewServiceError(
		errors.ErrConfigInvalid,
		fmt.Sprintf("insufficient location data for venue: %s", venue.Name),
		"weather-api",
	)
}

// handleAPIError processes OpenWeatherMap API error responses
func (c *Client) handleAPIError(resp *http.Response) error {
	var errorResp struct {
		COD     int    `json:"cod"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&errorResp); err != nil {
		return errors.WrapError(err,
			errors.ErrWeatherAPIFailed,
			fmt.Sprintf("weather API returned status %d", resp.StatusCode),
			"weather-api",
		)
	}

	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return errors.NewServiceError(
			errors.ErrConfigInvalid,
			"invalid weather API key",
			"weather-api",
		).WithDetails(errorResp.Message)
	case http.StatusNotFound:
		return errors.NewServiceError(
			errors.ErrWeatherAPIFailed,
			"location not found",
			"weather-api",
		).WithDetails(errorResp.Message)
	case http.StatusTooManyRequests:
		return errors.NewRetryableError(
			errors.ErrRateLimitExceeded,
			"weather API rate limit exceeded",
			"weather-api",
		).WithDetails(errorResp.Message)
	default:
		return errors.NewServiceError(
			errors.ErrWeatherAPIFailed,
			fmt.Sprintf("weather API error (status %d)", resp.StatusCode),
			"weather-api",
		).WithDetails(errorResp.Message)
	}
}

// convertCurrentWeather converts OpenWeatherMap response to internal model
func (c *Client) convertCurrentWeather(owmResp *OpenWeatherMapCurrentResponse) *models.WeatherData {
	var condition string
	var description string

	if len(owmResp.Weather) > 0 {
		condition = owmResp.Weather[0].Main
		description = owmResp.Weather[0].Description
	}

	return &models.WeatherData{
		Location: models.Location{
			City:      owmResp.Name,
			Country:   owmResp.Sys.Country,
			Latitude:  owmResp.Coord.Lat,
			Longitude: owmResp.Coord.Lon,
		},
		Current: models.CurrentWeather{
			Temperature:   owmResp.Main.Temp,
			FeelsLike:     owmResp.Main.FeelsLike,
			Humidity:      owmResp.Main.Humidity,
			Pressure:      owmResp.Main.Pressure,
			Condition:     condition,
			Description:   description,
			CloudCover:    owmResp.Clouds.All,
			Visibility:    float64(owmResp.Visibility) / 1000, // Convert meters to km
			UVIndex:       0,                                  // Not available in current weather endpoint
			WindSpeed:     owmResp.Wind.Speed,
			WindDirection: owmResp.Wind.Deg,
		},
		Timestamp: time.Unix(owmResp.Dt, 0),
	}
}

// convertForecastData converts OpenWeatherMap forecast response to internal models
func (c *Client) convertForecastData(owmResp *OpenWeatherMapForecastResponse, maxDays int) []models.WeatherForecast {
	var forecasts []models.WeatherForecast
	currentDay := time.Now().Day()
	dayCount := 0

	for _, item := range owmResp.List {
		timestamp := time.Unix(item.Dt, 0)

		// Skip if we've reached the max days limit
		if dayCount >= maxDays {
			break
		}

		// Track day changes to limit forecast period
		if timestamp.Day() != currentDay {
			dayCount++
			currentDay = timestamp.Day()

			if dayCount >= maxDays {
				break
			}
		}

		var condition string
		var description string

		if len(item.Weather) > 0 {
			condition = item.Weather[0].Main
			description = item.Weather[0].Description
		}

		forecast := models.WeatherForecast{
			Timestamp:     timestamp,
			Temperature:   item.Main.Temp,
			FeelsLike:     item.Main.FeelsLike,
			Humidity:      item.Main.Humidity,
			Pressure:      item.Main.Pressure,
			Condition:     condition,
			Description:   description,
			CloudCover:    item.Clouds.All,
			WindSpeed:     item.Wind.Speed,
			WindDirection: item.Wind.Deg,
			Precipitation: item.Rain.ThreeH + item.Snow.ThreeH, // Combined rain + snow
		}

		forecasts = append(forecasts, forecast)
	}

	return forecasts
}

// ValidateAPIKey tests if the API key is valid
func (c *Client) ValidateAPIKey(ctx context.Context) error {
	// Test API key with a simple current weather request for London
	endpoint := fmt.Sprintf("%s/weather", c.baseURL)

	params := url.Values{}
	params.Add("q", "London,GB")
	params.Add("appid", c.apiKey)

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return errors.WrapError(err,
			errors.ErrWeatherAPIFailed,
			"failed to create validation request",
			"weather-api",
		)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return errors.WrapRetryableError(err,
			errors.ErrNetworkUnavailable,
			"failed to validate API key",
			"weather-api",
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return errors.NewServiceError(
			errors.ErrConfigInvalid,
			"invalid weather API key",
			"weather-api",
		)
	}

	if resp.StatusCode != http.StatusOK {
		return errors.NewServiceError(
			errors.ErrWeatherAPIFailed,
			fmt.Sprintf("API key validation failed with status %d", resp.StatusCode),
			"weather-api",
		)
	}

	c.logger.Info("Weather API key validation successful")
	return nil
}
