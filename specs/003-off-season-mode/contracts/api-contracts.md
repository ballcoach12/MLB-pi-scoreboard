# API Contracts: Off-Season Mode

**Date**: 2025-11-24
**Phase**: 1 - API Contract Design
**Status**: Phase 1 Contract Design Complete

## Overview

This document defines the API contracts and service interfaces for Off-Season Mode. Off-Season Mode provides engaging content during MLB off-season periods, including team standings, news feeds, historical data, and countdown timers to season start.

## API Endpoints

### Third-Party API Integrations

```go
// OffSeasonClient defines external API integration patterns
type OffSeasonClient interface {
    // Primary API operations
    GetTeamStandings(ctx context.Context, request StandingsRequest) (StandingsResponse, error)
    GetOffSeasonNews(ctx context.Context, request NewsRequest) (NewsResponse, error)
    GetSeasonSchedule(ctx context.Context, request ScheduleRequest) (ScheduleResponse, error)

    // Health check for external service availability
    HealthCheck(ctx context.Context) error

    // Cleanup and connection management
    Close() error
}

// StandingsRequest defines the request structure for standings API calls
type StandingsRequest struct {
    Season    int    `json:"season"`
    LeagueID  string `json:"league_id,omitempty"`
    DivisionID string `json:"division_id,omitempty"`
}

// StandingsResponse defines the response structure from standings APIs
type StandingsResponse struct {
    Season    int            `json:"season"`
    Teams     []TeamStanding `json:"teams"`
    LastUpdated time.Time    `json:"last_updated"`
}

// NewsRequest defines the request structure for news API calls
type NewsRequest struct {
    TeamIDs   []string  `json:"team_ids,omitempty"`
    Category  string    `json:"category,omitempty"`
    StartDate time.Time `json:"start_date,omitempty"`
    Limit     int       `json:"limit,omitempty"`
}

// NewsResponse defines the response structure from news APIs
type NewsResponse struct {
    Articles    []NewsArticle `json:"articles"`
    TotalCount  int           `json:"total_count"`
    LastUpdated time.Time     `json:"last_updated"`
}

// ScheduleRequest defines the request structure for schedule API calls
type ScheduleRequest struct {
    Season     int       `json:"season"`
    EventTypes []string  `json:"event_types,omitempty"`
}

// ScheduleResponse defines the response structure from schedule APIs
type ScheduleResponse struct {
    Season  int             `json:"season"`
    Events  []ScheduleEvent `json:"events"`
    Updated time.Time       `json:"updated"`
}
```

### HTTP Client Configuration

```go
// OffSeasonConfig defines configuration for external API clients
type OffSeasonConfig struct {
    BaseURL       string        `json:"base_url"`
    APIKey        string        `json:"api_key,omitempty"`
    Timeout       time.Duration `json:"timeout"`
    RetryAttempts int           `json:"retry_attempts"`
    UserAgent     string        `json:"user_agent"`

    // Off-season specific configuration
    NewsProvider     string        `json:"news_provider"`
    StandingsSource  string        `json:"standings_source"`
    RefreshInterval  time.Duration `json:"refresh_interval"`
}
```

## ERROR_HANDLING_TEMP

### Error Types

```go
type OffSeasonAPIError struct {
    Code      string    `json:"code"`
    Message   string    `json:"message"`
    Source    string    `json:"source"`
    Timestamp time.Time `json:"timestamp"`
    Retryable bool      `json:"retryable"`
}

func (e OffSeasonAPIError) Error() string {
    return fmt.Sprintf("off-season API error [%s]: %s", e.Code, e.Message)
}

func (e OffSeasonAPIError) IsRetryable() bool {
    return e.Retryable
}

// Common error types
var (
    ErrStandingsNotAvailable = &OffSeasonAPIError{
        Code:      "STANDINGS_UNAVAILABLE",
        Message:   "Team standings data not available",
        Retryable: true,
    }

    ErrNewsServiceDown = &OffSeasonAPIError{
        Code:      "NEWS_SERVICE_DOWN",
        Message:   "News service temporarily unavailable",
        Retryable: true,
    }

    ErrInvalidSeason = &OffSeasonAPIError{
        Code:      "INVALID_SEASON",
        Message:   "Invalid or unsupported season specified",
        Retryable: false,
    }
)
```

### Rate Limiting and Circuit Breaker

```go
// OffSeasonRateLimiter defines rate limiting for API calls
type OffSeasonRateLimiter interface {
    AllowStandingsRequest(ctx context.Context) error
    AllowNewsRequest(ctx context.Context) error
    AllowScheduleRequest(ctx context.Context) error
}

// OffSeasonCircuitBreaker defines circuit breaker pattern
type OffSeasonCircuitBreaker interface {
    CallStandings(ctx context.Context, fn func() (StandingsResponse, error)) (StandingsResponse, error)
    CallNews(ctx context.Context, fn func() (NewsResponse, error)) (NewsResponse, error)
    CallSchedule(ctx context.Context, fn func() (ScheduleResponse, error)) (ScheduleResponse, error)
}
```

## DATA_MODELS_TEMP

### Core Data Structures

```go
// TeamStanding represents a team's position in standings
type TeamStanding struct {
    TeamID        string  `json:"team_id"`
    TeamName      string  `json:"team_name"`
    Abbreviation  string  `json:"abbreviation"`
    Wins          int     `json:"wins"`
    Losses        int     `json:"losses"`
    WinPercentage float64 `json:"win_percentage"`
    GamesBehind   float64 `json:"games_behind"`
    Division      string  `json:"division"`
    League        string  `json:"league"`
    Position      int     `json:"position"`

    // Extended stats
    RunsScored     int `json:"runs_scored"`
    RunsAllowed    int `json:"runs_allowed"`
    RunDifferential int `json:"run_differential"`
}

// NewsArticle represents a news item
type NewsArticle struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Summary     string    `json:"summary"`
    URL         string    `json:"url"`
    Author      string    `json:"author"`
    PublishedAt time.Time `json:"published_at"`
    TeamIDs     []string  `json:"team_ids"`
    Category    string    `json:"category"`
    Source      string    `json:"source"`
}

// ScheduleEvent represents an off-season event
type ScheduleEvent struct {
    ID          string    `json:"id"`
    Type        string    `json:"type"` // "spring_training", "season_start", "playoffs", etc.
    Name        string    `json:"name"`
    Date        time.Time `json:"date"`
    Description string    `json:"description"`
    Teams       []string  `json:"teams,omitempty"`
    Venue       string    `json:"venue,omitempty"`
}
```

## Authentication and Authorization

### API Key Management

```go
// OffSeasonAuthProvider manages authentication for external APIs
type OffSeasonAuthProvider interface {
    GetAPIKey(ctx context.Context, service string) (string, error)
    RefreshToken(ctx context.Context, service string) error
    ValidateCredentials(ctx context.Context) error
}

// OffSeasonCredentials represents authentication credentials
type OffSeasonCredentials struct {
    APIKey      string    `json:"api_key"`
    Service     string    `json:"service"`
    ExpiresAt   time.Time `json:"expires_at,omitempty"`
    Permissions []string  `json:"permissions"`
}
```

## Configuration Contracts

### Feature Flags and Settings

```go
// OffSeasonFeatureFlags controls off-season mode behavior
type OffSeasonFeatureFlags struct {
    EnableStandings      bool `json:"enable_standings"`
    EnableNews           bool `json:"enable_news"`
    EnableCountdown      bool `json:"enable_countdown"`
    EnableHistoricalData bool `json:"enable_historical_data"`

    // Display settings
    RotationEnabled     bool          `json:"rotation_enabled"`
    RotationInterval    time.Duration `json:"rotation_interval"`
    MaxNewsItems        int           `json:"max_news_items"`
    StandingsRefreshRate time.Duration `json:"standings_refresh_rate"`
}

// OffSeasonDisplayConfig controls display behavior
type OffSeasonDisplayConfig struct {
    DefaultView       string        `json:"default_view"` // "standings", "news", "countdown"
    ViewTimeout       time.Duration `json:"view_timeout"`
    AnimationEnabled  bool          `json:"animation_enabled"`
    ScrollSpeed       int           `json:"scroll_speed"`
    ColorScheme       string        `json:"color_scheme"`
}
```

## Contract Versioning

### API Version Management

```go
// OffSeasonAPIVersion defines API version contracts
type OffSeasonAPIVersion struct {
    Version     string    `json:"version"`
    SupportedOps []string `json:"supported_operations"`
    Deprecated  bool      `json:"deprecated"`
    SunsetDate  time.Time `json:"sunset_date,omitempty"`
}

// Version compatibility
const (
    OffSeasonAPIVersionCurrent = "v1.2"
    OffSeasonAPIVersionMinimum = "v1.0"
)
```

## Testing Contracts

### Mock Implementations

```go
// MockOffSeasonClient for testing
type MockOffSeasonClient struct {
    StandingsData map[string]StandingsResponse
    NewsData      map[string]NewsResponse
    ScheduleData  map[string]ScheduleResponse
    ErrorMode     bool
}

func (m *MockOffSeasonClient) GetTeamStandings(ctx context.Context, req StandingsRequest) (StandingsResponse, error) {
    if m.ErrorMode {
        return StandingsResponse{}, ErrStandingsNotAvailable
    }
    return m.StandingsData[fmt.Sprintf("%d", req.Season)], nil
}

func (m *MockOffSeasonClient) GetOffSeasonNews(ctx context.Context, req NewsRequest) (NewsResponse, error) {
    if m.ErrorMode {
        return NewsResponse{}, ErrNewsServiceDown
    }
    return m.NewsData["default"], nil
}

func (m *MockOffSeasonClient) GetSeasonSchedule(ctx context.Context, req ScheduleRequest) (ScheduleResponse, error) {
    if m.ErrorMode {
        return ScheduleResponse{}, fmt.Errorf("schedule service error")
    }
    return m.ScheduleData[fmt.Sprintf("%d", req.Season)], nil
}

func (m *MockOffSeasonClient) HealthCheck(ctx context.Context) error {
    if m.ErrorMode {
        return fmt.Errorf("health check failed")
    }
    return nil
}

func (m *MockOffSeasonClient) Close() error {
    return nil
}
```

### Contract Tests

```go
// OffSeasonContractTest validates API contract compliance
type OffSeasonContractTest struct {
    Client OffSeasonClient
}

func (t *OffSeasonContractTest) TestStandingsContract(ctx context.Context) error {
    req := StandingsRequest{Season: 2024}
    resp, err := t.Client.GetTeamStandings(ctx, req)
    if err != nil {
        return fmt.Errorf("standings contract failed: %w", err)
    }

    if resp.Season != req.Season {
        return fmt.Errorf("season mismatch: expected %d, got %d", req.Season, resp.Season)
    }

    return nil
}

func (t *OffSeasonContractTest) TestNewsContract(ctx context.Context) error {
    req := NewsRequest{Limit: 10}
    resp, err := t.Client.GetOffSeasonNews(ctx, req)
    if err != nil {
        return fmt.Errorf("news contract failed: %w", err)
    }

    if len(resp.Articles) > req.Limit {
        return fmt.Errorf("too many articles: expected max %d, got %d", req.Limit, len(resp.Articles))
    }

    return nil
}
```

---

*Generated by MLB Scoreboard Contract System*
*Version: 1.0.0*
*Last Updated: 2025-11-24*
