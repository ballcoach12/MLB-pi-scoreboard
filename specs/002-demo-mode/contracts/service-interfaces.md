# Demo Mode Service Interfaces

**Feature**: Demo Mode for Historical Game Replay  
**Date**: November 2, 2025  
**Status**: Phase 1 Service Design Complete

## Overview

This document defines the internal service interfaces for demo mode functionality. These interfaces establish clean separation of concerns, enable dependency injection, support comprehensive testing, and maintain compatibility with existing MLB scoreboard architecture.

## Service Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                           Demo Mode Services                        │
├─────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐  │
│  │  DemoService    │    │HistoricalData   │    │ DemoDisplay     │  │
│  │    (Core)       │◄───┤   Service       │    │   Service       │  │
│  │                 │    │                 │    │                 │  │
│  └─────────────────┘    └─────────────────┘    └─────────────────┘  │
│           │                       │                       │          │
│           ▼                       ▼                       ▼          │
├─────────────────────────────────────────────────────────────────────┤
│                        Supporting Services                          │
├─────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐  │
│  │ Configuration   │    │   Cache         │    │   Event         │  │
│  │   Service       │    │  Service        │    │  Service        │  │
│  │                 │    │                 │    │                 │  │
│  └─────────────────┘    └─────────────────┘    └─────────────────┘  │
├─────────────────────────────────────────────────────────────────────┤
│                       External Integrations                        │
├─────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐  │
│  │  MLB Stats API  │    │   RSS Feeds     │    │   File System   │  │
│  │    Client       │    │    Client       │    │     Client      │  │
│  │                 │    │                 │    │                 │  │
│  └─────────────────┘    └─────────────────┘    └─────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
```

## Core Service Interfaces

### DemoService - Primary Orchestration

The main service interface that orchestrates demo mode functionality and maintains session state.

```go
package demo

import (
    "context"
    "time"
)

// DemoService is the primary interface for managing demo mode functionality
// It orchestrates session management, game progression, and integration with display services
type DemoService interface {
    // Session Lifecycle Management
    CreateSession(ctx context.Context, req CreateSessionRequest) (*DemoSession, error)
    GetSession(ctx context.Context, sessionID string) (*DemoSession, error)
    ListSessions(ctx context.Context, filter SessionFilter) (*SessionList, error)
    DeleteSession(ctx context.Context, sessionID string) error
    
    // Session State Control
    StartSession(ctx context.Context, sessionID string) error
    PauseSession(ctx context.Context, sessionID string) error
    ResumeSession(ctx context.Context, sessionID string) error
    StopSession(ctx context.Context, sessionID string) error
    RestartSession(ctx context.Context, sessionID string) error
    
    // Game Progression Control
    AdvanceInning(ctx context.Context, sessionID string) (*InningResult, error)
    JumpToInning(ctx context.Context, sessionID string, inning int, isTop bool) error
    ResetToStart(ctx context.Context, sessionID string) error
    SetPlaybackSpeed(ctx context.Context, sessionID string, multiplier float64) error
    
    // Game Selection & Search
    ListAvailableGames(ctx context.Context, criteria GameSelectionCriteria) (*GameList, error)
    SearchGames(ctx context.Context, query GameSearchQuery) (*GameSearchResult, error)
    GetGamePreview(ctx context.Context, gameID string) (*GamePreview, error)
    
    // Real-time Session Monitoring
    WatchSession(ctx context.Context, sessionID string) (<-chan SessionEvent, error)
    GetSessionMetrics(ctx context.Context, sessionID string) (*SessionMetrics, error)
    
    // Bulk Operations
    CreateMultipleSessions(ctx context.Context, reqs []CreateSessionRequest) (*BulkSessionResult, error)
    DeleteExpiredSessions(ctx context.Context, olderThan time.Time) (*CleanupResult, error)
    
    // Health & Status
    HealthCheck(ctx context.Context) (*ServiceHealthStatus, error)
    GetServiceInfo(ctx context.Context) (*ServiceInfo, error)
}

// Supporting types for DemoService
type CreateSessionRequest struct {
    GameID              string              `json:"game_id" validate:"required"`
    Name                string              `json:"name"`
    Description         string              `json:"description"`
    Config              *DemoSessionConfig  `json:"config"`
    Tags                []string            `json:"tags"`
    AutoStart           bool                `json:"auto_start"`
    ExpiresAt           *time.Time          `json:"expires_at"`
}

type SessionFilter struct {
    Status              []DemoSessionStatus `json:"status"`
    GameIDs             []string            `json:"game_ids"`
    Tags                []string            `json:"tags"`
    CreatedAfter        *time.Time          `json:"created_after"`
    CreatedBefore       *time.Time          `json:"created_before"`
    NamePattern         string              `json:"name_pattern"`
    IncludeExpired      bool                `json:"include_expired"`
    SortBy              string              `json:"sort_by"` // "created", "name", "status", "game_date"
    SortDesc            bool                `json:"sort_desc"`
    Limit               int                 `json:"limit" validate:"min=1,max=1000"`
    Offset              int                 `json:"offset" validate:"min=0"`
}

type SessionList struct {
    Sessions            []DemoSession       `json:"sessions"`
    Total               int                 `json:"total"`
    Filtered            int                 `json:"filtered"`
    HasMore             bool                `json:"has_more"`
    NextOffset          *int                `json:"next_offset,omitempty"`
}

type InningResult struct {
    PreviousInning      InningInfo          `json:"previous_inning"`
    CurrentInning       InningInfo          `json:"current_inning"`
    ScoreChange         ScoreChange         `json:"score_change"`
    Duration            time.Duration       `json:"duration"`
    Events              []InningEvent       `json:"events"`
}

type InningInfo struct {
    Number              int                 `json:"number"`
    IsTop               bool                `json:"is_top"`
    HomeScore           int                 `json:"home_score"`
    AwayScore           int                 `json:"away_score"`
    Outs                int                 `json:"outs"`
}

type InningEvent struct {
    Type                string              `json:"type"` // "hit", "run", "out", "substitution"
    Description         string              `json:"description"`
    PlayerName          string              `json:"player_name,omitempty"`
    Team                string              `json:"team"`
}

type SessionEvent struct {
    Type                DemoEventType       `json:"type"`
    SessionID           string              `json:"session_id"`
    Timestamp           time.Time           `json:"timestamp"`
    Data                interface{}         `json:"data"`
    Sequence            int64               `json:"sequence"`
}

type BulkSessionResult struct {
    Successful          []string            `json:"successful"`
    Failed              []BulkSessionError  `json:"failed"`
    TotalRequested      int                 `json:"total_requested"`
    TotalSuccessful     int                 `json:"total_successful"`
    Duration            time.Duration       `json:"duration"`
}

type BulkSessionError struct {
    Request             CreateSessionRequest `json:"request"`
    Error               string              `json:"error"`
    Code                string              `json:"code"`
}
```

### HistoricalDataService - Data Management

Service interface for fetching, caching, and managing historical MLB game data.

```go
// HistoricalDataService manages historical game data retrieval, caching, and validation
type HistoricalDataService interface {
    // Primary Data Retrieval
    GetHistoricalGame(ctx context.Context, gameID string, opts FetchOptions) (*HistoricalGame, error)
    GetGameDetails(ctx context.Context, gameID string) (*GameDetails, error)
    GetInningProgression(ctx context.Context, gameID string) ([]InningScoreInfo, error)
    GetPlayerStats(ctx context.Context, gameID string) (*GamePlayerStats, error)
    
    // Game Discovery & Search
    GetGamesByDate(ctx context.Context, date time.Time, teams []string) ([]GameSummary, error)
    GetGamesBySeason(ctx context.Context, season string, criteria SeasonCriteria) (*SeasonGameList, error)
    GetGamesForTeam(ctx context.Context, teamCode string, dateRange DateRange) ([]GameSummary, error)
    SearchGames(ctx context.Context, query HistoricalGameQuery) (*HistoricalGameSearchResult, error)
    
    // Data Quality & Validation
    ValidateGameData(ctx context.Context, gameID string) (*DataValidationResult, error)
    GetDataCompleteness(ctx context.Context, gameID string) (*DataCompletenessReport, error)
    RefreshGameData(ctx context.Context, gameID string, force bool) (*RefreshResult, error)
    
    // Cache Management
    IsCached(ctx context.Context, gameID string) (*CacheInfo, error)
    CacheGame(ctx context.Context, game *HistoricalGame, opts CacheOptions) error
    InvalidateCache(ctx context.Context, gameID string) error
    GetCacheStats(ctx context.Context) (*CacheStatistics, error)
    CleanupCache(ctx context.Context, criteria CacheCleanupCriteria) (*CacheCleanupResult, error)
    
    // Bulk Operations
    BulkCacheGames(ctx context.Context, gameIDs []string, opts BulkCacheOptions) (*BulkCacheResult, error)
    BulkValidateGames(ctx context.Context, gameIDs []string) (*BulkValidationResult, error)
    
    // API Integration Health
    TestAPIConnectivity(ctx context.Context) (*APIConnectivityTest, error)
    GetAPIQuotaStatus(ctx context.Context) (*APIQuotaStatus, error)
    GetAPIMetrics(ctx context.Context) (*APIMetrics, error)
}

// Supporting types for HistoricalDataService
type FetchOptions struct {
    UseCache            bool                `json:"use_cache"`
    RefreshCache        bool                `json:"refresh_cache"`
    Timeout             time.Duration       `json:"timeout"`
    IncludePlayerStats  bool                `json:"include_player_stats"`
    IncludePlayByPlay   bool                `json:"include_play_by_play"`
    FallbackToRSS       bool                `json:"fallback_to_rss"`
}

type GameDetails struct {
    Game                HistoricalGame      `json:"game"`
    Weather             *WeatherInfo        `json:"weather,omitempty"`
    Venue               VenueInfo           `json:"venue"`
    Officials           []Official          `json:"officials"`
    Attendance          int                 `json:"attendance"`
    GameDuration        time.Duration       `json:"game_duration"`
    DelayInfo           *DelayInfo          `json:"delay_info,omitempty"`
}

type SeasonCriteria struct {
    Teams               []string            `json:"teams"`
    GameTypes           []string            `json:"game_types"` // "R", "F", "D", "L", "W"
    HomeGamesOnly       bool                `json:"home_games_only"`
    AwayGamesOnly       bool                `json:"away_games_only"`
    DateRange           *DateRange          `json:"date_range"`
    Limit               int                 `json:"limit" validate:"min=1,max=500"`
    Offset              int                 `json:"offset" validate:"min=0"`
}

type HistoricalGameQuery struct {
    TeamCodes           []string            `json:"team_codes"`
    PlayerNames         []string            `json:"player_names"`
    DateRange           DateRange           `json:"date_range"`
    ScoreRange          *ScoreRange         `json:"score_range"`
    InningRange         *InningRange        `json:"inning_range"`
    Keywords            []string            `json:"keywords"`
    GameTypes           []string            `json:"game_types"`
    IncludePostseason   bool                `json:"include_postseason"`
    SortBy              string              `json:"sort_by"` // "date", "score_differential", "innings"
    SortDesc            bool                `json:"sort_desc"`
    Limit               int                 `json:"limit" validate:"min=1,max=200"`
}

type DataValidationResult struct {
    GameID              string              `json:"game_id"`
    IsValid             bool                `json:"is_valid"`
    Completeness        float64             `json:"completeness" validate:"min=0,max=1"`
    Issues              []DataIssue         `json:"issues"`
    LastValidated       time.Time           `json:"last_validated"`
    ValidationRules     []string            `json:"validation_rules"`
}

type DataIssue struct {
    Category            string              `json:"category"` // "missing", "invalid", "inconsistent"
    Severity            string              `json:"severity"` // "error", "warning", "info"
    Field               string              `json:"field"`
    Message             string              `json:"message"`
    Suggestion          string              `json:"suggestion,omitempty"`
}

type BulkCacheOptions struct {
    MaxConcurrent       int                 `json:"max_concurrent" validate:"min=1,max=20"`
    FailFast            bool                `json:"fail_fast"`
    SkipExisting        bool                `json:"skip_existing"`
    ValidateFirst       bool                `json:"validate_first"`
    ProgressCallback    func(int, int)      `json:"-"`
}
```

### DemoDisplayService - Display Integration

Service interface for managing demo mode display integration and visual testing capabilities.

```go
// DemoDisplayService handles demo mode integration with display systems and visual testing
type DemoDisplayService interface {
    // Display State Management
    SetDemoMode(ctx context.Context, enabled bool, config *DisplayDemoConfig) error
    IsDemoMode(ctx context.Context) (bool, error)
    GetDisplayState(ctx context.Context) (*DisplayState, error)
    ResetDisplay(ctx context.Context) error
    
    // Session Display Updates
    UpdateSessionDisplay(ctx context.Context, sessionID string, gameState *DemoGameState) error
    RefreshDisplay(ctx context.Context, sessionID string) error
    ClearDisplay(ctx context.Context, sessionID string) error
    
    // Display Testing & Validation
    TestDisplayLayout(ctx context.Context, sessionID string) (*DisplayLayoutTest, error)
    ValidateColors(ctx context.Context, sessionID string) (*ColorValidationResult, error)
    CheckDisplayBounds(ctx context.Context, sessionID string) (*BoundsCheckResult, error)
    
    // Virtual Display Management
    CreateVirtualDisplay(ctx context.Context, config VirtualDisplayConfig) (*VirtualDisplay, error)
    RemoveVirtualDisplay(ctx context.Context, displayID string) error
    ListVirtualDisplays(ctx context.Context) ([]VirtualDisplayInfo, error)
    ConfigureVirtualDisplay(ctx context.Context, displayID string, config VirtualDisplayConfig) error
    
    // Display Capture & Recording
    CaptureFrame(ctx context.Context, sessionID string, opts CaptureOptions) (*DisplayFrame, error)
    StartRecording(ctx context.Context, sessionID string, opts RecordingOptions) (string, error)
    StopRecording(ctx context.Context, recordingID string) (*RecordingResult, error)
    GetRecording(ctx context.Context, recordingID string) (*DisplayRecording, error)
    
    // Multi-Display Support
    ConfigureMultiDisplay(ctx context.Context, configs []DisplayConfig) error
    SyncDisplays(ctx context.Context, sessionID string) error
    GetDisplaySyncStatus(ctx context.Context) (*DisplaySyncStatus, error)
    
    // Performance Monitoring
    GetDisplayMetrics(ctx context.Context) (*DisplayMetrics, error)
    GetFrameRate(ctx context.Context, sessionID string) (*FrameRateInfo, error)
    
    // Display Events
    SubscribeToDisplayEvents(ctx context.Context) (<-chan DisplayEvent, error)
}

// Supporting types for DemoDisplayService
type DisplayDemoConfig struct {
    ShowDemoIndicator   bool                `json:"show_demo_indicator"`
    IndicatorPosition   string              `json:"indicator_position"` // "top", "bottom", "corner"
    IndicatorText       string              `json:"indicator_text"`
    DimRealData         bool                `json:"dim_real_data"`
    HighlightDemo       bool                `json:"highlight_demo"`
    CustomColors        *DemoColorScheme    `json:"custom_colors,omitempty"`
    BorderStyle         *BorderStyle        `json:"border_style,omitempty"`
}

type DisplayState struct {
    IsDemoMode          bool                `json:"is_demo_mode"`
    ActiveSession       *string             `json:"active_session,omitempty"`
    LastUpdate          time.Time           `json:"last_update"`
    Resolution          Resolution          `json:"resolution"`
    RefreshRate         float64             `json:"refresh_rate"`
    Status              string              `json:"status"` // "active", "idle", "error"
    ErrorMessage        string              `json:"error_message,omitempty"`
}

type DemoGameState struct {
    SessionID           string              `json:"session_id"`
    GameInfo            GameDisplayInfo     `json:"game_info"`
    Score               ScoreInfo           `json:"score"`
    Inning              InningDisplayInfo   `json:"inning"`
    LastPlay            *PlayInfo           `json:"last_play,omitempty"`
    Timestamp           time.Time           `json:"timestamp"`
    IsLive              bool                `json:"is_live"`
}

type VirtualDisplayConfig struct {
    Name                string              `json:"name"`
    Type                string              `json:"type"` // "led_matrix", "terminal", "web", "file"
    Resolution          Resolution          `json:"resolution"`
    ColorDepth          int                 `json:"color_depth"`
    RefreshRate         float64             `json:"refresh_rate"`
    OutputPath          string              `json:"output_path,omitempty"`
    NetworkConfig       *NetworkConfig      `json:"network_config,omitempty"`
}

type CaptureOptions struct {
    Format              string              `json:"format"` // "png", "jpg", "bmp", "raw"
    Quality             int                 `json:"quality" validate:"min=1,max=100"`
    IncludeMetadata     bool                `json:"include_metadata"`
    Timestamp           bool                `json:"timestamp"`
}

type DisplayFrame struct {
    SessionID           string              `json:"session_id"`
    Timestamp           time.Time           `json:"timestamp"`
    Format              string              `json:"format"`
    Resolution          Resolution          `json:"resolution"`
    Data                []byte              `json:"data"`
    Metadata            map[string]interface{} `json:"metadata"`
    FilePath            string              `json:"file_path,omitempty"`
}
```

### ConfigurationService - Configuration Management

Service interface for managing demo mode configuration with validation and hot-reloading support.

```go
// ConfigurationService manages demo mode configuration with validation and change detection
type ConfigurationService interface {
    // Configuration Lifecycle
    Load(ctx context.Context) (*DemoConfiguration, error)
    Save(ctx context.Context, config *DemoConfiguration) error
    Reload(ctx context.Context) (*DemoConfiguration, error)
    Reset(ctx context.Context) (*DemoConfiguration, error)
    
    // Configuration Validation
    Validate(ctx context.Context, config *DemoConfiguration) (*ConfigValidationResult, error)
    ValidatePartial(ctx context.Context, updates map[string]interface{}) (*ConfigValidationResult, error)
    GetValidationRules(ctx context.Context) (*ValidationRules, error)
    
    // Configuration Updates
    UpdateSection(ctx context.Context, section string, updates map[string]interface{}) error
    UpdateField(ctx context.Context, path string, value interface{}) error
    RevertChanges(ctx context.Context, since time.Time) error
    
    // Configuration Monitoring
    WatchChanges(ctx context.Context) (<-chan ConfigChangeEvent, error)
    GetChangeHistory(ctx context.Context, limit int) ([]ConfigChange, error)
    GetCurrentVersion(ctx context.Context) (*ConfigVersion, error)
    
    // Environment Management
    GetEnvironmentConfig(ctx context.Context, env string) (*DemoConfiguration, error)
    SetEnvironment(ctx context.Context, env string) error
    ListEnvironments(ctx context.Context) ([]string, error)
    
    // Configuration Templates
    GetDefaultConfig(ctx context.Context) (*DemoConfiguration, error)
    CreateFromTemplate(ctx context.Context, templateName string, overrides map[string]interface{}) (*DemoConfiguration, error)
    ListTemplates(ctx context.Context) ([]ConfigTemplate, error)
    
    // Configuration Health
    HealthCheck(ctx context.Context) (*ConfigHealthStatus, error)
    GetConfigMetrics(ctx context.Context) (*ConfigMetrics, error)
}

// Supporting types for ConfigurationService
type ConfigValidationResult struct {
    IsValid             bool                `json:"is_valid"`
    Errors              []ValidationError   `json:"errors"`
    Warnings            []ValidationWarning `json:"warnings"`
    ValidatedAt         time.Time           `json:"validated_at"`
    ValidatedBy         string              `json:"validated_by"`
    Schema              string              `json:"schema"`
}

type ValidationRules struct {
    Schema              map[string]interface{} `json:"schema"`
    CustomRules         []CustomValidationRule `json:"custom_rules"`
    Dependencies        map[string][]string    `json:"dependencies"`
    Constraints         map[string]interface{} `json:"constraints"`
}

type ConfigChangeEvent struct {
    Type                string              `json:"type"` // "updated", "reloaded", "reset"
    Section             string              `json:"section"`
    Field               string              `json:"field,omitempty"`
    OldValue            interface{}         `json:"old_value,omitempty"`
    NewValue            interface{}         `json:"new_value,omitempty"`
    Timestamp           time.Time           `json:"timestamp"`
    Source              string              `json:"source"` // "file", "api", "auto"
}

type ConfigChange struct {
    ID                  string              `json:"id"`
    Timestamp           time.Time           `json:"timestamp"`
    User                string              `json:"user,omitempty"`
    Changes             []FieldChange       `json:"changes"`
    Reason              string              `json:"reason,omitempty"`
    Version             string              `json:"version"`
}

type FieldChange struct {
    Path                string              `json:"path"`
    OldValue            interface{}         `json:"old_value"`
    NewValue            interface{}         `json:"new_value"`
    Operation           string              `json:"operation"` // "create", "update", "delete"
}
```

### CacheService - Intelligent Caching

Service interface for managing intelligent caching with performance optimization and storage management.

```go
// CacheService manages intelligent caching for historical game data with performance optimization
type CacheService interface {
    // Core Cache Operations
    Get(ctx context.Context, key string) ([]byte, error)
    Set(ctx context.Context, key string, data []byte, opts CacheSetOptions) error
    Delete(ctx context.Context, key string) error
    Exists(ctx context.Context, key string) (bool, error)
    
    // Batch Operations
    GetMultiple(ctx context.Context, keys []string) (map[string][]byte, error)
    SetMultiple(ctx context.Context, items map[string][]byte, opts CacheSetOptions) error
    DeleteMultiple(ctx context.Context, keys []string) error
    
    // Cache Management
    Clear(ctx context.Context, pattern string) (*ClearResult, error)
    Invalidate(ctx context.Context, tags []string) (*InvalidationResult, error)
    Refresh(ctx context.Context, key string, fetcher DataFetcher) error
    
    // Cache Statistics & Health
    GetStats(ctx context.Context) (*CacheStats, error)
    GetHealth(ctx context.Context) (*CacheHealth, error)
    GetKeyInfo(ctx context.Context, key string) (*KeyInfo, error)
    
    // Storage Management
    Compact(ctx context.Context) (*CompactionResult, error)
    GetStorageInfo(ctx context.Context) (*StorageInfo, error)
    EstimateSize(ctx context.Context, data []byte) (*SizeEstimate, error)
    
    // Advanced Features
    GetWithTTL(ctx context.Context, key string) ([]byte, time.Time, error)
    SetWithCallback(ctx context.Context, key string, data []byte, callback ExpirationCallback) error
    Subscribe(ctx context.Context, pattern string) (<-chan CacheEvent, error)
    
    // Performance Optimization
    Warmup(ctx context.Context, keys []string) (*WarmupResult, error)
    Prefetch(ctx context.Context, predictor PrefetchPredictor) error
    GetHotKeys(ctx context.Context, limit int) ([]KeyStats, error)
}

// Supporting types for CacheService
type CacheSetOptions struct {
    TTL                 time.Duration       `json:"ttl"`
    Tags                []string            `json:"tags"`
    Priority            int                 `json:"priority" validate:"min=0,max=10"`
    Compress            bool                `json:"compress"`
    Replicate           bool                `json:"replicate"`
    OnExpiration        ExpirationCallback  `json:"-"`
}

type CacheStats struct {
    HitRate             float64             `json:"hit_rate"`
    MissRate            float64             `json:"miss_rate"`
    TotalRequests       int64               `json:"total_requests"`
    TotalHits           int64               `json:"total_hits"`
    TotalMisses         int64               `json:"total_misses"`
    KeyCount            int                 `json:"key_count"`
    TotalSize           int64               `json:"total_size_bytes"`
    AverageKeySize      int64               `json:"average_key_size_bytes"`
    EvictionCount       int64               `json:"eviction_count"`
    LastEviction        *time.Time          `json:"last_eviction,omitempty"`
}

type DataFetcher func(ctx context.Context, key string) ([]byte, error)
type ExpirationCallback func(key string, data []byte)
type PrefetchPredictor func(ctx context.Context) ([]string, error)

type CacheEvent struct {
    Type                string              `json:"type"` // "set", "get", "delete", "expire", "evict"
    Key                 string              `json:"key"`
    Timestamp           time.Time           `json:"timestamp"`
    Size                int64               `json:"size,omitempty"`
    TTL                 *time.Duration      `json:"ttl,omitempty"`
}
```

### EventService - Event Management

Service interface for managing demo mode events, notifications, and real-time updates.

```go
// EventService manages demo mode events, notifications, and real-time communication
type EventService interface {
    // Event Publishing
    Publish(ctx context.Context, event Event) error
    PublishBatch(ctx context.Context, events []Event) (*BatchPublishResult, error)
    PublishAsync(ctx context.Context, event Event) (<-chan error, error)
    
    // Event Subscription
    Subscribe(ctx context.Context, filter EventFilter) (<-chan Event, error)
    SubscribeToSession(ctx context.Context, sessionID string) (<-chan SessionEvent, error)
    SubscribeToType(ctx context.Context, eventType string) (<-chan Event, error)
    Unsubscribe(ctx context.Context, subscriptionID string) error
    
    // Event History & Querying
    GetEventHistory(ctx context.Context, filter EventFilter, pagination Pagination) (*EventHistory, error)
    GetSessionEvents(ctx context.Context, sessionID string, since *time.Time) ([]SessionEvent, error)
    SearchEvents(ctx context.Context, query EventQuery) (*EventSearchResult, error)
    
    // Event Metrics & Analytics
    GetEventMetrics(ctx context.Context, timeRange TimeRange) (*EventMetrics, error)
    GetSubscriberCount(ctx context.Context, eventType string) (int, error)
    GetEventStats(ctx context.Context) (*EventStats, error)
    
    // Event Processing
    RegisterHandler(eventType string, handler EventHandler) error
    UnregisterHandler(eventType string, handlerID string) error
    GetRegisteredHandlers(ctx context.Context) (map[string][]HandlerInfo, error)
    
    // Event Persistence
    PersistEvents(ctx context.Context, filter EventFilter) (*PersistenceResult, error)
    LoadPersistedEvents(ctx context.Context, sessionID string) ([]Event, error)
    CleanupOldEvents(ctx context.Context, olderThan time.Time) (*CleanupResult, error)
    
    // Health & Monitoring
    GetEventSystemHealth(ctx context.Context) (*EventSystemHealth, error)
    GetSubscriptionHealth(ctx context.Context, subscriptionID string) (*SubscriptionHealth, error)
}

// Supporting types for EventService
type Event struct {
    ID                  string              `json:"id"`
    Type                string              `json:"type"`
    Source              string              `json:"source"`
    SessionID           string              `json:"session_id,omitempty"`
    Timestamp           time.Time           `json:"timestamp"`
    Data                interface{}         `json:"data"`
    Tags                []string            `json:"tags,omitempty"`
    Priority            int                 `json:"priority" validate:"min=0,max=10"`
    Metadata            map[string]interface{} `json:"metadata,omitempty"`
}

type EventFilter struct {
    Types               []string            `json:"types"`
    Sources             []string            `json:"sources"`
    SessionIDs          []string            `json:"session_ids"`
    Tags                []string            `json:"tags"`
    MinPriority         int                 `json:"min_priority"`
    TimeRange           *TimeRange          `json:"time_range"`
}

type EventHandler func(ctx context.Context, event Event) error

type HandlerInfo struct {
    ID                  string              `json:"id"`
    EventType           string              `json:"event_type"`
    RegisteredAt        time.Time           `json:"registered_at"`
    CallCount           int64               `json:"call_count"`
    LastCalled          *time.Time          `json:"last_called,omitempty"`
    FailureCount        int64               `json:"failure_count"`
}
```

## Service Implementation Patterns

### Dependency Injection Container

```go
// ServiceContainer provides dependency injection for demo mode services
type ServiceContainer struct {
    demoService         DemoService
    dataService         HistoricalDataService
    displayService      DemoDisplayService
    configService       ConfigurationService
    cacheService        CacheService
    eventService        EventService
}

// NewServiceContainer creates a new service container with all dependencies wired
func NewServiceContainer(config *DemoConfiguration) (*ServiceContainer, error) {
    container := &ServiceContainer{}
    
    // Initialize services in dependency order
    container.configService = NewConfigurationService(config)
    container.cacheService = NewCacheService(config.Cache)
    container.eventService = NewEventService(config.Events)
    container.dataService = NewHistoricalDataService(config.API, container.cacheService, container.eventService)
    container.displayService = NewDemoDisplayService(config.Display, container.eventService)
    container.demoService = NewDemoService(container.dataService, container.displayService, 
                                          container.configService, container.eventService)
    
    return container, nil
}

func (c *ServiceContainer) DemoService() DemoService { return c.demoService }
func (c *ServiceContainer) DataService() HistoricalDataService { return c.dataService }
func (c *ServiceContainer) DisplayService() DemoDisplayService { return c.displayService }
func (c *ServiceContainer) ConfigService() ConfigurationService { return c.configService }
func (c *ServiceContainer) CacheService() CacheService { return c.cacheService }
func (c *ServiceContainer) EventService() EventService { return c.eventService }
```

### Service Health Monitoring

```go
// HealthMonitor provides centralized health monitoring for all demo services
type HealthMonitor interface {
    CheckAllServices(ctx context.Context) (*OverallHealthStatus, error)
    CheckService(ctx context.Context, serviceName string) (*ServiceHealthStatus, error)
    RegisterHealthCheck(serviceName string, checker HealthChecker) error
    GetHealthHistory(ctx context.Context, serviceName string) ([]HealthCheckResult, error)
    SubscribeToHealthEvents(ctx context.Context) (<-chan HealthEvent, error)
}

type HealthChecker func(ctx context.Context) (*ServiceHealthStatus, error)

type OverallHealthStatus struct {
    Status              string              `json:"status"` // "healthy", "degraded", "unhealthy"
    Services            map[string]*ServiceHealthStatus `json:"services"`
    Summary             HealthSummary       `json:"summary"`
    LastChecked         time.Time           `json:"last_checked"`
    CheckDuration       time.Duration       `json:"check_duration"`
}

type ServiceHealthStatus struct {
    ServiceName         string              `json:"service_name"`
    Status              string              `json:"status"`
    Message             string              `json:"message,omitempty"`
    Details             map[string]interface{} `json:"details,omitempty"`
    LastHealthy         time.Time           `json:"last_healthy"`
    CheckCount          int64               `json:"check_count"`
    FailureCount        int64               `json:"failure_count"`
    ResponseTime        time.Duration       `json:"response_time"`
}
```

### Service Metrics Collection

```go
// MetricsCollector provides centralized metrics collection for demo services
type MetricsCollector interface {
    RecordServiceCall(serviceName string, method string, duration time.Duration, success bool)
    RecordCacheOperation(operation string, hit bool, size int64)
    RecordEventProcessing(eventType string, processingTime time.Duration, success bool)
    GetServiceMetrics(ctx context.Context, serviceName string) (*ServiceMetrics, error)
    GetOverallMetrics(ctx context.Context) (*OverallMetrics, error)
    ExportMetrics(ctx context.Context, format string) ([]byte, error)
}

type ServiceMetrics struct {
    ServiceName         string              `json:"service_name"`
    TotalCalls          int64               `json:"total_calls"`
    SuccessfulCalls     int64               `json:"successful_calls"`
    FailedCalls         int64               `json:"failed_calls"`
    AverageResponseTime time.Duration       `json:"average_response_time"`
    MaxResponseTime     time.Duration       `json:"max_response_time"`
    MinResponseTime     time.Duration       `json:"min_response_time"`
    CallsPerSecond      float64             `json:"calls_per_second"`
    ErrorRate           float64             `json:"error_rate"`
    LastCall            *time.Time          `json:"last_call,omitempty"`
}
```

## Service Testing Interfaces

### Mock Service Implementations

```go
// MockDemoService provides test implementation for DemoService
type MockDemoService struct {
    sessions            map[string]*DemoSession
    callLog             []ServiceCall
    errorConfig         map[string]error
    latencyConfig       map[string]time.Duration
}

func (m *MockDemoService) CreateSession(ctx context.Context, req CreateSessionRequest) (*DemoSession, error) {
    m.logCall("CreateSession", req)
    if err := m.errorConfig["CreateSession"]; err != nil {
        return nil, err
    }
    if delay := m.latencyConfig["CreateSession"]; delay > 0 {
        time.Sleep(delay)
    }
    
    session := &DemoSession{
        ID:          generateSessionID(),
        GameID:      req.GameID,
        Status:      StatusCreated,
        CreatedAt:   time.Now(),
        Config:      req.Config,
    }
    
    m.sessions[session.ID] = session
    return session, nil
}

func (m *MockDemoService) ConfigureError(method string, err error) {
    if m.errorConfig == nil {
        m.errorConfig = make(map[string]error)
    }
    m.errorConfig[method] = err
}

func (m *MockDemoService) ConfigureLatency(method string, delay time.Duration) {
    if m.latencyConfig == nil {
        m.latencyConfig = make(map[string]time.Duration)
    }
    m.latencyConfig[method] = delay
}

func (m *MockDemoService) GetCallLog() []ServiceCall {
    return m.callLog
}

type ServiceCall struct {
    Method              string              `json:"method"`
    Args                []interface{}       `json:"args"`
    Timestamp           time.Time           `json:"timestamp"`
    Duration            time.Duration       `json:"duration"`
}
```

## Conclusion

These service interfaces provide comprehensive abstractions for demo mode functionality while maintaining clean separation of concerns, supporting comprehensive testing, and enabling flexible implementation strategies. The interfaces support:

- **Modular Architecture**: Clear service boundaries with well-defined responsibilities
- **Dependency Injection**: Container-based service wiring for testability and flexibility  
- **Health Monitoring**: Comprehensive health checks and metrics collection
- **Event-Driven Design**: Real-time communication and loose coupling
- **Performance Optimization**: Intelligent caching and resource management
- **Testing Support**: Mock implementations and comprehensive test interfaces
- **Observability**: Detailed metrics, logging, and monitoring capabilities

The service interfaces are designed to integrate seamlessly with existing MLB scoreboard architecture while providing robust foundations for demo mode functionality.