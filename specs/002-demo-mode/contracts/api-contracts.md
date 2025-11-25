# Demo Mode API Contracts

**Feature**: Demo Mode for Historical Game Replay
**Date**: November 2, 2025
**Phase**: 1 - API Contract Design
**Status**: Draft

## Overview

This document defines the API contracts for demo mode functionality, including external API integrations and message contracts for inter-service communication. All interfaces follow established Go patterns and maintain compatibility with existing scoreboard architecture.

## API Endpoints

### MLB Stats API Integration

Client interface for MLB Stats API integration.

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

Client interface for RSS feed fallback data.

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

## Data Models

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

## Error Handling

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
