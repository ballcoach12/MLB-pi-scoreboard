# Demo Mode API Contracts

**Feature**: Demo Mode for Historical Game Replay  
**Date**: November 2, 2025  
**Status**: Phase 1 Contract Design Complete

## Overview

This document defines the API contracts for demo mode functionality, including internal service interfaces, external API integrations, and message contracts for inter-service communication. All interfaces follow established Go patterns and maintain compatibility with existing scoreboard architecture.

## Internal Service Contracts

### DemoService Interface

Primary service interface for demo mode functionality management.

```go
// DemoService manages historical game replay sessions and demo mode functionality
type DemoService interface {
    // Session Management
    CreateSession(ctx context.Context, request CreateSessionRequest) (*DemoSession, error)
    GetSession(ctx context.Context, sessionID string) (*DemoSession, error)
    ListSessions(ctx context.Context, filter SessionFilter) ([]DemoSession, error)
    UpdateSession(ctx context.Context, sessionID string, updates SessionUpdates) (*DemoSession, error)
    DeleteSession(ctx context.Context, sessionID string) error
    
    // Session Control  
    StartSession(ctx context.Context, sessionID string) error
    PauseSession(ctx context.Context, sessionID string) error
    ResumeSession(ctx context.Context, sessionID string) error
    StopSession(ctx context.Context, sessionID string) error
    AdvanceInning(ctx context.Context, sessionID string) error
    
    // Game Selection
    ListAvailableGames(ctx context.Context, criteria GameSelectionCriteria) ([]GameSummary, error)
    SearchGames(ctx context.Context, query GameSearchQuery) ([]GameSummary, error)
    GetGameDetails(ctx context.Context, gameID string) (*HistoricalGame, error)
    
    // Configuration
    GetConfiguration(ctx context.Context) (*DemoConfiguration, error)
    UpdateConfiguration(ctx context.Context, config DemoConfiguration) error
    ValidateConfiguration(ctx context.Context, config DemoConfiguration) ([]ValidationError, error)
    
    // Cache Management
    RefreshCache(ctx context.Context, options RefreshOptions) (*RefreshResult, error)
    GetCacheStatus(ctx context.Context) (*CacheStatus, error)
    ClearCache(ctx context.Context, criteria CacheClearCriteria) error
    
    // Health & Monitoring
    GetHealthStatus(ctx context.Context) (*DemoHealthStatus, error)
    GetMetrics(ctx context.Context) (*DemoMetrics, error)
}
```

### HistoricalDataService Interface

Service interface for accessing and caching historical MLB game data.

```go
// HistoricalDataService manages historical game data retrieval and caching
type HistoricalDataService interface {
    // Data Retrieval
    GetHistoricalGame(ctx context.Context, gameID string, options FetchOptions) (*HistoricalGame, error)
    GetGamesByDate(ctx context.Context, date time.Time, teams []string) ([]GameSummary, error)
    GetGamesBySeason(ctx context.Context, season string, criteria SeasonCriteria) ([]GameSummary, error)
    GetInningProgression(ctx context.Context, gameID string) ([]InningScoreInfo, error)
    GetPlayerStats(ctx context.Context, gameID string, playerID int) (*PlayerGameStats, error)
    
    // Cache Operations
    CacheGame(ctx context.Context, game *HistoricalGame) error
    IsCached(ctx context.Context, gameID string) (bool, *GameCacheInfo, error)
    GetCachedGame(ctx context.Context, gameID string) (*HistoricalGame, error)
    InvalidateCache(ctx context.Context, gameID string) error
    
    // API Integration  
    FetchFromMLBAPI(ctx context.Context, gameID string) (*HistoricalGame, error)
    TestAPIConnectivity(ctx context.Context) (*APIHealthCheck, error)
    GetAPIQuotaStatus(ctx context.Context) (*APIQuotaStatus, error)
}
```

### DemoDisplayService Interface  

Service interface for managing demo-specific display behaviors and integrations.

```go
// DemoDisplayService handles demo mode display integration and emulation
type DemoDisplayService interface {
    // Display Integration
    UpdateDemoDisplay(ctx context.Context, sessionID string, gameState *DemoGameState) error
    SetDemoMode(ctx context.Context, enabled bool) error
    GetDisplayStatus(ctx context.Context) (*DisplayStatus, error)
    
    // Terminal Emulation
    EnableTerminalEmulation(ctx context.Context, config TerminalEmulationConfig) error
    DisableTerminalEmulation(ctx context.Context) error
    CaptureDisplayFrame(ctx context.Context, sessionID string) (*DisplayFrame, error)
    
    // Multi-Display Testing
    CreateVirtualDisplay(ctx context.Context, config VirtualDisplayConfig) (string, error)
    RemoveVirtualDisplay(ctx context.Context, displayID string) error
    ListVirtualDisplays(ctx context.Context) ([]VirtualDisplayInfo, error)
    
    // Display Validation
    ValidateDisplayLayout(ctx context.Context, sessionID string) (*LayoutValidation, error)
    TestDisplayComponents(ctx context.Context, components []string) (*ComponentTestResult, error)
}
```

## Request/Response Contracts

### Session Management Contracts

```go
// CreateSessionRequest defines parameters for creating a new demo session
type CreateSessionRequest struct {
    GameID      string                  `json:"game_id" validate:"required"`
    Config      *DemoSessionConfig      `json:"config,omitempty"`
    Name        string                  `json:"name,omitempty"`
    Tags        []string                `json:"tags,omitempty"`
}

// SessionFilter defines criteria for listing and filtering demo sessions  
type SessionFilter struct {
    Status      []DemoSessionStatus     `json:"status,omitempty"`
    GameIDs     []string                `json:"game_ids,omitempty"`
    CreatedAfter *time.Time             `json:"created_after,omitempty"`
    CreatedBefore *time.Time            `json:"created_before,omitempty"`
    Tags        []string                `json:"tags,omitempty"`
    Limit       int                     `json:"limit,omitempty" validate:"min=1,max=100"`
    Offset      int                     `json:"offset,omitempty" validate:"min=0"`
}

// SessionUpdates defines allowable session modifications
type SessionUpdates struct {
    Config      *DemoSessionConfig      `json:"config,omitempty"`
    Name        *string                 `json:"name,omitempty"`
    Tags        *[]string               `json:"tags,omitempty"`
}
```

### Game Selection Contracts

```go
// GameSelectionCriteria defines parameters for finding suitable demo games
type GameSelectionCriteria struct {
    DateRange   *DateRange              `json:"date_range,omitempty"`
    Teams       []string                `json:"teams,omitempty" validate:"dive,min=2,max=3"`
    Seasons     []string                `json:"seasons,omitempty" validate:"dive,len=4"`
    GameTypes   []string                `json:"game_types,omitempty"`
    Preferences *GamePreferences        `json:"preferences,omitempty"`
    Limit       int                     `json:"limit,omitempty" validate:"min=1,max=500"`
}

// GameSearchQuery defines text-based game search parameters
type GameSearchQuery struct {
    Query       string                  `json:"query" validate:"required,min=3"`
    Teams       []string                `json:"teams,omitempty"`
    DateRange   *DateRange              `json:"date_range,omitempty"`
    Fuzzy       bool                    `json:"fuzzy,omitempty"`
    Limit       int                     `json:"limit,omitempty" validate:"min=1,max=100"`
}

// GameSummary provides condensed game information for selection
type GameSummary struct {
    GameID      string                  `json:"game_id"`
    Date        time.Time               `json:"date"`
    HomeTeam    TeamSummary             `json:"home_team"`
    AwayTeam    TeamSummary             `json:"away_team"`
    FinalScore  string                  `json:"final_score"`
    Innings     int                     `json:"innings"`
    Duration    string                  `json:"duration"`
    Highlights  []string                `json:"highlights,omitempty"`
    CacheStatus string                  `json:"cache_status"`
}

type TeamSummary struct {
    Code        string                  `json:"code"`
    Name        string                  `json:"name"`
    Record      string                  `json:"record"`
}

type DateRange struct {
    StartDate   time.Time               `json:"start_date"`
    EndDate     time.Time               `json:"end_date"`
}

type GamePreferences struct {
    PreferCloseGames     bool           `json:"prefer_close_games,omitempty"`
    ExcludeBlowouts      bool           `json:"exclude_blowouts,omitempty"`
    IncludeExtraInnings  bool           `json:"include_extra_innings,omitempty"`
    MinimumInnings       int            `json:"minimum_innings,omitempty" validate:"min=5,max=15"`
    MaximumInnings       int            `json:"maximum_innings,omitempty" validate:"min=9,max=20"`
}
```

### Cache Management Contracts

```go
// RefreshOptions defines parameters for cache refresh operations
type RefreshOptions struct {
    GameIDs         []string            `json:"game_ids,omitempty"`
    Seasons         []string            `json:"seasons,omitempty"`
    Teams           []string            `json:"teams,omitempty"`
    ForceRefresh    bool                `json:"force_refresh,omitempty"`
    MaxConcurrent   int                 `json:"max_concurrent,omitempty" validate:"min=1,max=10"`
}

// RefreshResult provides results of cache refresh operation
type RefreshResult struct {
    TotalRequested  int                 `json:"total_requested"`
    Successful      int                 `json:"successful"`
    Failed          int                 `json:"failed"`
    Skipped         int                 `json:"skipped"`
    Errors          []RefreshError      `json:"errors,omitempty"`
    Duration        time.Duration       `json:"duration"`
    StartedAt       time.Time           `json:"started_at"`
    CompletedAt     time.Time           `json:"completed_at"`
}

type RefreshError struct {
    GameID          string              `json:"game_id"`
    Error           string              `json:"error"`
    Recoverable     bool                `json:"recoverable"`
}

// CacheStatus provides comprehensive cache health information
type CacheStatus struct {
    TotalGames      int                 `json:"total_games"`
    CachedGames     int                 `json:"cached_games"`
    TotalSize       int64               `json:"total_size_bytes"`
    LastRefresh     *time.Time          `json:"last_refresh,omitempty"`
    NextRefresh     *time.Time          `json:"next_refresh,omitempty"`
    HealthScore     float64             `json:"health_score" validate:"min=0,max=1"`
    Issues          []CacheIssue        `json:"issues,omitempty"`
    StoragePath     string              `json:"storage_path"`
}

type CacheIssue struct {
    Type            string              `json:"type"`
    GameID          string              `json:"game_id,omitempty"`
    Severity        string              `json:"severity"`
    Message         string              `json:"message"`
    Suggestion      string              `json:"suggestion,omitempty"`
}
```

## External API Integration Contracts

### MLB Stats API Integration

```go
// MLBStatsAPIClient defines interface for MLB Stats API integration
type MLBStatsAPIClient interface {
    // Schedule Data
    GetSchedule(ctx context.Context, date time.Time, sportID int) (*MLBScheduleResponse, error)
    GetGame(ctx context.Context, gamePK string) (*MLBGameResponse, error)
    GetGameFeed(ctx context.Context, gamePK string) (*MLBGameFeedResponse, error)
    
    // Detailed Game Data
    GetLinescore(ctx context.Context, gamePK string) (*MLBLinescoreResponse, error)
    GetBoxscore(ctx context.Context, gamePK string) (*MLBBoxscoreResponse, error)
    GetPlayByPlay(ctx context.Context, gamePK string) (*MLBPlayByPlayResponse, error)
    
    // Team & Player Data
    GetTeamInfo(ctx context.Context, teamID int) (*MLBTeamResponse, error)
    GetPlayerInfo(ctx context.Context, playerID int) (*MLBPlayerResponse, error)
    GetSeasonStats(ctx context.Context, playerID int, season string) (*MLBStatsResponse, error)
    
    // Health & Monitoring
    HealthCheck(ctx context.Context) (*MLBAPIHealthResponse, error)
    GetRateLimit(ctx context.Context) (*MLBRateLimitResponse, error)
}

// MLBScheduleResponse maps to /api/v1/schedule endpoint
type MLBScheduleResponse struct {
    Copyright   string                  `json:"copyright"`
    TotalItems  int                     `json:"totalItems"`
    TotalEvents int                     `json:"totalEvents"`
    Dates       []MLBScheduleDate       `json:"dates"`
}

type MLBScheduleDate struct {
    Date        string                  `json:"date"`
    TotalItems  int                     `json:"totalItems"`
    Games       []MLBScheduleGame       `json:"games"`
}

type MLBScheduleGame struct {
    GamePK      int                     `json:"gamePk"`
    Link        string                  `json:"link"`
    GameType    string                  `json:"gameType"`
    Season      string                  `json:"season"`
    GameDate    string                  `json:"gameDate"`
    Status      MLBGameStatus           `json:"status"`
    Teams       MLBScheduleTeams        `json:"teams"`
    Venue       MLBVenue                `json:"venue"`
    Weather     *MLBWeather             `json:"weather,omitempty"`
}
```

### RSS Feed Fallback Integration

```go
// RSSFeedClient defines interface for RSS feed fallback data
type RSSFeedClient interface {
    GetLatestScores(ctx context.Context) (*RSSScoresResponse, error)
    GetGameUpdates(ctx context.Context, teamCode string) (*RSSUpdatesResponse, error)
    GetSchedule(ctx context.Context, date time.Time) (*RSSScheduleResponse, error)
    HealthCheck(ctx context.Context) (*RSSHealthResponse, error)
}

// RSSScoresResponse maps to RSS feed score data
type RSSScoresResponse struct {
    FeedTitle   string                  `json:"feed_title"`
    Updated     time.Time               `json:"updated"`
    Games       []RSSGameScore          `json:"games"`
    Source      string                  `json:"source"`
}

type RSSGameScore struct {
    GameID      string                  `json:"game_id"`
    Date        time.Time               `json:"date"`
    HomeTeam    string                  `json:"home_team"`
    AwayTeam    string                  `json:"away_team"`
    HomeScore   int                     `json:"home_score"`
    AwayScore   int                     `json:"away_score"`
    Status      string                  `json:"status"`
    Inning      string                  `json:"inning,omitempty"`
}
```

## Message Contracts for Inter-Service Communication

### Event Messages

```go
// DemoSessionEvent represents state change events in demo sessions
type DemoSessionEvent struct {
    Type        DemoEventType           `json:"type"`
    SessionID   string                  `json:"session_id"`
    Timestamp   time.Time               `json:"timestamp"`
    Data        interface{}             `json:"data"`
    Source      string                  `json:"source"`
}

type DemoEventType string

const (
    EventSessionCreated     DemoEventType = "session_created"
    EventSessionStarted     DemoEventType = "session_started"
    EventSessionPaused      DemoEventType = "session_paused"
    EventSessionResumed     DemoEventType = "session_resumed"
    EventSessionCompleted   DemoEventType = "session_completed"
    EventInningAdvanced     DemoEventType = "inning_advanced"
    EventScoreUpdated       DemoEventType = "score_updated"
    EventGameDataRefreshed  DemoEventType = "game_data_refreshed"
    EventConfigUpdated      DemoEventType = "config_updated"
    EventCacheRefreshed     DemoEventType = "cache_refreshed"
    EventErrorOccurred      DemoEventType = "error_occurred"
)

// InningAdvancedEvent contains details when an inning progresses
type InningAdvancedEvent struct {
    SessionID       string                  `json:"session_id"`
    PreviousInning  int                     `json:"previous_inning"`
    CurrentInning   int                     `json:"current_inning"`
    IsTop           bool                    `json:"is_top"`
    ScoreChange     ScoreChange             `json:"score_change"`
    Duration        time.Duration           `json:"duration"`
}

type ScoreChange struct {
    HomeRunsBefore  int                     `json:"home_runs_before"`
    AwayRunsBefore  int                     `json:"away_runs_before"`
    HomeRunsAfter   int                     `json:"home_runs_after"`
    AwayRunsAfter   int                     `json:"away_runs_after"`
    RunsScored      int                     `json:"runs_scored"`
    ScoringTeam     string                  `json:"scoring_team,omitempty"`
}
```

### Health & Monitoring Contracts

```go
// DemoHealthStatus provides comprehensive health information
type DemoHealthStatus struct {
    Overall         HealthStatus            `json:"overall"`
    Components      map[string]HealthStatus `json:"components"`
    Dependencies    map[string]HealthStatus `json:"dependencies"`
    LastChecked     time.Time               `json:"last_checked"`
    Version         string                  `json:"version"`
    Uptime          time.Duration           `json:"uptime"`
}

type HealthStatus struct {
    Status          string                  `json:"status"` // "healthy", "degraded", "unhealthy"
    Message         string                  `json:"message,omitempty"`
    Details         map[string]interface{}  `json:"details,omitempty"`
    LastChecked     time.Time               `json:"last_checked"`
}

// DemoMetrics provides operational metrics for monitoring
type DemoMetrics struct {
    ActiveSessions      int                     `json:"active_sessions"`
    TotalSessions       int                     `json:"total_sessions"`
    CacheHitRate        float64                 `json:"cache_hit_rate"`
    AvgSessionDuration  time.Duration           `json:"avg_session_duration"`
    APIRequestCount     int64                   `json:"api_request_count"`
    APIErrorRate        float64                 `json:"api_error_rate"`
    MemoryUsage         int64                   `json:"memory_usage_bytes"`
    CacheSize           int64                   `json:"cache_size_bytes"`
    LastUpdate          time.Time               `json:"last_update"`
}
```

## Error Handling Contracts

### Standardized Error Responses

```go
// DemoError provides structured error information for demo mode operations
type DemoError struct {
    Code            string                  `json:"code"`
    Message         string                  `json:"message"`
    Details         map[string]interface{}  `json:"details,omitempty"`
    Timestamp       time.Time               `json:"timestamp"`
    RequestID       string                  `json:"request_id,omitempty"`
    Recoverable     bool                    `json:"recoverable"`
    RetryAfter      *time.Duration          `json:"retry_after,omitempty"`
}

// Common error codes for demo mode operations
const (
    ErrorCodeInvalidGameID      = "DEMO_E001"
    ErrorCodeSessionNotFound    = "DEMO_E002"
    ErrorCodeConfigInvalid      = "DEMO_E003"
    ErrorCodeCacheUnavailable   = "DEMO_E004"
    ErrorCodeAPITimeout         = "DEMO_E005"
    ErrorCodeSessionLimitExceeded = "DEMO_E006"
    ErrorCodeInvalidInning      = "DEMO_E007"
    ErrorCodeDataIncomplete     = "DEMO_E008"
    ErrorCodePermissionDenied   = "DEMO_E009"
    ErrorCodeResourceExhausted  = "DEMO_E010"
)

// ValidationError provides field-specific validation failures
type ValidationError struct {
    Field           string                  `json:"field"`
    Value           interface{}             `json:"value"`
    Message         string                  `json:"message"`
    Code            string                  `json:"code"`
}
```

## Configuration Contracts

### Configuration Validation

```go
// ConfigurationValidator defines interface for validating demo configurations
type ConfigurationValidator interface {
    ValidateSessionConfig(config DemoSessionConfig) ([]ValidationError, error)
    ValidateGameSelection(criteria GameSelectionCriteria) ([]ValidationError, error)
    ValidateCacheSettings(settings DemoCacheSettings) ([]ValidationError, error)
    ValidateAPISettings(settings DemoAPISettings) ([]ValidationError, error)
}

// ConfigurationProvider defines interface for configuration management
type ConfigurationProvider interface {
    Load() (*DemoConfiguration, error)
    Save(config DemoConfiguration) error
    Validate(config DemoConfiguration) ([]ValidationError, error)
    Watch(ctx context.Context) (<-chan DemoConfiguration, error)
    Reload() (*DemoConfiguration, error)
}
```

## Authentication & Authorization Contracts

### Security Integration

```go
// DemoSecurityContext provides authentication and authorization context
type DemoSecurityContext struct {
    UserID          string                  `json:"user_id,omitempty"`
    SessionID       string                  `json:"session_id,omitempty"`
    Permissions     []string                `json:"permissions,omitempty"`
    IPAddress       string                  `json:"ip_address,omitempty"`
    UserAgent       string                  `json:"user_agent,omitempty"`
    IsAuthenticated bool                    `json:"is_authenticated"`
}

// DemoPermissions defines available demo mode permissions
const (
    PermissionCreateSession     = "demo:session:create"
    PermissionReadSession       = "demo:session:read"
    PermissionUpdateSession     = "demo:session:update"
    PermissionDeleteSession     = "demo:session:delete"
    PermissionManageCache       = "demo:cache:manage"
    PermissionUpdateConfig      = "demo:config:update"
    PermissionViewMetrics       = "demo:metrics:view"
)
```

## Testing Contracts

### Mock Interfaces

```go
// MockDemoService provides test implementation of DemoService
type MockDemoService struct {
    Sessions        map[string]*DemoSession
    Configuration   *DemoConfiguration
    CallLog         []MockCall
}

type MockCall struct {
    Method          string                  `json:"method"`
    Args            []interface{}           `json:"args"`
    Result          interface{}             `json:"result"`
    Error           error                   `json:"error,omitempty"`
    Timestamp       time.Time               `json:"timestamp"`
}

// TestDataProvider provides controlled test data for demo mode testing
type TestDataProvider interface {
    GetSampleGames() []HistoricalGame
    GetSampleSession(gameID string) *DemoSession
    GetSampleConfiguration() *DemoConfiguration
    GetAPIErrorScenarios() []APIErrorScenario
    GetCacheFailureScenarios() []CacheFailureScenario
}

type APIErrorScenario struct {
    Name            string                  `json:"name"`
    ErrorType       string                  `json:"error_type"`
    HttpStatusCode  int                     `json:"http_status_code"`
    ResponseBody    string                  `json:"response_body"`
    ShouldRetry     bool                    `json:"should_retry"`
}
```

## Conclusion

These API contracts provide comprehensive interfaces for demo mode functionality while maintaining compatibility with existing scoreboard architecture. The contracts support robust error handling, comprehensive validation, flexible configuration, and thorough testing capabilities.

**Key Contract Principles**:
- **Consistency**: All interfaces follow established Go patterns and conventions
- **Extensibility**: Contracts support future enhancements without breaking changes  
- **Testability**: Mock interfaces and test data providers enable comprehensive testing
- **Observability**: Health checks, metrics, and detailed error responses support monitoring
- **Security**: Authentication context and permission-based authorization built-in
- **Performance**: Efficient data structures with appropriate validation and caching