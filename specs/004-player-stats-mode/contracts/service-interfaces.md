# Service Interfaces: Player Stats Mode

**Date**: 2025-11-25
**Phase**: 1 - Service Interface Design
**Status**: Phase 1 Contract Design Complete

## Overview

This document defines the service interfaces and dependency injection patterns for Player Stats Mode. Player Stats Mode provides detailed player statistics, performance analytics, and historical data for individual MLB players during games and seasons.

The interfaces provide clear abstractions for player statistics collection, display cycling, and performance analytics while maintaining testability and modularity consistent with the MLB scoreboard project architecture.

## Core Service Interfaces

### Primary Service Interface

```go
// PlayerStatsService defines the main service interface for Player Stats Mode
type PlayerStatsService interface {
    // Core business operations
    GetPlayerStats(ctx context.Context, request PlayerStatsRequest) (PlayerStatsResponse, error)

    // Secondary operations based on user stories
    GetSeasonStats(ctx context.Context, params SeasonStatsParams) (SeasonStatsResult, error)
    GetGameStats(ctx context.Context, params GameStatsParams) (GameStatsResult, error)
    GetAdvancedMetrics(ctx context.Context, params AdvancedMetricsParams) (AdvancedMetricsResult, error)

    // Configuration and lifecycle management
    Configure(ctx context.Context, config PlayerStatsConfig) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error

    // Health and status monitoring
    HealthCheck(ctx context.Context) error
    GetStatus(ctx context.Context) (*PlayerStatsStatus, error)
}
```

### Data Access Interfaces

```go
// PlayerRepository provides data access for Player entities
type PlayerRepository interface {
    // Create operations
    Create(ctx context.Context, entity *Player) (*Player, error)
    CreateBatch(ctx context.Context, entities []*Player) error

    // Read operations
    GetByID(ctx context.Context, id string) (*Player, error)
    GetByFilter(ctx context.Context, filter PlayerFilter) ([]*Player, error)
    List(ctx context.Context, pagination Pagination) (*PlayerListResult, error)

    // Update operations
    Update(ctx context.Context, id string, updates PlayerUpdates) (*Player, error)
    UpdateBatch(ctx context.Context, updates []PlayerBatchUpdate) error

    // Delete operations
    Delete(ctx context.Context, id string) error
    DeleteByFilter(ctx context.Context, filter PlayerFilter) error

    // Query and aggregation
    Count(ctx context.Context, filter PlayerFilter) (int64, error)
    Exists(ctx context.Context, id string) (bool, error)

    // Repository health and maintenance
    HealthCheck(ctx context.Context) error
    Migrate(ctx context.Context) error
}

// StatisticsRepository provides data access for statistical data
type StatisticsRepository interface {
    // Statistics operations
    GetPlayerStats(ctx context.Context, playerID string, season int) (*PlayerStatistics, error)
    GetGameStats(ctx context.Context, playerID, gameID string) (*GameStatistics, error)
    GetAdvancedStats(ctx context.Context, playerID string, params AdvancedStatsFilter) (*AdvancedStatistics, error)

    // Aggregation operations
    GetSeasonTotals(ctx context.Context, playerID string, season int) (*SeasonTotals, error)
    GetCareerStats(ctx context.Context, playerID string) (*CareerStatistics, error)

    // Comparison operations
    ComparePlayerStats(ctx context.Context, playerIDs []string, season int) (*PlayerComparison, error)

    // Repository health
    HealthCheck(ctx context.Context) error
}
```

### External Integration Interfaces

```go
// MLBStatsAPIClient defines external service integration for MLB statistics
type MLBStatsAPIClient interface {
    // Primary external operations
    FetchPlayerStats(ctx context.Context, request MLBStatsRequest) (MLBStatsResponse, error)
    FetchGameStats(ctx context.Context, request GameStatsRequest) (GameStatsResponse, error)
    FetchSeasonStats(ctx context.Context, request SeasonStatsRequest) (SeasonStatsResponse, error)

    // Authentication and session management
    Authenticate(ctx context.Context, credentials APICredentials) (*APIToken, error)
    RefreshToken(ctx context.Context, refreshToken string) (*APIToken, error)

    // Connection management
    Connect(ctx context.Context) error
    Disconnect(ctx context.Context) error
    IsConnected() bool

    // Health and monitoring
    HealthCheck(ctx context.Context) error
    GetConnectionMetrics(ctx context.Context) (*ConnectionMetrics, error)
}
```

### Caching Interface

```go
// PlayerStatsCache provides caching functionality for Player Stats Mode
type PlayerStatsCache interface {
    // Basic cache operations
    Get(ctx context.Context, key string) (interface{}, error)
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    Delete(ctx context.Context, key string) error

    // Player-specific cache operations
    CachePlayerStats(ctx context.Context, playerID string, stats *PlayerStatistics, ttl time.Duration) error
    GetCachedPlayerStats(ctx context.Context, playerID string) (*PlayerStatistics, error)

    // Batch operations
    GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error)
    SetMultiple(ctx context.Context, items map[string]interface{}, ttl time.Duration) error
    DeleteMultiple(ctx context.Context, keys []string) error

    // Cache management
    Clear(ctx context.Context) error
    Exists(ctx context.Context, key string) (bool, error)
    TTL(ctx context.Context, key string) (time.Duration, error)

    // Cache health and statistics
    HealthCheck(ctx context.Context) error
    GetStats(ctx context.Context) (*CacheStats, error)
}
```

### Event Processing Interfaces

```go
// PlayerStatsEventProcessor handles event processing for Player Stats Mode
type PlayerStatsEventProcessor interface {
    // Event publishing
    PublishEvent(ctx context.Context, event *PlayerStatsEvent) error
    PublishBatch(ctx context.Context, events []*PlayerStatsEvent) error

    // Event subscription and handling
    Subscribe(ctx context.Context, eventTypes []string, handler PlayerStatsEventHandler) error
    Unsubscribe(ctx context.Context, subscriptionID string) error

    // Event processing lifecycle
    Start(ctx context.Context) error
    Stop(ctx context.Context) error

    // Event processor health and metrics
    HealthCheck(ctx context.Context) error
    GetProcessingStats(ctx context.Context) (*EventProcessingStats, error)
}

// PlayerStatsEventHandler defines event handling interface
type PlayerStatsEventHandler interface {
    HandleEvent(ctx context.Context, event *PlayerStatsEvent) error
    GetSupportedEventTypes() []string
}
```

## Configuration Management Interfaces

### Configuration Service

```go
// PlayerStatsConfigService manages configuration for Player Stats Mode
type PlayerStatsConfigService interface {
    // Configuration loading and validation
    LoadConfig(ctx context.Context, source ConfigSource) (*PlayerStatsConfig, error)
    ValidateConfig(ctx context.Context, config *PlayerStatsConfig) error

    // Configuration updates and reloading
    UpdateConfig(ctx context.Context, updates ConfigUpdates) error
    ReloadConfig(ctx context.Context) error

    // Configuration watching for changes
    WatchConfig(ctx context.Context, callback ConfigChangeCallback) error
    StopWatching(ctx context.Context) error

    // Configuration querying
    GetConfig(ctx context.Context) (*PlayerStatsConfig, error)
    GetConfigValue(ctx context.Context, key string) (interface{}, error)

    // Configuration health
    HealthCheck(ctx context.Context) error
}

// ConfigChangeCallback defines configuration change callback
type ConfigChangeCallback func(oldConfig, newConfig *PlayerStatsConfig) error
```

## Monitoring and Metrics Interfaces

### Metrics Collection

```go
// PlayerStatsMetricsService collects and reports metrics for Player Stats Mode
type PlayerStatsMetricsService interface {
    // Counter metrics
    IncrementCounter(ctx context.Context, name string, tags map[string]string, value int64)
    DecrementCounter(ctx context.Context, name string, tags map[string]string, value int64)

    // Gauge metrics
    SetGauge(ctx context.Context, name string, tags map[string]string, value float64)

    // Histogram metrics
    RecordHistogram(ctx context.Context, name string, tags map[string]string, value float64)

    // Timer metrics
    StartTimer(ctx context.Context, name string, tags map[string]string) MetricsTimer
    RecordDuration(ctx context.Context, name string, tags map[string]string, duration time.Duration)

    // Custom metrics for Player Stats Mode
    RecordPlayerLookup(ctx context.Context, playerID string, duration time.Duration, success bool)
    RecordStatsDisplay(ctx context.Context, displayType string, playerCount int)

    // Metrics service lifecycle
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    HealthCheck(ctx context.Context) error
}

// MetricsTimer represents a metrics timer
type MetricsTimer interface {
    Stop() time.Duration
}
```

### Logging Interface

```go
// PlayerStatsLogger provides structured logging for Player Stats Mode
type PlayerStatsLogger interface {
    // Standard log levels
    Debug(ctx context.Context, message string, fields map[string]interface{})
    Info(ctx context.Context, message string, fields map[string]interface{})
    Warn(ctx context.Context, message string, fields map[string]interface{})
    Error(ctx context.Context, message string, err error, fields map[string]interface{})

    // Structured logging with correlation
    WithField(key string, value interface{}) PlayerStatsLogger
    WithFields(fields map[string]interface{}) PlayerStatsLogger
    WithError(err error) PlayerStatsLogger
    WithContext(ctx context.Context) PlayerStatsLogger

    // Logger configuration
    SetLevel(level LogLevel)
    GetLevel() LogLevel
}

// LogLevel defines logging levels
type LogLevel string

const (
    LogLevelDebug LogLevel = "debug"
    LogLevelInfo  LogLevel = "info"
    LogLevelWarn  LogLevel = "warn"
    LogLevelError LogLevel = "error"
)
```

## Dependency Injection Container

### Service Container Interface

```go
// PlayerStatsServiceContainer manages service dependencies and lifecycle
type PlayerStatsServiceContainer interface {
    // Service registration
    RegisterSingleton(name string, factory ServiceFactory) error
    RegisterTransient(name string, factory ServiceFactory) error
    RegisterInstance(name string, instance interface{}) error

    // Service resolution
    Resolve(name string) (interface{}, error)
    ResolveAs(name string, target interface{}) error

    // Typed service resolution
    GetPlayerStatsService() (PlayerStatsService, error)
    GetPlayerRepository() (PlayerRepository, error)
    GetMLBStatsAPIClient() (MLBStatsAPIClient, error)

    // Container lifecycle
    Build(ctx context.Context) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error

    // Health and diagnostics
    HealthCheck(ctx context.Context) (map[string]error, error)
    GetRegisteredServices() []string
}

// ServiceFactory defines service factory function signature
type ServiceFactory func(container PlayerStatsServiceContainer) (interface{}, error)
```

### Service Provider Interface

```go
// PlayerStatsServiceProvider configures services in the container
type PlayerStatsServiceProvider interface {
    // Service registration and configuration
    RegisterServices(container PlayerStatsServiceContainer) error

    // Provider metadata
    GetName() string
    GetDependencies() []string
    GetVersion() string

    // Provider lifecycle
    Initialize(ctx context.Context) error
    Shutdown(ctx context.Context) error
}
```

## Service Implementation Patterns

### Context and Cancellation

All service methods accept a `context.Context` parameter to support:

- **Request timeouts and cancellation**: Operations can be cancelled if they exceed time limits or user changes focus
- **Distributed tracing**: Correlation IDs and trace information flow through service calls for debugging
- **Request-scoped values**: Player selection context, display preferences, and session metadata
- **Graceful shutdown**: Services can detect shutdown signals and complete in-flight statistics operations

### Error Handling

Services use structured error types that include:

- **Error codes**: Programmatic error identification for client handling and retry logic
- **Human-readable messages**: User-friendly error descriptions for display
- **Context information**: Player IDs, statistics types, and timing details for debugging
- **Retry guidance**: Information about whether player statistics operations can be safely retried
- **Suggestions**: Actionable recommendations for resolving statistics display errors

### Logging and Observability

Service implementations should include:

- **Structured logging**: JSON-formatted logs with player IDs, statistics types, and correlation IDs
- **Performance metrics**: Statistics lookup timing, display cycling rates, and API response times
- **Health checks**: Standardized health reporting for monitoring player stats functionality
- **Distributed tracing**: Integration with tracing systems for request flow visualization

### Resource Management

Service interfaces support proper resource management:

- **Connection pooling**: Efficient management of MLB API connections and database connections
- **Graceful degradation**: Continued operation when external statistics APIs are unavailable
- **Circuit breaking**: Automatic failure detection and recovery for external statistics services
- **Rate limiting**: Protection against MLB API rate limits and abuse

## Testing Support

### Mock Service Implementations

```go
// MockPlayerStatsService provides test implementation
type MockPlayerStatsService struct {
    GetPlayerStatsFunc    func(ctx context.Context, request PlayerStatsRequest) (PlayerStatsResponse, error)
    GetSeasonStatsFunc    func(ctx context.Context, params SeasonStatsParams) (SeasonStatsResult, error)
    GetGameStatsFunc      func(ctx context.Context, params GameStatsParams) (GameStatsResult, error)
    ConfigureFunc         func(ctx context.Context, config PlayerStatsConfig) error
    HealthCheckFunc       func(ctx context.Context) error
}

// Mock implementation methods
func (m *MockPlayerStatsService) GetPlayerStats(ctx context.Context, request PlayerStatsRequest) (PlayerStatsResponse, error) {
    if m.GetPlayerStatsFunc != nil {
        return m.GetPlayerStatsFunc(ctx, request)
    }
    return PlayerStatsResponse{}, nil
}
```

### Test Utilities

```go
// PlayerStatsTestSuite provides testing utilities for Player Stats Mode
type PlayerStatsTestSuite interface {
    // Service contract testing
    TestServiceContract(service PlayerStatsService) error
    TestRepositoryContract(repo PlayerRepository) error

    // Integration testing
    TestExternalIntegration(client MLBStatsAPIClient) error
    TestEventProcessing(processor PlayerStatsEventProcessor) error

    // Performance testing
    TestServicePerformance(service PlayerStatsService, load LoadParams) (*PerformanceResult, error)
}
```

## Conclusion

These service interfaces provide a comprehensive foundation for Player Stats Mode. The interfaces ensure:

- **Clear separation of concerns** between statistics collection, display management, and external API integration
- **Testability** through dependency injection and interface-based design for reliable testing of player statistics features
- **Modularity** allowing independent development and testing of player statistics, display cycling, and analytics components
- **Extensibility** supporting future enhancements like advanced analytics and player comparisons without breaking changes
- **Observability** through structured logging and metrics integration for monitoring player statistics performance
- **Reliability** through proper error handling and graceful degradation when statistics services are unavailable
- **Performance** through efficient caching of player statistics and optimized display cycling
- **Maintainability** through consistent patterns and clear abstractions for player statistics management

The interfaces follow established Go patterns and integrate seamlessly with the existing MLB scoreboard project architecture while supporting the specific requirements of Player Stats Mode for individual player monitoring and performance analytics.
