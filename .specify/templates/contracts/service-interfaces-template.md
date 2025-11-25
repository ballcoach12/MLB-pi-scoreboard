# Service Interfaces: {{FEATURE_NAME}}

**Date**: {{DATE}}
**Phase**: 1 - Service Interface Design
**Status**: Draft

## Overview

This document defines the service interfaces and dependency injection patterns for {{FEATURE_NAME}}. {{FEATURE_DESCRIPTION}}

## Service Interfaces

### Primary Service Interface

```go
// {{PRIMARY_SERVICE}}Service defines the main service interface for {{FEATURE_NAME}}
type {{PRIMARY_SERVICE}}Service interface {
    // Core business operations
    {{PRIMARY_OPERATION}}(ctx context.Context, request {{REQUEST_TYPE}}) ({{RESPONSE_TYPE}}, error)
    
    // Secondary operations based on user stories
    {{SECONDARY_OPERATION}}(ctx context.Context, params {{PARAMS_TYPE}}) ({{RESULT_TYPE}}, error)
    
    // Configuration and lifecycle management
    Configure(ctx context.Context, config {{CONFIG_TYPE}}) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    
    // Health and status monitoring
    HealthCheck(ctx context.Context) error
    GetStatus(ctx context.Context) (*{{STATUS_TYPE}}, error)
}
```

### Data Access Interfaces

```go
// {{ENTITY_NAME}}Repository provides data access for {{ENTITY_NAME}} entities
type {{ENTITY_NAME}}Repository interface {
    // Create operations
    Create(ctx context.Context, entity *{{ENTITY_NAME}}) (*{{ENTITY_NAME}}, error)
    CreateBatch(ctx context.Context, entities []*{{ENTITY_NAME}}) error
    
    // Read operations
    GetByID(ctx context.Context, id string) (*{{ENTITY_NAME}}, error)
    GetByFilter(ctx context.Context, filter {{FILTER_TYPE}}) ([]*{{ENTITY_NAME}}, error)
    List(ctx context.Context, pagination Pagination) (*{{LIST_RESULT_TYPE}}, error)
    
    // Update operations
    Update(ctx context.Context, id string, updates {{UPDATE_TYPE}}) (*{{ENTITY_NAME}}, error)
    UpdateBatch(ctx context.Context, updates []{{BATCH_UPDATE_TYPE}}) error
    
    // Delete operations
    Delete(ctx context.Context, id string) error
    DeleteByFilter(ctx context.Context, filter {{FILTER_TYPE}}) error
    
    // Query and aggregation
    Count(ctx context.Context, filter {{FILTER_TYPE}}) (int64, error)
    Exists(ctx context.Context, id string) (bool, error)
    
    // Repository health and maintenance
    HealthCheck(ctx context.Context) error
    Migrate(ctx context.Context) error
}
```

### External Integration Interfaces

```go
// {{EXTERNAL_SERVICE}}Client defines external service integration
type {{EXTERNAL_SERVICE}}Client interface {
    // Primary external operations
    {{EXTERNAL_OPERATION}}(ctx context.Context, request {{EXTERNAL_REQUEST}}) ({{EXTERNAL_RESPONSE}}, error)
    
    // Authentication and session management
    Authenticate(ctx context.Context, credentials {{CREDENTIALS_TYPE}}) (*{{TOKEN_TYPE}}, error)
    RefreshToken(ctx context.Context, refreshToken string) (*{{TOKEN_TYPE}}, error)
    
    // Connection management
    Connect(ctx context.Context) error
    Disconnect(ctx context.Context) error
    IsConnected() bool
    
    // Health and monitoring
    HealthCheck(ctx context.Context) error
    GetConnectionMetrics(ctx context.Context) (*{{METRICS_TYPE}}, error)
}
```

### Caching Interface

```go
// {{CACHE_SERVICE}}Cache provides caching functionality for {{FEATURE_NAME}}
type {{CACHE_SERVICE}}Cache interface {
    // Basic cache operations
    Get(ctx context.Context, key string) (interface{}, error)
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
    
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
    GetStats(ctx context.Context) (*{{CACHE_STATS_TYPE}}, error)
}
```

### Event Processing Interfaces

```go
// {{EVENT_PROCESSOR}}EventProcessor handles event processing for {{FEATURE_NAME}}
type {{EVENT_PROCESSOR}}EventProcessor interface {
    // Event publishing
    PublishEvent(ctx context.Context, event *{{EVENT_TYPE}}) error
    PublishBatch(ctx context.Context, events []*{{EVENT_TYPE}}) error
    
    // Event subscription and handling
    Subscribe(ctx context.Context, eventTypes []string, handler {{EVENT_HANDLER_TYPE}}) error
    Unsubscribe(ctx context.Context, subscriptionID string) error
    
    // Event processing lifecycle
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    
    // Event processor health and metrics
    HealthCheck(ctx context.Context) error
    GetProcessingStats(ctx context.Context) (*{{PROCESSING_STATS_TYPE}}, error)
}

// {{EVENT_HANDLER_TYPE}} defines event handling interface
type {{EVENT_HANDLER_TYPE}} interface {
    HandleEvent(ctx context.Context, event *{{EVENT_TYPE}}) error
    GetSupportedEventTypes() []string
}
```

## Data Models

### Entity Models

```go
// {{ENTITY_NAME}} defines the core entity
type {{ENTITY_NAME}} struct {
    ID          string    `json:"id"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
    // Add fields
}
```

### Event Models

```go
// {{EVENT_TYPE}} defines event structure
type {{EVENT_TYPE}} struct {
    ID          string    `json:"id"`
    Type        string    `json:"type"`
    Timestamp   time.Time `json:"timestamp"`
    Data        interface{} `json:"data"`
}
```

## Error Handling

### Service Errors

```go
// {{SERVICE_NAME}}Error defines service-level errors
type {{SERVICE_NAME}}Error struct {
    Code    string
    Message string
    Err     error
}

func (e *{{SERVICE_NAME}}Error) Error() string {
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
```

## Configuration Management Interfaces

### Configuration Service

```go
// {{CONFIG_SERVICE}}ConfigService manages configuration for {{FEATURE_NAME}}
type {{CONFIG_SERVICE}}ConfigService interface {
    // Configuration loading and validation
    LoadConfig(ctx context.Context, source {{CONFIG_SOURCE_TYPE}}) (*{{CONFIG_TYPE}}, error)
    ValidateConfig(ctx context.Context, config *{{CONFIG_TYPE}}) error
    
    // Configuration updates and reloading
    UpdateConfig(ctx context.Context, updates {{CONFIG_UPDATES_TYPE}}) error
    ReloadConfig(ctx context.Context) error
    
    // Configuration watching for changes
    WatchConfig(ctx context.Context, callback {{CONFIG_CHANGE_CALLBACK}}) error
    StopWatching(ctx context.Context) error
    
    // Configuration querying
    GetConfig(ctx context.Context) (*{{CONFIG_TYPE}}, error)
    GetConfigValue(ctx context.Context, key string) (interface{}, error)
    
    // Configuration health
    HealthCheck(ctx context.Context) error
}

// {{CONFIG_CHANGE_CALLBACK}} defines configuration change callback
type {{CONFIG_CHANGE_CALLBACK}} func(oldConfig, newConfig *{{CONFIG_TYPE}}) error
```

## Monitoring and Metrics Interfaces

### Metrics Collection

```go
// {{METRICS_SERVICE}}MetricsService collects and reports metrics for {{FEATURE_NAME}}
type {{METRICS_SERVICE}}MetricsService interface {
    // Counter metrics
    IncrementCounter(ctx context.Context, name string, tags map[string]string, value int64)
    DecrementCounter(ctx context.Context, name string, tags map[string]string, value int64)
    
    // Gauge metrics
    SetGauge(ctx context.Context, name string, tags map[string]string, value float64)
    
    // Histogram metrics
    RecordHistogram(ctx context.Context, name string, tags map[string]string, value float64)
    
    // Timer metrics
    StartTimer(ctx context.Context, name string, tags map[string]string) {{TIMER_TYPE}}
    RecordDuration(ctx context.Context, name string, tags map[string]string, duration time.Duration)
    
    // Custom metrics for {{FEATURE_NAME}}
    {{CUSTOM_METRIC_METHOD_1}}(ctx context.Context, params {{METRIC_PARAMS_1}})
    {{CUSTOM_METRIC_METHOD_2}}(ctx context.Context, params {{METRIC_PARAMS_2}})
    
    // Metrics service lifecycle
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    HealthCheck(ctx context.Context) error
}

// {{TIMER_TYPE}} represents a metrics timer
type {{TIMER_TYPE}} interface {
    Stop() time.Duration
}
```

### Logging Interface

```go
// {{LOGGER_SERVICE}}Logger provides structured logging for {{FEATURE_NAME}}
type {{LOGGER_SERVICE}}Logger interface {
    // Standard log levels
    Debug(ctx context.Context, message string, fields map[string]interface{})
    Info(ctx context.Context, message string, fields map[string]interface{})
    Warn(ctx context.Context, message string, fields map[string]interface{})
    Error(ctx context.Context, message string, err error, fields map[string]interface{})
    
    // Structured logging with correlation
    WithField(key string, value interface{}) {{LOGGER_SERVICE}}Logger
    WithFields(fields map[string]interface{}) {{LOGGER_SERVICE}}Logger
    WithError(err error) {{LOGGER_SERVICE}}Logger
    WithContext(ctx context.Context) {{LOGGER_SERVICE}}Logger
    
    // Logger configuration
    SetLevel(level {{LOG_LEVEL_TYPE}})
    GetLevel() {{LOG_LEVEL_TYPE}}
}

// {{LOG_LEVEL_TYPE}} defines logging levels
type {{LOG_LEVEL_TYPE}} string

const (
    LogLevelDebug {{LOG_LEVEL_TYPE}} = "debug"
    LogLevelInfo  {{LOG_LEVEL_TYPE}} = "info"
    LogLevelWarn  {{LOG_LEVEL_TYPE}} = "warn"
    LogLevelError {{LOG_LEVEL_TYPE}} = "error"
)
```

## Dependency Injection Container

### Service Container Interface

```go
// {{CONTAINER_SERVICE}}ServiceContainer manages service dependencies and lifecycle
type {{CONTAINER_SERVICE}}ServiceContainer interface {
    // Service registration
    RegisterSingleton(name string, factory {{SERVICE_FACTORY}}) error
    RegisterTransient(name string, factory {{SERVICE_FACTORY}}) error
    RegisterInstance(name string, instance interface{}) error
    
    // Service resolution
    Resolve(name string) (interface{}, error)
    ResolveAs(name string, target interface{}) error
    
    // Typed service resolution
    Get{{PRIMARY_SERVICE}}Service() ({{PRIMARY_SERVICE}}Service, error)
    Get{{REPOSITORY_SERVICE}}Repository() ({{ENTITY_NAME}}Repository, error)
    Get{{EXTERNAL_SERVICE}}Client() ({{EXTERNAL_SERVICE}}Client, error)
    
    // Container lifecycle
    Build(ctx context.Context) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    
    // Health and diagnostics
    HealthCheck(ctx context.Context) (map[string]error, error)
    GetRegisteredServices() []string
}

// {{SERVICE_FACTORY}} defines service factory function signature
type {{SERVICE_FACTORY}} func(container {{CONTAINER_SERVICE}}ServiceContainer) (interface{}, error)
```

### Service Provider Interface

```go
// {{SERVICE_PROVIDER}}ServiceProvider configures services in the container
type {{SERVICE_PROVIDER}}ServiceProvider interface {
    // Service registration and configuration
    RegisterServices(container {{CONTAINER_SERVICE}}ServiceContainer) error
    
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

- **Request timeouts and cancellation**: Operations can be cancelled if they exceed time limits
- **Distributed tracing**: Correlation IDs and trace information flow through service calls
- **Request-scoped values**: Authentication, authorization, and request metadata
- **Graceful shutdown**: Services can detect shutdown signals and complete in-flight operations

### Error Handling

Services use structured error types that include:

- **Error codes**: Programmatic error identification for client handling
- **Human-readable messages**: User-friendly error descriptions
- **Context information**: Additional details for debugging and troubleshooting
- **Retry guidance**: Information about whether operations can be safely retried
- **Suggestions**: Actionable recommendations for error resolution

### Logging and Observability

Service implementations should include:

- **Structured logging**: JSON-formatted logs with consistent field names and correlation IDs
- **Performance metrics**: Operation timing, success/failure rates, and resource utilization
- **Health checks**: Standardized health reporting for monitoring and orchestration
- **Distributed tracing**: Integration with tracing systems for request flow visualization

### Resource Management

Service interfaces support proper resource management:

- **Connection pooling**: Efficient management of external connections
- **Graceful degradation**: Continued operation when dependencies are unavailable
- **Circuit breaking**: Automatic failure detection and recovery
- **Rate limiting**: Protection against overload and abuse

## Testing Support

### Mock Service Implementations

```go
// Mock{{PRIMARY_SERVICE}}Service provides test implementation
type Mock{{PRIMARY_SERVICE}}Service struct {
    {{PRIMARY_OPERATION}}Func func(ctx context.Context, request {{REQUEST_TYPE}}) ({{RESPONSE_TYPE}}, error)
    {{SECONDARY_OPERATION}}Func func(ctx context.Context, params {{PARAMS_TYPE}}) ({{RESULT_TYPE}}, error)
    ConfigureFunc func(ctx context.Context, config {{CONFIG_TYPE}}) error
    HealthCheckFunc func(ctx context.Context) error
}

// Mock implementation methods
func (m *Mock{{PRIMARY_SERVICE}}Service) {{PRIMARY_OPERATION}}(ctx context.Context, request {{REQUEST_TYPE}}) ({{RESPONSE_TYPE}}, error) {
    if m.{{PRIMARY_OPERATION}}Func != nil {
        return m.{{PRIMARY_OPERATION}}Func(ctx, request)
    }
    return {{RESPONSE_TYPE}}{}, nil
}
```

### Test Utilities

```go
// {{TEST_UTILITY}}TestSuite provides testing utilities for {{FEATURE_NAME}}
type {{TEST_UTILITY}}TestSuite interface {
    // Service contract testing
    TestServiceContract(service {{PRIMARY_SERVICE}}Service) error
    TestRepositoryContract(repo {{ENTITY_NAME}}Repository) error
    
    // Integration testing
    TestExternalIntegration(client {{EXTERNAL_SERVICE}}Client) error
    TestEventProcessing(processor {{EVENT_PROCESSOR}}EventProcessor) error
    
    // Performance testing
    TestServicePerformance(service {{PRIMARY_SERVICE}}Service, load {{LOAD_PARAMS}}) (*{{PERFORMANCE_RESULT}}, error)
}
```
