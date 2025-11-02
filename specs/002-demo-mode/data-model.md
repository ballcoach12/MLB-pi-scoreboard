# Demo Mode Data Model

**Feature**: Demo Mode for Historical Game Replay  
**Date**: November 2, 2025  
**Status**: Phase 1 Data Design Complete

## Overview

This document defines the data structures, relationships, and validation rules for demo mode functionality. The model extends the existing MLB scoreboard data structures to support historical game replay, caching, and session management.

## Core Demo Entities

### DemoSession

Represents an active demo game session with state tracking and configuration.

```go
type DemoSession struct {
    ID              string                 `json:"id"`              // Unique session identifier
    GameID          string                 `json:"game_id"`         // MLB game PK
    Status          DemoSessionStatus      `json:"status"`          // Current session state
    StartTime       time.Time              `json:"start_time"`      // Session start timestamp
    CurrentInning   int                    `json:"current_inning"`  // 1-9 (or extra innings)
    IsTopInning     bool                   `json:"is_top_inning"`   // true=top, false=bottom
    ElapsedTime     time.Duration          `json:"elapsed_time"`    // Total elapsed session time
    Config          DemoSessionConfig      `json:"config"`          // Session-specific configuration
    GameState       *DemoGameState         `json:"game_state"`      // Current game state
    ProgressLog     []DemoProgressEntry    `json:"progress_log"`    // Inning progression history
    CreatedAt       time.Time              `json:"created_at"`      // Session creation timestamp
    UpdatedAt       time.Time              `json:"updated_at"`      // Last update timestamp
}

type DemoSessionStatus string

const (
    DemoSessionStatusPending    DemoSessionStatus = "pending"     // Created but not started
    DemoSessionStatusActive     DemoSessionStatus = "active"      // Currently playing
    DemoSessionStatusPaused     DemoSessionStatus = "paused"      // Paused by user
    DemoSessionStatusCompleted  DemoSessionStatus = "completed"   // Game finished
    DemoSessionStatusError      DemoSessionStatus = "error"       // Error state
)

type DemoSessionConfig struct {
    InningDurationMinutes    int     `json:"inning_duration_minutes"`    // Minutes per inning (3-20)
    BetweenInningsSeconds   int     `json:"between_innings_seconds"`    // Delay between innings (10-120)
    AutoAdvance             bool    `json:"auto_advance"`               // Automatic inning progression
    ShowDetailedStats       bool    `json:"show_detailed_stats"`        // Display comprehensive statistics
    SpeedMultiplier         float64 `json:"speed_multiplier"`           // Timing speed adjustment (0.1-5.0)
}
```

**Validation Rules**:
- ID: Required, must be unique within active sessions
- GameID: Required, must match valid MLB game format
- CurrentInning: Range 1-20 (support extra innings)
- Config.InningDurationMinutes: Range 3-20
- Config.BetweenInningsSeconds: Range 10-120  
- Config.SpeedMultiplier: Range 0.1-5.0

### DemoGameState

Current state of the demo game including scores, players, and context.

```go
type DemoGameState struct {
    Game            *HistoricalGame        `json:"game"`             // Base game information
    CurrentScore    ScoreState             `json:"current_score"`    // Live score progression
    InningDetails   []InningState          `json:"inning_details"`   // Per-inning breakdown
    BattingOrder    BattingOrderState      `json:"batting_order"`    // Current batting information
    PitchingState   PitchingState          `json:"pitching_state"`   // Current pitching information
    Context         GameContextState       `json:"context"`          // Venue, weather, situation
    LastUpdate      time.Time              `json:"last_update"`      // Last state update time
}

type ScoreState struct {
    HomeScore      int                `json:"home_score"`      // Current home team runs
    AwayScore      int                `json:"away_score"`      // Current away team runs  
    HomeHits       int                `json:"home_hits"`       // Current home team hits
    AwayHits       int                `json:"away_hits"`       // Current away team hits
    HomeErrors     int                `json:"home_errors"`     // Current home team errors
    AwayErrors     int                `json:"away_errors"`     // Current away team errors
    Inning         int                `json:"inning"`          // Current inning (1-based)
    IsTop          bool               `json:"is_top"`          // Top or bottom of inning
    GameComplete   bool               `json:"game_complete"`   // Game finished flag
}

type InningState struct {
    Number         int                `json:"number"`          // Inning number (1-based)
    HomeRuns       int                `json:"home_runs"`       // Runs scored by home team
    AwayRuns       int                `json:"away_runs"`       // Runs scored by away team  
    HomeHits       int                `json:"home_hits"`       // Hits by home team
    AwayHits       int                `json:"away_hits"`       // Hits by away team
    HomeErrors     int                `json:"home_errors"`     // Errors by home team
    AwayErrors     int                `json:"away_errors"`     // Errors by away team
    Completed      bool               `json:"completed"`       // Inning completed flag
    CompletedAt    *time.Time         `json:"completed_at"`    // Completion timestamp
}
```

**Validation Rules**:
- All score values: Non-negative integers
- Inning: Range 1-20  
- Completed innings must have CompletedAt timestamp
- GameComplete can only be true when final inning is completed

### HistoricalGame

Cached representation of a completed MLB game with comprehensive metadata.

```go
type HistoricalGame struct {
    GamePK          string                 `json:"game_pk"`         // MLB game primary key
    GameDate        time.Time              `json:"game_date"`       // Official game date
    Season          string                 `json:"season"`          // Season year (e.g., "2023")
    GameType        string                 `json:"game_type"`       // "R"=regular, "P"=playoff, etc.
    HomeTeam        TeamInfo               `json:"home_team"`       // Home team details
    AwayTeam        TeamInfo               `json:"away_team"`       // Away team details
    FinalScore      FinalScoreInfo         `json:"final_score"`     // Game final results
    InningScores    []InningScoreInfo      `json:"inning_scores"`   // Inning-by-inning scoring
    GameContext     HistoricalGameContext  `json:"game_context"`    // Venue, weather, attendance
    PlayerStats     GamePlayerStats        `json:"player_stats"`    // Individual player performance
    PitchingStats   GamePitchingStats      `json:"pitching_stats"`  // Pitching performance
    GameNotes       []string               `json:"game_notes"`      // Significant events, records
    CacheInfo       GameCacheInfo          `json:"cache_info"`      // Cache metadata
}

type TeamInfo struct {
    TeamID         int                 `json:"team_id"`         // MLB team ID
    TeamCode       string              `json:"team_code"`       // Three-letter code (e.g., "TOR")
    TeamName       string              `json:"team_name"`       // Full team name
    TeamCity       string              `json:"team_city"`       // City name
    Abbreviation   string              `json:"abbreviation"`    // Common abbreviation
    Record         TeamRecord          `json:"record"`          // Season record at game time
}

type TeamRecord struct {
    Wins           int                 `json:"wins"`            // Wins at game time
    Losses         int                 `json:"losses"`          // Losses at game time
    Percentage     float64             `json:"percentage"`      // Win percentage
    GamesBack      string              `json:"games_back"`      // Games behind division leader
    RunDiff        int                 `json:"run_diff"`        // Season run differential
}

type FinalScoreInfo struct {
    HomeRuns       int                 `json:"home_runs"`       // Final home score
    AwayRuns       int                 `json:"away_runs"`       // Final away score
    HomeHits       int                 `json:"home_hits"`       // Total home hits
    AwayHits       int                 `json:"away_hits"`       // Total away hits  
    HomeErrors     int                 `json:"home_errors"`     // Total home errors
    AwayErrors     int                 `json:"away_errors"`     // Total away errors
    TotalInnings   int                 `json:"total_innings"`   // Game length in innings
    GameDuration   string              `json:"game_duration"`   // Game time (e.g., "2:45")
    Winner         string              `json:"winner"`          // Winning team code
}

type InningScoreInfo struct {
    Inning         int                 `json:"inning"`          // Inning number (1-based)
    HomeRuns       int                 `json:"home_runs"`       // Home runs scored this inning
    AwayRuns       int                 `json:"away_runs"`       // Away runs scored this inning
    HomeHits       int                 `json:"home_hits"`       // Home hits this inning
    AwayHits       int                 `json:"away_hits"`       // Away hits this inning
    HomeErrors     int                 `json:"home_errors"`     // Home errors this inning
    AwayErrors     int                 `json:"away_errors"`     // Away errors this inning
}
```

**Validation Rules**:
- GamePK: Required, numeric string format
- GameDate: Required, valid date
- Season: Required, 4-digit year string
- Team codes: Required, 2-3 uppercase characters
- All numeric values: Non-negative integers
- TotalInnings: Minimum 9, maximum 20

### DemoConfiguration

System-wide demo mode configuration and preferences.

```go
type DemoConfiguration struct {
    Enabled                bool                    `json:"enabled"`                  // Demo mode enabled flag
    DefaultSettings        DemoSessionConfig       `json:"default_settings"`         // Default session configuration
    GameSelection          DemoGameSelection       `json:"game_selection"`           // Game filtering preferences  
    CacheSettings          DemoCacheSettings       `json:"cache_settings"`           // Local cache configuration
    DevelopmentMode        DemoDevelopmentConfig   `json:"development_mode"`         // Development-specific settings
    PresentationMode       DemoPresentationConfig  `json:"presentation_mode"`        // Presentation-specific settings
    APISettings           DemoAPISettings         `json:"api_settings"`             // MLB API configuration
    UpdatedAt             time.Time               `json:"updated_at"`               // Last configuration update
}

type DemoGameSelection struct {
    PreferredSeasons       []string               `json:"preferred_seasons"`        // Target seasons (e.g., ["2023", "2024"])
    PreferredTeams         []string               `json:"preferred_teams"`          // Favorite teams for demos
    GameTypes              []string               `json:"game_types"`               // Regular, playoff, etc.
    ExcludeBlowouts        bool                   `json:"exclude_blowouts"`         // Skip games with >10 run difference
    PreferCloseGames       bool                   `json:"prefer_close_games"`       // Favor games within 3 runs
    IncludeExtraInnings    bool                   `json:"include_extra_innings"`    // Allow games >9 innings
    MinimumGameLength      int                    `json:"minimum_game_length"`      // Minimum innings (default: 9)
}

type DemoCacheSettings struct {
    CacheDirectory         string                 `json:"cache_directory"`          // Local cache path
    MaxCachedGames         int                    `json:"max_cached_games"`         // Maximum games to cache
    RefreshIntervalHours   int                    `json:"refresh_interval_hours"`   // Cache refresh frequency
    OfflineMode            bool                   `json:"offline_mode"`             // Disable API calls, cache-only
    PreloadFavorites       bool                   `json:"preload_favorites"`        // Cache preferred teams/seasons
}

type DemoDevelopmentConfig struct {
    FastMode               bool                   `json:"fast_mode"`                // Accelerated timing for testing
    DebugLogging           bool                   `json:"debug_logging"`            // Verbose logging output
    MockAPIFailures        bool                   `json:"mock_api_failures"`        // Simulate API failures for testing
    AllowIncompleteGames   bool                   `json:"allow_incomplete_games"`   // Use games with missing data
}
```

**Validation Rules**:
- PreferredSeasons: Valid 4-digit years only
- PreferredTeams: Valid MLB team codes only  
- CacheDirectory: Valid filesystem path
- MaxCachedGames: Range 10-5000
- RefreshIntervalHours: Range 1-720 (30 days max)
- MinimumGameLength: Range 5-15 innings

## Supporting Data Structures

### DemoProgressEntry

Tracks inning progression for session history and debugging.

```go
type DemoProgressEntry struct {
    Timestamp          time.Time              `json:"timestamp"`           // When inning completed
    Inning             int                    `json:"inning"`              // Inning number
    IsTop              bool                   `json:"is_top"`              // Top/bottom half
    ScoreBefore        ScoreState             `json:"score_before"`        // Score at inning start
    ScoreAfter         ScoreState             `json:"score_after"`         // Score at inning end
    RunsScored         int                    `json:"runs_scored"`         // Runs added this inning
    KeyEvents          []string               `json:"key_events"`          // Notable events (HR, pitching change)
    Duration           time.Duration          `json:"duration"`            // Actual inning duration
}
```

### GameCacheInfo

Metadata for cached historical games management.

```go
type GameCacheInfo struct {
    SourceAPI          string                 `json:"source_api"`          // "mlb-stats" or "rss-fallback"
    CachedAt           time.Time              `json:"cached_at"`           // When data was cached
    LastRefreshed      time.Time              `json:"last_refreshed"`      // Last refresh attempt
    RefreshCount       int                    `json:"refresh_count"`       // Number of refreshes
    DataCompleteness   float64                `json:"data_completeness"`   // Percentage of expected data present
    FileSize           int64                  `json:"file_size"`           // Cache file size in bytes
    Checksum           string                 `json:"checksum"`            // Data integrity checksum
}
```

### BattingOrderState & PitchingState

Current game situation for realistic display.

```go
type BattingOrderState struct {
    CurrentBatter      PlayerInfo             `json:"current_batter"`      // At-bat player
    OnDeck             PlayerInfo             `json:"on_deck"`             // Next batter
    InHole             PlayerInfo             `json:"in_hole"`             // Third batter
    BattingTeam        string                 `json:"batting_team"`        // Current batting team code
    BattingOrder       int                    `json:"batting_order"`       // Position in lineup (1-9)
}

type PitchingState struct {
    CurrentPitcher     PlayerInfo             `json:"current_pitcher"`     // Pitching player
    PitchingTeam       string                 `json:"pitching_team"`       // Current pitching team code
    InningsPitched     float64                `json:"innings_pitched"`     // IP this game
    PitchCount         int                    `json:"pitch_count"`         // Total pitches (estimated)
    EarnedRuns         int                    `json:"earned_runs"`         // ER allowed this game
}

type PlayerInfo struct {
    PlayerID           int                    `json:"player_id"`           // MLB player ID
    FullName           string                 `json:"full_name"`           // Display name
    Position           string                 `json:"position"`            // Primary position
    JerseyNumber       string                 `json:"jersey_number"`       // Uniform number
    BattingAverage     float64                `json:"batting_average"`     // Season BA
    SeasonStats        map[string]interface{} `json:"season_stats"`        // Additional season statistics
}
```

## Data Relationships

```text
DemoSession
├── Contains: DemoGameState
├── References: HistoricalGame (by GameID)
├── Configured by: DemoConfiguration
└── Tracks: []DemoProgressEntry

HistoricalGame  
├── Contains: TeamInfo (home/away)
├── Contains: []InningScoreInfo
├── Contains: PlayerStats
└── Managed by: GameCacheInfo

DemoConfiguration
├── Defines: DemoSessionConfig defaults
├── Controls: DemoGameSelection criteria  
├── Manages: DemoCacheSettings
└── Configures: API integration settings
```

## State Transitions

### DemoSession Status Flow
```text
pending → active → [paused ↔ active] → completed
   ↓         ↓            ↓              ↓
 error ← error ←   error ←        error
```

### Inning Progression Flow  
```text
Top 1st → Bottom 1st → Top 2nd → Bottom 2nd → ... → Bottom 9th → [Extra Innings] → Complete
```

### Cache Refresh Flow
```text
API Request → Success: Update Cache → Failure: Use Cached Data → Fallback: Sample Data
```

## Data Validation & Constraints

### Business Rules
1. **Inning Progression**: Must advance sequentially (1→2→3...), cannot skip innings
2. **Score Consistency**: Scores can only increase or stay same, never decrease  
3. **Time Boundaries**: Game cannot exceed 20 innings or 6 hours duration
4. **Team Validation**: Team codes must exist in MLB team registry
5. **Season Constraints**: Only seasons 2021-2024 supported for historical data

### Performance Constraints  
1. **Memory Usage**: Single session <5MB, total cache <100MB
2. **API Rate Limits**: Max 10 requests/minute to MLB Stats API
3. **File I/O**: Cache operations must complete <1 second
4. **Session Limits**: Maximum 5 concurrent demo sessions

### Data Integrity
1. **Checksums**: All cached games validated with SHA-256 checksums
2. **Schema Validation**: JSON schema validation on all configuration
3. **Referential Integrity**: GameID must reference valid HistoricalGame
4. **Temporal Consistency**: All timestamps in UTC, proper ordering

## Error Handling Patterns

### Data Loading Errors
```go
type DemoDataError struct {
    Type        DemoErrorType     `json:"type"`
    GameID      string            `json:"game_id,omitempty"`
    Message     string            `json:"message"`
    Recoverable bool              `json:"recoverable"`
    Timestamp   time.Time         `json:"timestamp"`
}

type DemoErrorType string

const (
    ErrorTypeAPITimeout     DemoErrorType = "api_timeout"
    ErrorTypeInvalidGame    DemoErrorType = "invalid_game"  
    ErrorTypeCacheCorrupt   DemoErrorType = "cache_corrupt"
    ErrorTypeConfigInvalid  DemoErrorType = "config_invalid"
    ErrorTypeSessionExpired DemoErrorType = "session_expired"
)
```

## Conclusion

This data model provides comprehensive support for demo mode functionality while maintaining compatibility with existing MLB scoreboard architecture. The design supports realistic game progression, robust caching, flexible configuration, and reliable error handling for effective development and demonstration workflows.

**Key Design Principles**:
- **Extensibility**: Model extends existing structures without breaking changes
- **Reliability**: Multiple fallback layers and comprehensive validation
- **Performance**: Efficient caching and memory management  
- **Flexibility**: Configurable timing and game selection criteria
- **Observability**: Comprehensive logging and progress tracking