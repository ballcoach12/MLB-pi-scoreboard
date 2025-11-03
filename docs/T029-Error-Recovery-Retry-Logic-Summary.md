# Error Recovery and Retry Logic Documentation

## Overview

The Error Recovery and Retry Logic system (T029) provides comprehensive fault tolerance for MLB LED Scoreboard applications through intelligent retry mechanisms, circuit breaker patterns, and configurable backoff strategies. It ensures reliable operation in the face of network instabilities, API failures, and temporary service outages.

## Architecture

### Core Components

1. **Engine** (`engine.go`) - Central retry coordination and execution engine
2. **Policies** (`policies.go`) - Configurable retry policies and conditions  
3. **Backoff** (`backoff.go`) - Backoff algorithms and circuit breaker implementation
4. **Integration** (`integration.go`) - Helper integrations for HTTP, database, and file operations

### Key Features

- **Multiple Backoff Strategies**: Fixed, linear, exponential, and custom backoff algorithms
- **Circuit Breaker Pattern**: Automatic service failure detection and recovery
- **Configurable Policies**: Service-specific retry configurations with conditions
- **Comprehensive Metrics**: Success rates, failure counts, timing, and circuit breaker status
- **Integration Helpers**: Ready-to-use wrappers for HTTP clients, databases, and file operations
- **MLB API Integration**: Specialized integration for MLB StatsAPI operations

## Retry Engine

### Basic Usage

```go
logger := &SimpleLogger{}
config := retry.DefaultEngineConfig()
engine := retry.NewEngine(config, logger)

// Execute operation with retry
operation := func(ctx context.Context) error {
    // Your operation here
    return someAPICall()
}

result := engine.Execute(ctx, "my-service", operation)
if result.Success {
    fmt.Printf("Succeeded after %d attempts in %v\n", result.Attempts, result.TotalTime)
} else {
    fmt.Printf("Failed after %d attempts: %v\n", result.Attempts, result.LastError)
}
```

### Service-Specific Policies

```go
// Register different policies for different services
engine.RegisterPolicy("mlb-api", retry.APIPolicy())
engine.RegisterPolicy("database", retry.DatabasePolicy())
engine.RegisterPolicy("filesystem", retry.FileSystemPolicy())

// Execute with service-specific policy
result := engine.Execute(ctx, "mlb-api", apiOperation)
```

## Retry Policies

### Predefined Policies

#### Default Policy
```go
policy := retry.DefaultPolicy()
// MaxAttempts: 3
// Backoff: Exponential (1s initial, 30s max, 2.0 multiplier)
// Timeout: 30 seconds per operation
// Conditions: Network, temporary, timeout, server errors
```

#### API Policy  
```go
policy := retry.APIPolicy()
// MaxAttempts: 4
// Backoff: Exponential (2s initial, 60s max, 2.0 multiplier)
// Timeout: 45 seconds per operation
// Conditions: Network, temporary, timeout, server, rate limit errors
```

#### Conservative Policy
```go
policy := retry.ConservativePolicy()
// MaxAttempts: 2
// Backoff: Fixed (5 seconds)
// Timeout: 15 seconds per operation
// Conditions: Network and timeout errors only
```

#### Database Policy
```go
policy := retry.DatabasePolicy()
// MaxAttempts: 3
// Backoff: Linear (2s initial, 20s max)
// Timeout: 30 seconds per operation
// Conditions: Network, temporary, timeout, connection errors
```

### Custom Policy Builder

```go
policy := retry.NewPolicyBuilder().
    WithMaxAttempts(5).
    WithBackoff(retry.ExponentialBackoff(1*time.Second, 60*time.Second, 1.5)).
    WithTimeout(30 * time.Second).
    WithConditions([]retry.RetryCondition{
        retry.IsNetworkError,
        retry.IsServerError,
    }).
    WithJitter(true).
    WithMaxRetryTime(5 * time.Minute).
    Build()

engine.RegisterPolicy("custom-service", policy)
```

## Backoff Strategies

### Fixed Backoff
```go
strategy := retry.FixedBackoff(5 * time.Second)
// Always waits 5 seconds between retries
```

### Linear Backoff
```go
strategy := retry.LinearBackoff(2*time.Second, 20*time.Second)
// Waits 2s, 4s, 6s, 8s, ... up to 20s max
```

### Exponential Backoff
```go
strategy := retry.ExponentialBackoff(1*time.Second, 60*time.Second, 2.0)
// Waits 1s, 2s, 4s, 8s, 16s, ... up to 60s max
```

### Jitter
All backoff strategies support optional jitter (±25% randomization) to prevent thundering herd effects:
```go
strategy := retry.ExponentialBackoff(1*time.Second, 30*time.Second, 2.0)
strategy.Jitter = true
```

## Circuit Breaker

### Automatic Circuit Breaking
The circuit breaker automatically opens after a configurable number of failures:

```go
config := retry.CircuitBreakerConfig{
    FailureThreshold: 5,                // Open after 5 failures
    RecoveryTimeout:  30 * time.Second, // Wait 30s before trying half-open
    HalfOpenMaxCalls: 3,                // Allow 3 calls in half-open state
    SuccessThreshold: 2,                // Need 2 successes to close
}
```

### Circuit States
- **Closed**: Normal operation, all calls allowed
- **Open**: Blocking all calls, returning immediately with error
- **Half-Open**: Testing recovery, limited calls allowed

### Manual Control
```go
// Check circuit breaker status
status := engine.GetCircuitBreakerStatus()
for service, cbStatus := range status {
    fmt.Printf("Service: %s, State: %s, Failures: %d\n", 
        service, cbStatus.State, cbStatus.FailureCount)
}

// Manually reset circuit breaker
engine.ResetCircuitBreaker("failing-service")
```

## Retry Conditions

### Built-in Conditions
```go
// Network-related errors
retry.IsNetworkError(err)     // Connection refused, network unreachable
retry.IsTimeoutError(err)     // Operation timeouts, deadline exceeded
retry.IsTemporaryError(err)   // Temporary failures

// HTTP-specific errors  
retry.IsServerError(err)      // 5xx HTTP status codes
retry.IsRateLimitError(err)   // 429 Too Many Requests
retry.HTTPErrorRetryCondition(err) // Combined HTTP retry logic

// Database errors
retry.IsConnectionError(err)  // Database connection failures

// File system errors
retry.IsPermissionError(err)  // Permission denied, access errors
```

### Custom Conditions
```go
customCondition := func(err error) bool {
    return strings.Contains(err.Error(), "retry this error")
}

policy := retry.NewPolicyBuilder().
    WithConditions([]retry.RetryCondition{customCondition}).
    Build()
```

## Integration Helpers

### HTTP Client Integration

```go
integration := retry.NewIntegration(engine, logger)
client := &http.Client{Timeout: 10 * time.Second}

// Create retry-enabled HTTP client
retryClient := integration.HTTPClientWithRetry("api-service", client, nil)

// Use like normal HTTP client
resp, err := retryClient.Get(ctx, "https://api.example.com/data")
if err != nil {
    log.Printf("Request failed: %v", err)
    return
}
defer resp.Body.Close()
```

### MLB API Integration

```go
mlbAPI := retry.NewMLBAPIIntegration(engine, logger, httpClient)

// Fetch game data with automatic retry
resp, err := mlbAPI.FetchGameData(ctx, "https://statsapi.mlb.com/api/v1/schedule")
if err != nil {
    log.Printf("Failed to fetch game data: %v", err)
    return
}
defer resp.Body.Close()

// Fetch schedule with automatic retry
resp, err = mlbAPI.FetchSchedule(ctx, "https://statsapi.mlb.com/api/v1/schedule")
```

### Database Integration

```go
dbIntegration := retry.NewDatabaseIntegration(engine, logger)

// Execute query with retry
err := dbIntegration.ExecuteQuery(ctx, "user-db", func(ctx context.Context) error {
    return db.QueryContext(ctx, "SELECT * FROM games")
})

// Execute transaction with retry (conservative policy)
err = dbIntegration.ExecuteTransaction(ctx, "user-db", func(ctx context.Context) error {
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Transaction operations...
    
    return tx.Commit()
})
```

### File Operations Integration

```go
fileIntegration := retry.NewFileOperationIntegration(engine, logger)

// Read file with retry
data, err := fileIntegration.ReadFile(ctx, func(ctx context.Context) ([]byte, error) {
    return ioutil.ReadFile("/path/to/config.json")
})

// Write file with retry
err = fileIntegration.WriteFile(ctx, func(ctx context.Context) error {
    return ioutil.WriteFile("/path/to/output.json", data, 0644)
})
```

## Metrics and Monitoring

### Service Metrics
```go
metrics := engine.GetMetrics()
allMetrics := metrics.GetAllMetrics()

for serviceName, serviceMetrics := range allMetrics {
    fmt.Printf("Service: %s\n", serviceName)
    fmt.Printf("  Total Operations: %d\n", serviceMetrics.TotalOperations)
    fmt.Printf("  Success Rate: %.1f%%\n", serviceMetrics.SuccessRate)
    fmt.Printf("  Average Duration: %v\n", serviceMetrics.AverageDuration)
    fmt.Printf("  Average Attempts: %.1f\n", serviceMetrics.AverageAttempts)
}
```

### Circuit Breaker Monitoring
```go
cbStatus := engine.GetCircuitBreakerStatus()
for service, status := range cbStatus {
    fmt.Printf("Service: %s\n", service)
    fmt.Printf("  State: %s\n", status.State)
    fmt.Printf("  Failure Count: %d\n", status.FailureCount)
    if !status.NextRetryTime.IsZero() {
        fmt.Printf("  Next Retry: %v\n", status.NextRetryTime)
    }
}
```

## Configuration

### Engine Configuration
```go
config := retry.EngineConfig{
    DefaultPolicy:           retry.DefaultPolicy(),
    CircuitBreakerEnabled:   true,
    MetricsEnabled:          true,
    MaxConcurrentOperations: 100,
    GlobalTimeout:           5 * time.Minute,
}

engine := retry.NewEngine(config, logger)
```

### MLB Scoreboard Configuration
```go
// Optimize for embedded systems and LED displays
config := retry.DefaultEngineConfig()
config.DefaultPolicy = retry.NewPolicyBuilder().
    WithMaxAttempts(4).  // Allow more retries for critical display updates
    WithBackoff(retry.ExponentialBackoff(2*time.Second, 30*time.Second, 1.5)).
    WithTimeout(20 * time.Second).  // Shorter timeouts for responsive display
    Build()

// Register MLB API specific policy
mlbPolicy := retry.APIPolicy()
mlbPolicy.MaxAttempts = 5  // MLB API can be flaky
mlbPolicy.BackoffStrategy = retry.ExponentialBackoff(3*time.Second, 2*time.Minute, 1.5)

engine.RegisterPolicy("mlb-api", mlbPolicy)
```

## Error Handling

### Retryable Errors
```go
// Create retryable error
retryableErr := retry.NewRetryableError(
    fmt.Errorf("temporary service unavailable"), 
    true,  // is retryable
)

// Create retryable error with custom delay
retryableErr = retry.NewRetryableErrorWithDelay(
    fmt.Errorf("rate limited"), 
    true,
    60 * time.Second,  // retry after 60 seconds
)

// Use in operation
operation := func(ctx context.Context) error {
    if someCondition {
        return retryableErr
    }
    return nil
}
```

### Non-Retryable Errors
```go
// Create non-retryable error
nonRetryableErr := retry.NewRetryableError(
    fmt.Errorf("authentication failed"), 
    false,  // not retryable
)

// Operation will not be retried for this error
```

## Best Practices

### 1. Service-Specific Policies
Configure different retry policies for different types of services:
- **Critical APIs**: Aggressive policy with more retries
- **Database operations**: Conservative policy to avoid overload
- **File operations**: Minimal retries for permission errors

### 2. Circuit Breaker Tuning
Adjust circuit breaker settings based on service characteristics:
- **High-traffic services**: Lower failure threshold
- **Batch operations**: Higher failure threshold
- **Real-time displays**: Shorter recovery timeout

### 3. Monitoring and Alerting
Monitor retry metrics to identify problematic services:
- High failure rates indicate service instability
- High average attempts suggest aggressive retry policies
- Circuit breaker opens indicate sustained failures

### 4. Jitter for Distributed Systems
Enable jitter for systems with multiple instances to prevent thundering herd:
```go
strategy := retry.ExponentialBackoff(1*time.Second, 30*time.Second, 2.0)
strategy.Jitter = true
```

### 5. Timeout Configuration
Set appropriate timeouts:
- **Per-operation timeouts**: Prevent hanging operations
- **Maximum retry time**: Limit total retry duration
- **Global timeouts**: System-wide operation limits

## Testing

### Unit Testing
```go
func TestRetryLogic(t *testing.T) {
    engine := retry.NewEngine(retry.DefaultEngineConfig(), &testLogger{})
    
    attemptCount := 0
    operation := func(ctx context.Context) error {
        attemptCount++
        if attemptCount < 3 {
            return errors.New("temporary failure")
        }
        return nil
    }
    
    result := engine.Execute(context.Background(), "test", operation)
    
    assert.True(t, result.Success)
    assert.Equal(t, 3, result.Attempts)
}
```

### Integration Testing
Test with real services using failure simulation:
```go
// Simulate network failures
func TestNetworkFailureRecovery(t *testing.T) {
    // Use httptest server that fails initially then succeeds
}

// Test circuit breaker behavior
func TestCircuitBreakerIntegration(t *testing.T) {
    // Execute operations that trigger circuit breaker
}
```

## Performance Considerations

### Memory Usage
- Metrics are stored in memory - consider retention policies
- Circuit breaker state is lightweight per service
- Backoff calculation has minimal overhead

### CPU Usage
- Retry operations add minimal CPU overhead
- Jitter calculation uses fast random number generation
- Circuit breaker state changes are atomic operations

### Network Impact
- Exponential backoff reduces network pressure during outages
- Circuit breaker prevents cascading failures
- Jitter distributes retry attempts over time

## Troubleshooting

### Common Issues

1. **Too Many Retries**: Reduce MaxAttempts or implement more selective retry conditions
2. **Circuit Breaker Stuck Open**: Check FailureThreshold and RecoveryTimeout settings
3. **Slow Operations**: Reduce OperationTimeout or implement faster fail conditions
4. **Memory Growth**: Enable metrics retention limits or disable metrics for high-volume services

### Debug Information

Enable debug logging to see retry behavior:
```go
// Engine logs retry attempts and circuit breaker state changes
// Check logs for:
// - "Operation failed for service: X (attempt N/M), retrying in Xs"
// - "Circuit breaker opened due to N failures"
// - "Circuit breaker transitioning to half-open state"
```

## Future Enhancements

Potential improvements:
- Adaptive retry policies based on success rates
- Integration with external monitoring systems (Prometheus)
- Distributed circuit breaker coordination
- Machine learning-based failure prediction
- Custom backoff algorithms with pluggable strategies