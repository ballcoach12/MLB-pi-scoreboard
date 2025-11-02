package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/errors"
	"mlb-led-scoreboard/internal/models"
)

// Client provides access to MLB Stats API
type Client struct {
	httpClient  *http.Client
	endpoints   *EndpointBuilder
	parser      *Parser
	rateLimiter *RateLimiter
	logger      Logger
	userAgent   string
}

// Logger interface for the MLB client
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// Config represents MLB client configuration
type Config struct {
	Timeout           time.Duration
	MaxRetries        int
	RetryBackoff      time.Duration
	RequestsPerMinute int
	UserAgent         string
}

// DefaultConfig returns default configuration
func DefaultConfig() Config {
	return Config{
		Timeout:           30 * time.Second,
		MaxRetries:        3,
		RetryBackoff:      2 * time.Second,
		RequestsPerMinute: 60, // Conservative rate limit
		UserAgent:         UserAgent,
	}
}

// NewClient creates a new MLB API client
func NewClient(config Config, logger Logger) *Client {
	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	return &Client{
		httpClient:  httpClient,
		endpoints:   NewEndpointBuilder(),
		parser:      NewParser(),
		rateLimiter: NewRateLimiter(config.RequestsPerMinute),
		logger:      logger,
		userAgent:   config.UserAgent,
	}
}

// GetSchedule retrieves the schedule for a specific date
func (c *Client) GetSchedule(ctx context.Context, date time.Time) ([]models.Game, error) {
	url := c.endpoints.ScheduleURL(date, MLBSportID)

	c.logger.Debug("Fetching schedule for date: %s", date.Format("2006-01-02"))

	var response ScheduleResponse
	if err := c.makeRequest(ctx, url, &response); err != nil {
		return nil, errors.WrapRetryableError(err, errors.ErrMLBAPIUnavailable,
			"Failed to fetch schedule", "mlb-client")
	}

	games, err := c.parser.ParseSchedule(&response)
	if err != nil {
		return nil, errors.WrapError(err, errors.ErrDataParseFailed,
			"Failed to parse schedule response", "mlb-client")
	}

	c.logger.Info("Retrieved %d games for %s", len(games), date.Format("2006-01-02"))
	return games, nil
}

// GetScheduleRange retrieves the schedule for a date range
func (c *Client) GetScheduleRange(ctx context.Context, startDate, endDate time.Time) ([]models.Game, error) {
	url := c.endpoints.ScheduleRangeURL(startDate, endDate, MLBSportID)

	c.logger.Debug("Fetching schedule range: %s to %s",
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))

	var response ScheduleResponse
	if err := c.makeRequest(ctx, url, &response); err != nil {
		return nil, errors.WrapRetryableError(err, errors.ErrMLBAPIUnavailable,
			"Failed to fetch schedule range", "mlb-client")
	}

	games, err := c.parser.ParseSchedule(&response)
	if err != nil {
		return nil, errors.WrapError(err, errors.ErrDataParseFailed,
			"Failed to parse schedule range response", "mlb-client")
	}

	c.logger.Info("Retrieved %d games for date range", len(games))
	return games, nil
}

// GetLiveGame retrieves live data for a specific game
func (c *Client) GetLiveGame(ctx context.Context, gameID string, game *models.Game) error {
	// Convert gameID to int for MLB API
	var gameIDInt int
	if _, err := fmt.Sscanf(gameID, "%d", &gameIDInt); err != nil {
		return errors.NewServiceError(errors.ErrDataParseFailed,
			"Invalid game ID format", "mlb-client").WithContext("game_id", gameID)
	}

	url := c.endpoints.LiveDataURL(gameIDInt)

	c.logger.Debug("Fetching live data for game: %s", gameID)

	var response LiveDataResponse
	if err := c.makeRequest(ctx, url, &response); err != nil {
		return errors.WrapRetryableError(err, errors.ErrMLBAPIUnavailable,
			"Failed to fetch live game data", "mlb-client").WithContext("game_id", gameID)
	}

	if err := c.parser.ParseLiveData(&response, game); err != nil {
		return errors.WrapError(err, errors.ErrDataParseFailed,
			"Failed to parse live game data", "mlb-client").WithContext("game_id", gameID)
	}

	c.logger.Debug("Updated live data for game %s", gameID)
	return nil
}

// GetTeam retrieves information for a specific team
func (c *Client) GetTeam(ctx context.Context, teamID int) (*models.Team, error) {
	url := c.endpoints.TeamsURL(&teamID)

	c.logger.Debug("Fetching team data for ID: %d", teamID)

	var response TeamsResponse
	if err := c.makeRequest(ctx, url, &response); err != nil {
		return nil, errors.WrapRetryableError(err, errors.ErrMLBAPIUnavailable,
			"Failed to fetch team data", "mlb-client").WithContext("team_id", teamID)
	}

	teams, err := c.parser.ParseTeams(&response)
	if err != nil {
		return nil, errors.WrapError(err, errors.ErrDataParseFailed,
			"Failed to parse team data", "mlb-client").WithContext("team_id", teamID)
	}

	if len(teams) == 0 {
		return nil, errors.NewServiceError(errors.ErrMLBAPIUnavailable,
			"Team not found", "mlb-client").WithContext("team_id", teamID)
	}

	c.logger.Debug("Retrieved team data: %s", teams[0].Name)
	return &teams[0], nil
}

// GetAllTeams retrieves information for all MLB teams
func (c *Client) GetAllTeams(ctx context.Context) ([]models.Team, error) {
	url := c.endpoints.TeamsURL(nil)

	c.logger.Debug("Fetching all team data")

	var response TeamsResponse
	if err := c.makeRequest(ctx, url, &response); err != nil {
		return nil, errors.WrapRetryableError(err, errors.ErrMLBAPIUnavailable,
			"Failed to fetch teams", "mlb-client")
	}

	teams, err := c.parser.ParseTeams(&response)
	if err != nil {
		return nil, errors.WrapError(err, errors.ErrDataParseFailed,
			"Failed to parse teams data", "mlb-client")
	}

	c.logger.Info("Retrieved %d teams", len(teams))
	return teams, nil
}

// GetStandings retrieves standings for specified divisions
func (c *Client) GetStandings(ctx context.Context, divisions []string) ([]models.Division, error) {
	season := GetCurrentSeason()
	leagueIDs := GetAllLeagueIDs()
	standingsTypes := []string{RegularSeasonStandings}

	url := c.endpoints.StandingsURL(leagueIDs, season, standingsTypes)

	c.logger.Debug("Fetching standings for season: %d", season)

	var response StandingsResponse
	if err := c.makeRequest(ctx, url, &response); err != nil {
		return nil, errors.WrapRetryableError(err, errors.ErrMLBAPIUnavailable,
			"Failed to fetch standings", "mlb-client")
	}

	allDivisions, err := c.parser.ParseStandings(&response)
	if err != nil {
		return nil, errors.WrapError(err, errors.ErrDataParseFailed,
			"Failed to parse standings", "mlb-client")
	}

	// Filter to requested divisions if specified
	if len(divisions) > 0 {
		var filteredDivisions []models.Division
		divisionMap := make(map[string]bool)
		for _, div := range divisions {
			divisionMap[div] = true
		}

		for _, division := range allDivisions {
			if divisionMap[division.Name] {
				filteredDivisions = append(filteredDivisions, division)
			}
		}
		allDivisions = filteredDivisions
	}

	c.logger.Info("Retrieved standings for %d divisions", len(allDivisions))
	return allDivisions, nil
}

// makeRequest performs an HTTP request with rate limiting and error handling
func (c *Client) makeRequest(ctx context.Context, url string, target interface{}) error {
	// Apply rate limiting
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return errors.WrapError(err, errors.ErrRateLimitExceeded,
			"Rate limit exceeded", "mlb-client")
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	// Execute request with retry logic
	var resp *http.Response
	var lastErr error

	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoffDuration := time.Duration(attempt*attempt) * 2 * time.Second
			c.logger.Debug("Retrying request after %v (attempt %d)", backoffDuration, attempt+1)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoffDuration):
			}
		}

		resp, lastErr = c.httpClient.Do(req)
		if lastErr == nil && resp.StatusCode < 500 {
			break // Success or client error (don't retry client errors)
		}

		if resp != nil {
			resp.Body.Close()
		}

		if lastErr != nil {
			c.logger.Warn("Request failed (attempt %d): %v", attempt+1, lastErr)
		} else {
			c.logger.Warn("Request failed with status %d (attempt %d)", resp.StatusCode, attempt+1)
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		}
	}

	if lastErr != nil {
		return fmt.Errorf("request failed after retries: %w", lastErr)
	}

	defer resp.Body.Close()

	// Handle HTTP errors
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Error("API request failed with status %d: %s", resp.StatusCode, string(body))

		// Try to parse error response
		var errorResp ErrorResponse
		if json.Unmarshal(body, &errorResp) == nil {
			return fmt.Errorf("MLB API error: %s", errorResp.Message)
		}

		return fmt.Errorf("MLB API HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Parse JSON response
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}

// RateLimiter implements rate limiting for API requests
type RateLimiter struct {
	mu       sync.Mutex
	requests []time.Time
	maxRate  int
	window   time.Duration
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	return &RateLimiter{
		requests: make([]time.Time, 0),
		maxRate:  requestsPerMinute,
		window:   time.Minute,
	}
}

// Wait blocks until the request can be made within rate limits
func (rl *RateLimiter) Wait(ctx context.Context) error {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Remove requests older than the window
	cutoff := now.Add(-rl.window)
	validRequests := 0
	for i, requestTime := range rl.requests {
		if requestTime.After(cutoff) {
			rl.requests = rl.requests[i:]
			validRequests = len(rl.requests)
			break
		}
	}

	if validRequests == 0 {
		rl.requests = rl.requests[:0]
	}

	// Check if we can make the request
	if len(rl.requests) >= rl.maxRate {
		// Calculate wait time until the oldest request expires
		oldestRequest := rl.requests[0]
		waitTime := rl.window - now.Sub(oldestRequest)

		// Release mutex while waiting
		rl.mu.Unlock()

		select {
		case <-ctx.Done():
			rl.mu.Lock()
			return ctx.Err()
		case <-time.After(waitTime):
			rl.mu.Lock()
		}
	}

	// Record this request
	rl.requests = append(rl.requests, now)
	return nil
}
