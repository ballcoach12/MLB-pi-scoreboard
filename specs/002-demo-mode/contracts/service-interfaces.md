# Demo Mode Service Interfaces

**Feature**: Demo Mode for Historical Game Replay
**Date**: November 2, 2025
**Phase**: 1 - API Contract Design
**Status**: Draft

## Overview

This document defines the internal service interfaces for demo mode functionality. These interfaces establish clean separation of concerns, enable dependency injection, support comprehensive testing, and maintain compatibility with existing MLB scoreboard architecture.

## Service Interfaces

### DemoService - Primary Orchestration

The main service interface that orchestrates demo mode functionality and maintains session state.

```go
package demo

import (
    "context"
    "time"
)

// DemoService is the primary interface for managing demo mode functionality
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
    GetStats(ctx context.Context, key string) (*CacheStats, error)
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
```

## Data Models

### Session Models

```go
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
    SortBy              string              `json:"sort_by"`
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
```

### Game Models

```go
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
```

### Event Models

```go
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
```
