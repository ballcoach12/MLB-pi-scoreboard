# Service Interfaces: Off-Season Mode

**Date**: 2025-11-24
**Phase**: 1 - Service Interface Design
**Status**: Phase 1 Contract Design Complete

## Overview

This document defines the service interfaces and dependency injection patterns for Off-Season Mode. Off-Season Mode provides engaging content during MLB off-season periods, including team standings, news feeds, historical data, and countdown timers to season start.

The interfaces provide clear abstractions for off-season content management, data aggregation, and display coordination while maintaining testability and modularity consistent with the MLB scoreboard project architecture.

## Core Service Interfaces

### Primary Service Interface

```go
// OffSeasonService defines the main service interface for Off-Season Mode
type OffSeasonService interface {
    // Core business operations
    GetCurrentContent(ctx context.Context, request ContentRequest) (ContentResponse, error)

    // Secondary operations based on user stories
    GetStandingsDisplay(ctx context.Context, params StandingsParams) (StandingsDisplay, error)
    GetNewsDisplay(ctx context.Context, params NewsParams) (NewsDisplay, error)
    GetCountdownDisplay(ctx context.Context, params CountdownParams) (CountdownDisplay, error)

    // Configuration and lifecycle management
    Configure(ctx context.Context, config OffSeasonConfig) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error

    // Health and status monitoring
    HealthCheck(ctx context.Context) error
    GetStatus(ctx context.Context) (*OffSeasonStatus, error)
}

// ContentRequest defines parameters for content retrieval
type ContentRequest struct {
    ContentType   string    `json:"content_type"` // "standings", "news", "countdown", "auto"
    TeamFilter    []string  `json:"team_filter,omitempty"`
    DateRange     DateRange `json:"date_range,omitempty"`
    Preferences   UserPrefs `json:"preferences,omitempty"`
}

// ContentResponse provides unified content response
type ContentResponse struct {
    Type        string         `json:"type"`
    Data        interface{}    `json:"data"`
    Metadata    ContentMeta    `json:"metadata"`
    NextUpdate  time.Time      `json:"next_update"`
    CacheExpiry time.Time      `json:"cache_expiry"`
}
```

### Data Access Interfaces

```go
// StandingsRepository provides data access for team standings
type StandingsRepository interface {
    // Create operations
    Create(ctx context.Context, standings *TeamStanding) (*TeamStanding, error)
    CreateBatch(ctx context.Context, standings []*TeamStanding) error

    // Read operations
    GetByTeamID(ctx context.Context, teamID string) (*TeamStanding, error)
    GetBySeason(ctx context.Context, season int) ([]*TeamStanding, error)
    GetByDivision(ctx context.Context, division string, season int) ([]*TeamStanding, error)
    GetByLeague(ctx context.Context, league string, season int) ([]*TeamStanding, error)
    List(ctx context.Context, pagination Pagination) (*StandingsListResult, error)

    // Update operations
    Update(ctx context.Context, standings *TeamStanding) (*TeamStanding, error)
    UpdateBatch(ctx context.Context, standings []*TeamStanding) error

    // Delete operations
    DeleteBySeason(ctx context.Context, season int) error

    // Cache management
    InvalidateCache(ctx context.Context, keys ...string) error
    GetCacheStats(ctx context.Context) (*CacheStats, error)
}

// NewsRepository provides data access for news articles
type NewsRepository interface {
    // Create operations
    Create(ctx context.Context, article *NewsArticle) (*NewsArticle, error)
    CreateBatch(ctx context.Context, articles []*NewsArticle) error

    // Read operations
    GetByID(ctx context.Context, id string) (*NewsArticle, error)
    GetByTeam(ctx context.Context, teamID string, limit int) ([]*NewsArticle, error)
    GetByCategory(ctx context.Context, category string, limit int) ([]*NewsArticle, error)
    GetRecent(ctx context.Context, limit int) ([]*NewsArticle, error)
    List(ctx context.Context, filter NewsFilter, pagination Pagination) (*NewsListResult, error)

    // Update operations
    Update(ctx context.Context, article *NewsArticle) (*NewsArticle, error)
    MarkAsRead(ctx context.Context, articleID string, userID string) error

    // Delete operations
    DeleteOld(ctx context.Context, olderThan time.Time) error
    Delete(ctx context.Context, id string) error

    // Search operations
    Search(ctx context.Context, query string, filters NewsFilter) ([]*NewsArticle, error)
}

// ScheduleRepository provides data access for season schedule events
type ScheduleRepository interface {
    // Create operations
    Create(ctx context.Context, event *ScheduleEvent) (*ScheduleEvent, error)
    CreateBatch(ctx context.Context, events []*ScheduleEvent) error

    // Read operations
    GetByID(ctx context.Context, id string) (*ScheduleEvent, error)
    GetUpcoming(ctx context.Context, limit int) ([]*ScheduleEvent, error)
    GetByDateRange(ctx context.Context, start, end time.Time) ([]*ScheduleEvent, error)
    GetByType(ctx context.Context, eventType string) ([]*ScheduleEvent, error)
    GetSeasonStart(ctx context.Context, season int) (*ScheduleEvent, error)

    // Update operations
    Update(ctx context.Context, event *ScheduleEvent) (*ScheduleEvent, error)

    // Delete operations
    DeleteBySeason(ctx context.Context, season int) error
}
```

### Business Logic Services

```go
// StandingsService handles team standings logic
type StandingsService interface {
    // Core standings operations
    GetCurrentStandings(ctx context.Context, division string) ([]*TeamStanding, error)
    GetStandingsByLeague(ctx context.Context, league string) ([]*TeamStanding, error)
    RefreshStandings(ctx context.Context, season int) error

    // Display formatting
    FormatForDisplay(ctx context.Context, standings []*TeamStanding, config DisplayConfig) (*StandingsDisplay, error)

    // Analytics and comparisons
    CompareSeasons(ctx context.Context, team string, seasons []int) (*SeasonComparison, error)
    GetTrends(ctx context.Context, teamID string, days int) (*StandingsTrends, error)

    // Configuration
    SetRefreshInterval(ctx context.Context, interval time.Duration) error
    GetLastUpdate(ctx context.Context) (time.Time, error)

    // Health monitoring
    HealthCheck(ctx context.Context) error
}

// NewsService handles news aggregation and filtering
type NewsService interface {
    // Core news operations
    GetLatestNews(ctx context.Context, limit int) ([]*NewsArticle, error)
    GetTeamNews(ctx context.Context, teamIDs []string, limit int) ([]*NewsArticle, error)
    RefreshNews(ctx context.Context) error

    // Content filtering and personalization
    FilterByPreferences(ctx context.Context, articles []*NewsArticle, prefs UserPrefs) ([]*NewsArticle, error)
    FilterByRelevance(ctx context.Context, articles []*NewsArticle) ([]*NewsArticle, error)

    // Display formatting
    FormatForDisplay(ctx context.Context, articles []*NewsArticle, config DisplayConfig) (*NewsDisplay, error)
    FormatForScroll(ctx context.Context, articles []*NewsArticle) (*ScrollingNews, error)

    // Analytics
    GetPopularTopics(ctx context.Context, days int) ([]string, error)
    TrackViewCount(ctx context.Context, articleID string) error

    // Health monitoring
    HealthCheck(ctx context.Context) error
}

// CountdownService handles season countdown functionality
type CountdownService interface {
    // Core countdown operations
    GetSeasonCountdown(ctx context.Context, season int) (*CountdownData, error)
    GetSpringTrainingCountdown(ctx context.Context, season int) (*CountdownData, error)
    GetPlayoffCountdown(ctx context.Context, season int) (*CountdownData, error)

    // Display formatting
    FormatCountdown(ctx context.Context, countdown *CountdownData, format string) (*CountdownDisplay, error)

    // Event notifications
    RegisterCountdownEvent(ctx context.Context, event CountdownEvent, callback func()) error
    UnregisterCountdownEvent(ctx context.Context, eventID string) error

    // Configuration
    SetCountdownTargets(ctx context.Context, targets []CountdownTarget) error
    GetActiveCountdowns(ctx context.Context) ([]*CountdownData, error)

    // Health monitoring
    HealthCheck(ctx context.Context) error
}
```

### Integration Services

```go
// ContentAggregatorService combines multiple content sources
type ContentAggregatorService interface {
    // Content aggregation
    AggregateContent(ctx context.Context, request AggregationRequest) (*AggregatedContent, error)
    GetContentMix(ctx context.Context, preferences UserPrefs) (*ContentMix, error)

    // Content rotation
    StartContentRotation(ctx context.Context, config RotationConfig) error
    StopContentRotation(ctx context.Context) error
    GetNextContent(ctx context.Context) (*ContentResponse, error)

    // Priority management
    SetContentPriority(ctx context.Context, priorities ContentPriorities) error

    // Health monitoring
    HealthCheck(ctx context.Context) error
}

// DisplayCoordinatorService manages display transitions
type DisplayCoordinatorService interface {
    // Display coordination
    CoordinateDisplay(ctx context.Context, content *ContentResponse) error
    ScheduleContentChange(ctx context.Context, schedule ContentSchedule) error

    // Transition management
    BeginTransition(ctx context.Context, from, to string) error
    CompleteTransition(ctx context.Context, transitionID string) error

    // Display state
    GetCurrentDisplay(ctx context.Context) (*DisplayState, error)
    SetDisplayMode(ctx context.Context, mode string) error

    // Configuration
    Configure(ctx context.Context, config DisplayCoordinatorConfig) error

    // Health monitoring
    HealthCheck(ctx context.Context) error
}

// CacheService provides caching for off-season data
type CacheService interface {
    // Basic cache operations
    Get(ctx context.Context, key string) (interface{}, error)
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
    Clear(ctx context.Context) error

    // Batch operations
    GetMulti(ctx context.Context, keys []string) (map[string]interface{}, error)
    SetMulti(ctx context.Context, items map[string]interface{}, ttl time.Duration) error
    DeleteMulti(ctx context.Context, keys []string) error

    // Advanced operations
    GetOrCompute(ctx context.Context, key string, compute func() (interface{}, error), ttl time.Duration) (interface{}, error)
    Exists(ctx context.Context, key string) (bool, error)

    // Cache management
    GetStats(ctx context.Context) (*CacheStats, error)
    Evict(ctx context.Context, pattern string) error

    // Health monitoring
    HealthCheck(ctx context.Context) error
}
```

## Service Dependencies and Injection

### Dependency Container

```go
// OffSeasonContainer defines the dependency injection container
type OffSeasonContainer struct {
    // Core services
    OffSeasonService         OffSeasonService
    StandingsService         StandingsService
    NewsService              NewsService
    CountdownService         CountdownService

    // Integration services
    ContentAggregatorService ContentAggregatorService
    DisplayCoordinatorService DisplayCoordinatorService
    CacheService             CacheService

    // Repositories
    StandingsRepository      StandingsRepository
    NewsRepository           NewsRepository
    ScheduleRepository       ScheduleRepository

    // External clients
    OffSeasonClient         OffSeasonClient

    // Configuration
    Config                  *OffSeasonConfig
    Logger                  Logger
}

// ContainerBuilder builds the dependency injection container
type ContainerBuilder interface {
    BuildContainer(ctx context.Context, config *OffSeasonConfig) (*OffSeasonContainer, error)
    BuildTestContainer(ctx context.Context, mocks map[string]interface{}) (*OffSeasonContainer, error)
}
```

### Service Factory

```go
// OffSeasonServiceFactory creates service instances
type OffSeasonServiceFactory interface {
    CreateOffSeasonService(ctx context.Context, deps ServiceDependencies) (OffSeasonService, error)
    CreateStandingsService(ctx context.Context, deps ServiceDependencies) (StandingsService, error)
    CreateNewsService(ctx context.Context, deps ServiceDependencies) (NewsService, error)
    CreateCountdownService(ctx context.Context, deps ServiceDependencies) (CountdownService, error)

    // Utility methods
    ValidateDependencies(deps ServiceDependencies) error
    GetRequiredDependencies() []string
}

// ServiceDependencies defines required dependencies
type ServiceDependencies struct {
    Repositories map[string]interface{}
    Clients      map[string]interface{}
    Config       *OffSeasonConfig
    Logger       Logger
    Cache        CacheService
}
```

## Configuration Management

### Configuration Services

```go
// ConfigService manages off-season configuration
type ConfigService interface {
    // Configuration retrieval
    GetConfig(ctx context.Context) (*OffSeasonConfig, error)
    GetSection(ctx context.Context, section string) (interface{}, error)

    // Configuration updates
    UpdateConfig(ctx context.Context, config *OffSeasonConfig) error
    UpdateSection(ctx context.Context, section string, value interface{}) error

    // Configuration validation
    ValidateConfig(ctx context.Context, config *OffSeasonConfig) error

    // Configuration watching
    WatchConfig(ctx context.Context, callback func(*OffSeasonConfig)) error
    StopWatching(ctx context.Context) error

    // Default configurations
    GetDefaults(ctx context.Context) (*OffSeasonConfig, error)
    ResetToDefaults(ctx context.Context) error

    // Health monitoring
    HealthCheck(ctx context.Context) error
}

// FeatureFlagService manages feature flags
type FeatureFlagService interface {
    // Flag operations
    IsEnabled(ctx context.Context, flag string) (bool, error)
    GetFlags(ctx context.Context) (map[string]bool, error)
    SetFlag(ctx context.Context, flag string, enabled bool) error

    // Flag groups
    GetFlagGroup(ctx context.Context, group string) (map[string]bool, error)
    EnableGroup(ctx context.Context, group string) error
    DisableGroup(ctx context.Context, group string) error

    // Health monitoring
    HealthCheck(ctx context.Context) error
}
```

## Event System

### Event Publishing and Subscription

```go
// EventService handles off-season events
type EventService interface {
    // Event publishing
    PublishEvent(ctx context.Context, event Event) error
    PublishBatch(ctx context.Context, events []Event) error

    // Event subscription
    Subscribe(ctx context.Context, eventType string, handler EventHandler) (SubscriptionID, error)
    SubscribeToPattern(ctx context.Context, pattern string, handler EventHandler) (SubscriptionID, error)
    Unsubscribe(ctx context.Context, subscriptionID SubscriptionID) error

    // Event history
    GetEventHistory(ctx context.Context, filter EventFilter) ([]Event, error)

    // Health monitoring
    HealthCheck(ctx context.Context) error
}

// Off-season specific events
type OffSeasonEvent struct {
    Type      string                 `json:"type"`
    Data      map[string]interface{} `json:"data"`
    Timestamp time.Time              `json:"timestamp"`
    Source    string                 `json:"source"`
}

// Event types
const (
    EventStandingsUpdated   = "standings.updated"
    EventNewsReceived      = "news.received"
    EventCountdownTicked   = "countdown.ticked"
    EventSeasonStarting    = "season.starting"
    EventContentRotated    = "content.rotated"
    EventDisplayChanged    = "display.changed"
)
```

## Testing and Mocking

### Mock Implementations

```go
// MockOffSeasonService for testing
type MockOffSeasonService struct {
    ContentData     map[string]ContentResponse
    StatusData      *OffSeasonStatus
    HealthCheckFunc func(context.Context) error
    ConfigFunc      func(context.Context, OffSeasonConfig) error
}

func (m *MockOffSeasonService) GetCurrentContent(ctx context.Context, req ContentRequest) (ContentResponse, error) {
    if data, exists := m.ContentData[req.ContentType]; exists {
        return data, nil
    }
    return ContentResponse{}, fmt.Errorf("content type not found: %s", req.ContentType)
}

func (m *MockOffSeasonService) HealthCheck(ctx context.Context) error {
    if m.HealthCheckFunc != nil {
        return m.HealthCheckFunc(ctx)
    }
    return nil
}

func (m *MockOffSeasonService) GetStatus(ctx context.Context) (*OffSeasonStatus, error) {
    return m.StatusData, nil
}

// Implement other interface methods...

// MockStandingsRepository for testing
type MockStandingsRepository struct {
    StandingsData map[string][]*TeamStanding
    ErrorMode     bool
}

func (m *MockStandingsRepository) GetBySeason(ctx context.Context, season int) ([]*TeamStanding, error) {
    if m.ErrorMode {
        return nil, fmt.Errorf("mock repository error")
    }
    return m.StandingsData[fmt.Sprintf("%d", season)], nil
}

// Implement other repository methods...
```

### Contract Testing

```go
// OffSeasonServiceContractTest validates service contract compliance
type OffSeasonServiceContractTest struct {
    Service OffSeasonService
}

func (t *OffSeasonServiceContractTest) TestContentRetrievalContract(ctx context.Context) error {
    req := ContentRequest{ContentType: "standings"}
    resp, err := t.Service.GetCurrentContent(ctx, req)
    if err != nil {
        return fmt.Errorf("content retrieval contract failed: %w", err)
    }

    if resp.Type != req.ContentType {
        return fmt.Errorf("content type mismatch: expected %s, got %s", req.ContentType, resp.Type)
    }

    if resp.NextUpdate.IsZero() {
        return fmt.Errorf("next update time must be set")
    }

    return nil
}

func (t *OffSeasonServiceContractTest) TestHealthCheckContract(ctx context.Context) error {
    err := t.Service.HealthCheck(ctx)
    if err != nil {
        return fmt.Errorf("health check contract failed: %w", err)
    }
    return nil
}
```

## Performance and Monitoring

### Performance Monitoring

```go
// MetricsService tracks off-season performance
type MetricsService interface {
    // Service metrics
    RecordServiceCall(ctx context.Context, service string, operation string, duration time.Duration) error
    RecordError(ctx context.Context, service string, operation string, err error) error
    RecordCacheHit(ctx context.Context, key string) error
    RecordCacheMiss(ctx context.Context, key string) error

    // Business metrics
    RecordContentView(ctx context.Context, contentType string, duration time.Duration) error
    RecordUserInteraction(ctx context.Context, interaction string) error

    // System metrics
    GetSystemMetrics(ctx context.Context) (*SystemMetrics, error)
    GetServiceMetrics(ctx context.Context, service string) (*ServiceMetrics, error)

    // Health monitoring
    HealthCheck(ctx context.Context) error
}

// AlertingService handles system alerts
type AlertingService interface {
    // Alert operations
    SendAlert(ctx context.Context, alert Alert) error
    GetActiveAlerts(ctx context.Context) ([]Alert, error)
    AcknowledgeAlert(ctx context.Context, alertID string) error

    // Alert configuration
    RegisterAlertRule(ctx context.Context, rule AlertRule) error
    UpdateAlertRule(ctx context.Context, ruleID string, rule AlertRule) error
    DeleteAlertRule(ctx context.Context, ruleID string) error

    // Health monitoring
    HealthCheck(ctx context.Context) error
}
```

---

*Generated by MLB Scoreboard Contract System*
*Version: 1.0.0*
*Last Updated: 2025-11-24*
