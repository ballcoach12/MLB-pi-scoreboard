# API Contracts: Player Stats Mode

**Date**: 2025-11-24
**Phase**: 1 - API Contract Design
**Status**: Phase 1 Contract Design Complete

## Overview

This document defines the API contracts and service interfaces for Player Stats Mode. Player Stats Mode provides detailed player statistics, performance analytics, and historical data for individual MLB players during games and seasons.

## API Endpoints

### Third-Party API Integrations

```go
// PlayerStatsClient defines external API integration patterns
type PlayerStatsClient interface {
    // Primary API operations
    GetPlayerStats(ctx context.Context, request PlayerStatsRequest) (PlayerStatsResponse, error)
    GetPlayerBio(ctx context.Context, request PlayerBioRequest) (PlayerBioResponse, error)
    GetSeasonStats(ctx context.Context, request SeasonStatsRequest) (SeasonStatsResponse, error)
    GetGameStats(ctx context.Context, request GameStatsRequest) (GameStatsResponse, error)

    // Advanced statistics
    GetAdvancedStats(ctx context.Context, request AdvancedStatsRequest) (AdvancedStatsResponse, error)
    GetPlayerComparisons(ctx context.Context, request ComparisonRequest) (ComparisonResponse, error)

    // Health check for external service availability
    HealthCheck(ctx context.Context) error

    // Cleanup and connection management
    Close() error
}

// PlayerStatsRequest defines the request structure for player statistics API calls
type PlayerStatsRequest struct {
    PlayerID     string    `json:"player_id"`
    Season       int       `json:"season,omitempty"`
    GameType     string    `json:"game_type,omitempty"` // "R", "P", "W", "S", "A"
    StartDate    time.Time `json:"start_date,omitempty"`
    EndDate      time.Time `json:"end_date,omitempty"`
    StatGroups   []string  `json:"stat_groups,omitempty"` // "hitting", "pitching", "fielding"
}

// PlayerStatsResponse defines the response structure from player statistics APIs
type PlayerStatsResponse struct {
    PlayerID        string                 `json:"player_id"`
    PlayerName      string                 `json:"player_name"`
    Season          int                    `json:"season"`
    HittingStats    *HittingStats         `json:"hitting_stats,omitempty"`
    PitchingStats   *PitchingStats        `json:"pitching_stats,omitempty"`
    FieldingStats   *FieldingStats        `json:"fielding_stats,omitempty"`
    LastUpdated     time.Time             `json:"last_updated"`
}

// PlayerBioRequest defines the request for player biographical information
type PlayerBioRequest struct {
    PlayerID    string `json:"player_id"`
    IncludePhoto bool   `json:"include_photo"`
}

// PlayerBioResponse defines player biographical data
type PlayerBioResponse struct {
    PlayerID        string    `json:"player_id"`
    FullName        string    `json:"full_name"`
    FirstName       string    `json:"first_name"`
    LastName        string    `json:"last_name"`
    Jersey          string    `json:"jersey"`
    Position        string    `json:"position"`
    Team            string    `json:"team"`
    Height          string    `json:"height"`
    Weight          int       `json:"weight"`
    BirthDate       time.Time `json:"birth_date"`
    BirthPlace      string    `json:"birth_place"`
    BatsThrows      string    `json:"bats_throws"`
    MLBDebutDate    time.Time `json:"mlb_debut_date,omitempty"`
    PhotoURL        string    `json:"photo_url,omitempty"`
    LastUpdated     time.Time `json:"last_updated"`
}

// SeasonStatsRequest defines request for season-level statistics
type SeasonStatsRequest struct {
    PlayerID    string   `json:"player_id"`
    Seasons     []int    `json:"seasons"`
    StatType    string   `json:"stat_type"` // "regular", "postseason", "spring"
    TeamID      string   `json:"team_id,omitempty"`
}

// SeasonStatsResponse defines season statistics response
type SeasonStatsResponse struct {
    PlayerID    string        `json:"player_id"`
    Seasons     []SeasonStat  `json:"seasons"`
    CareerTotals interface{}  `json:"career_totals"`
    LastUpdated time.Time     `json:"last_updated"`
}
```

### HTTP Client Configuration

```go
// PlayerStatsConfig defines configuration for external API clients
type PlayerStatsConfig struct {
    BaseURL       string        `json:"base_url"`
    APIKey        string        `json:"api_key,omitempty"`
    Timeout       time.Duration `json:"timeout"`
    RetryAttempts int           `json:"retry_attempts"`
    UserAgent     string        `json:"user_agent"`

    // Player stats specific configuration
    StatsProvider     string        `json:"stats_provider"`
    CacheEnabled      bool          `json:"cache_enabled"`
    CacheTTL          time.Duration `json:"cache_ttl"`
    RefreshInterval   time.Duration `json:"refresh_interval"`
    MaxPlayersPerRequest int        `json:"max_players_per_request"`
}
```

## ERROR_HANDLING_TEMP

### Error Types

```go
// PlayerStatsAPIError defines API-specific error types
type PlayerStatsAPIError struct {
    Code      string    `json:"code"`
    Message   string    `json:"message"`
    PlayerID  string    `json:"player_id,omitempty"`
    Source    string    `json:"source"`
    Timestamp time.Time `json:"timestamp"`
    Retryable bool      `json:"retryable"`
}

func (e PlayerStatsAPIError) Error() string {
    return fmt.Sprintf("player stats API error [%s]: %s", e.Code, e.Message)
}

func (e PlayerStatsAPIError) IsRetryable() bool {
    return e.Retryable
}

// Common error types
var (
    ErrPlayerNotFound = &PlayerStatsAPIError{
        Code:      "PLAYER_NOT_FOUND",
        Message:   "Player not found or invalid player ID",
        Retryable: false,
    }

    ErrStatsNotAvailable = &PlayerStatsAPIError{
        Code:      "STATS_UNAVAILABLE",
        Message:   "Player statistics not available for requested period",
        Retryable: true,
    }

    ErrInvalidStatType = &PlayerStatsAPIError{
        Code:      "INVALID_STAT_TYPE",
        Message:   "Invalid or unsupported statistic type requested",
        Retryable: false,
    }

    ErrRateLimitExceeded = &PlayerStatsAPIError{
        Code:      "RATE_LIMIT_EXCEEDED",
        Message:   "API rate limit exceeded",
        Retryable: true,
    }
)
```

### Rate Limiting and Circuit Breaker

```go
// PlayerStatsRateLimiter defines rate limiting for API calls
type PlayerStatsRateLimiter interface {
    AllowPlayerStatsRequest(ctx context.Context, playerID string) error
    AllowBatchRequest(ctx context.Context, playerCount int) error
    GetRateStatus(ctx context.Context) (*RateStatus, error)
}

// PlayerStatsCircuitBreaker defines circuit breaker pattern
type PlayerStatsCircuitBreaker interface {
    CallPlayerStats(ctx context.Context, fn func() (PlayerStatsResponse, error)) (PlayerStatsResponse, error)
    CallPlayerBio(ctx context.Context, fn func() (PlayerBioResponse, error)) (PlayerBioResponse, error)
    CallSeasonStats(ctx context.Context, fn func() (SeasonStatsResponse, error)) (SeasonStatsResponse, error)
    GetCircuitState(ctx context.Context) (*CircuitState, error)
}
```

## DATA_MODELS_TEMP

### Core Statistics Structures

```go
// HittingStats represents batting statistics
type HittingStats struct {
    GamesPlayed     int     `json:"games_played"`
    AtBats          int     `json:"at_bats"`
    Runs            int     `json:"runs"`
    Hits            int     `json:"hits"`
    Doubles         int     `json:"doubles"`
    Triples         int     `json:"triples"`
    HomeRuns        int     `json:"home_runs"`
    RBIs            int     `json:"rbis"`
    StolenBases     int     `json:"stolen_bases"`
    CaughtStealing  int     `json:"caught_stealing"`
    Walks           int     `json:"walks"`
    Strikeouts      int     `json:"strikeouts"`

    // Calculated stats
    BattingAverage  float64 `json:"batting_average"`
    OnBasePercent   float64 `json:"on_base_percent"`
    SluggingPercent float64 `json:"slugging_percent"`
    OPS             float64 `json:"ops"`

    // Advanced stats
    BABIP           float64 `json:"babip,omitempty"`
    ISO             float64 `json:"iso,omitempty"`
    WRC             float64 `json:"wrc,omitempty"`
    WRCPlus         float64 `json:"wrc_plus,omitempty"`
}

// PitchingStats represents pitching statistics
type PitchingStats struct {
    GamesPlayed        int     `json:"games_played"`
    GamesStarted       int     `json:"games_started"`
    Wins               int     `json:"wins"`
    Losses             int     `json:"losses"`
    Saves              int     `json:"saves"`
    InningsPitched     float64 `json:"innings_pitched"`
    Hits               int     `json:"hits"`
    Runs               int     `json:"runs"`
    EarnedRuns         int     `json:"earned_runs"`
    Walks              int     `json:"walks"`
    Strikeouts         int     `json:"strikeouts"`
    HomeRuns           int     `json:"home_runs"`

    // Calculated stats
    ERA                float64 `json:"era"`
    WHIP               float64 `json:"whip"`
    StrikeoutRate      float64 `json:"strikeout_rate"`
    WalkRate           float64 `json:"walk_rate"`

    // Advanced stats
    FIP                float64 `json:"fip,omitempty"`
    XFIP               float64 `json:"xfip,omitempty"`
    SIERA              float64 `json:"siera,omitempty"`
    WAR                float64 `json:"war,omitempty"`
}

// FieldingStats represents defensive statistics
type FieldingStats struct {
    GamesPlayed     int     `json:"games_played"`
    GamesStarted    int     `json:"games_started"`
    Innings         float64 `json:"innings"`
    Chances         int     `json:"chances"`
    PutOuts         int     `json:"put_outs"`
    Assists         int     `json:"assists"`
    Errors          int     `json:"errors"`
    DoublePlays     int     `json:"double_plays"`

    // Calculated stats
    FieldingPercent float64 `json:"fielding_percent"`

    // Advanced stats
    DRS             float64 `json:"drs,omitempty"`
    UZR             float64 `json:"uzr,omitempty"`
    OAA             float64 `json:"oaa,omitempty"`
}

// SeasonStat represents statistics for a specific season
type SeasonStat struct {
    Season        int            `json:"season"`
    Team          string         `json:"team"`
    League        string         `json:"league"`
    HittingStats  *HittingStats  `json:"hitting_stats,omitempty"`
    PitchingStats *PitchingStats `json:"pitching_stats,omitempty"`
    FieldingStats *FieldingStats `json:"fielding_stats,omitempty"`
}
```

### Advanced Analytics Models

```go
// AdvancedStatsRequest defines request for advanced analytics
type AdvancedStatsRequest struct {
    PlayerID    string   `json:"player_id"`
    StatTypes   []string `json:"stat_types"` // "sabermetric", "statcast", "trajectory"
    Season      int      `json:"season,omitempty"`
    GameType    string   `json:"game_type,omitempty"`
}

// AdvancedStatsResponse defines advanced analytics response
type AdvancedStatsResponse struct {
    PlayerID        string                 `json:"player_id"`
    Season          int                    `json:"season"`
    SabermetricStats *SabermetricStats     `json:"sabermetric_stats,omitempty"`
    StatcastStats    *StatcastStats        `json:"statcast_stats,omitempty"`
    TrajectoryStats  *TrajectoryStats      `json:"trajectory_stats,omitempty"`
    LastUpdated      time.Time             `json:"last_updated"`
}

// SabermetricStats represents advanced statistical analysis
type SabermetricStats struct {
    WAR             float64 `json:"war"`
    WARPerGame      float64 `json:"war_per_game"`
    WPA             float64 `json:"wpa"`
    REW             float64 `json:"rew"`
    BaseRunning     float64 `json:"base_running"`
    PositionalAdj   float64 `json:"positional_adj"`
    LeagueAdj       float64 `json:"league_adj"`
}

// StatcastStats represents Statcast data
type StatcastStats struct {
    ExitVelocity    float64 `json:"exit_velocity"`
    LaunchAngle     float64 `json:"launch_angle"`
    HardHitPercent  float64 `json:"hard_hit_percent"`
    BarrelPercent   float64 `json:"barrel_percent"`
    SweetSpotPercent float64 `json:"sweet_spot_percent"`
    XWOBA           float64 `json:"xwoba"`
    XBA             float64 `json:"xba"`
    XSLG            float64 `json:"xslg"`
}

// ComparisonRequest defines player comparison parameters
type ComparisonRequest struct {
    PlayerIDs   []string `json:"player_ids"`
    Season      int      `json:"season,omitempty"`
    StatGroups  []string `json:"stat_groups"`
    Metrics     []string `json:"metrics"`
}

// ComparisonResponse defines player comparison results
type ComparisonResponse struct {
    Players     []PlayerComparison `json:"players"`
    Rankings    map[string][]PlayerRank `json:"rankings"`
    Insights    []ComparisonInsight `json:"insights"`
    LastUpdated time.Time          `json:"last_updated"`
}

// PlayerComparison represents a player in comparison analysis
type PlayerComparison struct {
    PlayerID    string                 `json:"player_id"`
    PlayerName  string                 `json:"player_name"`
    Stats       map[string]interface{} `json:"stats"`
    Percentiles map[string]float64     `json:"percentiles"`
}
```

## Authentication and Authorization

### API Key Management

```go
// PlayerStatsAuthProvider manages authentication for external APIs
type PlayerStatsAuthProvider interface {
    GetAPIKey(ctx context.Context, service string) (string, error)
    RefreshToken(ctx context.Context, service string) error
    ValidateCredentials(ctx context.Context) error
    GetAccessLevel(ctx context.Context) (string, error)
}

// PlayerStatsCredentials represents authentication credentials
type PlayerStatsCredentials struct {
    APIKey      string    `json:"api_key"`
    Service     string    `json:"service"`
    AccessLevel string    `json:"access_level"`
    ExpiresAt   time.Time `json:"expires_at,omitempty"`
    Permissions []string  `json:"permissions"`
}
```

## Configuration Contracts

### Feature Flags and Settings

```go
// PlayerStatsFeatureFlags controls player stats mode behavior
type PlayerStatsFeatureFlags struct {
    EnableAdvancedStats   bool `json:"enable_advanced_stats"`
    EnableStatcast        bool `json:"enable_statcast"`
    EnableComparisons     bool `json:"enable_comparisons"`
    EnableRealTimeStats   bool `json:"enable_real_time_stats"`
    EnableHistoricalData  bool `json:"enable_historical_data"`

    // Display settings
    ShowPercentiles       bool          `json:"show_percentiles"`
    DefaultStatGroups     []string      `json:"default_stat_groups"`
    RefreshRate          time.Duration `json:"refresh_rate"`
    MaxPlayersToCompare  int           `json:"max_players_to_compare"`
}

// PlayerStatsDisplayConfig controls display behavior
type PlayerStatsDisplayConfig struct {
    DefaultView          string        `json:"default_view"` // "hitting", "pitching", "fielding", "advanced"
    StatDisplayFormat    string        `json:"stat_display_format"` // "detailed", "summary", "compact"
    AnimationEnabled     bool          `json:"animation_enabled"`
    HighlightThresholds  map[string]float64 `json:"highlight_thresholds"`
    ColorScheme          string        `json:"color_scheme"`
    UpdateInterval       time.Duration `json:"update_interval"`
}
```

## Contract Versioning

### API Version Management

```go
// PlayerStatsAPIVersion defines API version contracts
type PlayerStatsAPIVersion struct {
    Version     string    `json:"version"`
    SupportedOps []string `json:"supported_operations"`
    Deprecated  bool      `json:"deprecated"`
    SunsetDate  time.Time `json:"sunset_date,omitempty"`
    BreakingChanges []string `json:"breaking_changes,omitempty"`
}

// Version compatibility
const (
    PlayerStatsAPIVersionCurrent = "v2.1"
    PlayerStatsAPIVersionMinimum = "v1.5"
)
```

## Testing Contracts

### Mock Implementations

```go
// MockPlayerStatsClient for testing
type MockPlayerStatsClient struct {
    PlayerData    map[string]PlayerStatsResponse
    BioData       map[string]PlayerBioResponse
    SeasonData    map[string]SeasonStatsResponse
    AdvancedData  map[string]AdvancedStatsResponse
    ErrorMode     bool
    RateLimited   bool
}

func (m *MockPlayerStatsClient) GetPlayerStats(ctx context.Context, req PlayerStatsRequest) (PlayerStatsResponse, error) {
    if m.ErrorMode {
        return PlayerStatsResponse{}, ErrStatsNotAvailable
    }

    if m.RateLimited {
        return PlayerStatsResponse{}, ErrRateLimitExceeded
    }

    if data, exists := m.PlayerData[req.PlayerID]; exists {
        return data, nil
    }

    return PlayerStatsResponse{}, ErrPlayerNotFound
}

func (m *MockPlayerStatsClient) GetPlayerBio(ctx context.Context, req PlayerBioRequest) (PlayerBioResponse, error) {
    if m.ErrorMode {
        return PlayerBioResponse{}, fmt.Errorf("mock bio error")
    }

    if data, exists := m.BioData[req.PlayerID]; exists {
        return data, nil
    }

    return PlayerBioResponse{}, ErrPlayerNotFound
}

func (m *MockPlayerStatsClient) HealthCheck(ctx context.Context) error {
    if m.ErrorMode {
        return fmt.Errorf("health check failed")
    }
    return nil
}

func (m *MockPlayerStatsClient) Close() error {
    return nil
}
```

### Contract Tests

```go
// PlayerStatsContractTest validates API contract compliance
type PlayerStatsContractTest struct {
    Client PlayerStatsClient
}

func (t *PlayerStatsContractTest) TestPlayerStatsContract(ctx context.Context) error {
    req := PlayerStatsRequest{
        PlayerID: "test-player-123",
        Season:   2024,
    }

    resp, err := t.Client.GetPlayerStats(ctx, req)
    if err != nil {
        return fmt.Errorf("player stats contract failed: %w", err)
    }

    if resp.PlayerID != req.PlayerID {
        return fmt.Errorf("player ID mismatch: expected %s, got %s", req.PlayerID, resp.PlayerID)
    }

    if resp.Season != req.Season {
        return fmt.Errorf("season mismatch: expected %d, got %d", req.Season, resp.Season)
    }

    return nil
}

func (t *PlayerStatsContractTest) TestPlayerBioContract(ctx context.Context) error {
    req := PlayerBioRequest{
        PlayerID: "test-player-123",
    }

    resp, err := t.Client.GetPlayerBio(ctx, req)
    if err != nil {
        return fmt.Errorf("player bio contract failed: %w", err)
    }

    if resp.PlayerID != req.PlayerID {
        return fmt.Errorf("player ID mismatch: expected %s, got %s", req.PlayerID, resp.PlayerID)
    }

    if resp.FullName == "" {
        return fmt.Errorf("full name must be provided")
    }

    return nil
}
```

---

*Generated by MLB Scoreboard Contract System*
*Version: 1.0.0*
*Last Updated: 2025-11-24*
