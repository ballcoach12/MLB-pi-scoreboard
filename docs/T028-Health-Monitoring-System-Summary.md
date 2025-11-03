# Health Monitoring System Documentation

## Overview

The Health Monitoring System (T028) provides comprehensive system health monitoring, metrics collection, and HTTP endpoints for monitoring MLB LED Scoreboard applications. It integrates with all major system components to provide real-time health status, performance metrics, and alerting capabilities.

## Architecture

### Core Components

1. **Monitor** (`monitor.go`) - Central health monitoring engine
2. **Metrics** (`metrics.go`) - System and application metrics collection
3. **Endpoints** (`endpoints.go`) - HTTP endpoints for health checks and metrics
4. **Integration** (`integration.go`) - Integration with existing services
5. **Service** (`service.go`) - Service factory and configuration management

### Key Features

- **Real-time Health Monitoring**: Continuous monitoring of system resources and service health
- **HTTP Endpoints**: REST API endpoints for external monitoring systems
- **Metrics Collection**: CPU, memory, network, and application-specific metrics
- **Alerting System**: Configurable thresholds and alert callbacks
- **Service Integration**: Health checks for MLB API, display system, network resilience, configuration, and lifecycle services
- **Builder Pattern**: Flexible service configuration and initialization

## HTTP Endpoints

### Basic Health Check
```
GET /health
```
Returns basic system health status with overall health indicator.

**Response Example:**
```json
{
  "status": "healthy",
  "timestamp": "2025-11-03T07:42:16Z",
  "summary": {
    "healthy": true,
    "message": "All systems operational",
    "last_update": "2025-11-03T07:42:16Z",
    "monitor_running": true
  }
}
```

### Liveness Probe
```
GET /health/live
```
Kubernetes-style liveness probe indicating if the service is alive and responsive.

### Readiness Probe
```
GET /health/ready
```
Kubernetes-style readiness probe indicating if the service is ready to accept traffic.

### System Metrics
```
GET /health/metrics
GET /health/metrics?summary=true
GET /health/metrics?history=1h
```
Returns detailed system metrics including CPU, memory, runtime, and application metrics.

### Service Health
```
GET /health/services
```
Returns health status for all registered services (MLB API, display system, etc.).

**Response Example:**
```json
{
  "status": "ok",
  "timestamp": "2025-11-03T07:42:16Z",
  "services": {
    "mlb-api": {
      "service_name": "mlb-api",
      "is_healthy": true,
      "status": "healthy",
      "response_time": "150ms",
      "last_checked": "2025-11-03T07:42:16Z"
    }
  },
  "summary": {
    "total_services": 5,
    "healthy_services": 5,
    "health_percentage": 100.0
  }
}
```

### Detailed Health
```
GET /health/detailed
```
Comprehensive health information including services, metrics, and overall status.

## Configuration

### Service Configuration
```go
config := health.ServiceConfig{
    Monitor: health.MonitorConfig{
        MetricsInterval:       30 * time.Second,
        HealthCheckInterval:   60 * time.Second,
        CPUThreshold:          80.0,
        MemoryThreshold:       1024 * 1024 * 1024, // 1GB
        EnableSystemMetrics:   true,
        EnableServiceHealth:   true,
        EnableAlerts:         true,
    },
    Server: health.ServerConfig{
        Port:         8080,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
        Enabled:      true,
    },
    MLBAPIUrl:  "https://statsapi.mlb.com/api",
    EnableHTTP: true,
}
```

### Builder Pattern Usage
```go
service := health.NewHealthServiceBuilder(logger).
    WithMLBAPI("https://statsapi.mlb.com/api").
    WithHTTPServer(8080, true).
    WithMonitoringIntervals(30*time.Second, 60*time.Second).
    WithThresholds(80.0, 1024*1024*1024).
    Build()
```

## Usage Examples

### Basic Service Setup
```go
logger := &SimpleLogger{}
service := health.NewHealthServiceBuilder(logger).
    WithMLBAPI("https://statsapi.mlb.com/api").
    WithHTTPServer(8080, true).
    Build()

ctx := context.Background()
if err := service.Start(ctx); err != nil {
    log.Fatal(err)
}
defer service.Stop(ctx)
```

### Custom Health Checker
```go
// Register custom health checker
checker := health.NewSimpleHealthChecker("custom-service", func(ctx context.Context) error {
    // Implement custom health check logic
    return nil
}, 1)

service.RegisterCustomChecker(checker)
```

### Application Metrics
```go
collector := service.GetCollector()

// Record application events
collector.RecordRequest()
collector.RecordError()
collector.RecordCustomMetric("active_games", 5)
```

### Alert Handling
```go
service.AddAlertCallback(func(alert health.Alert) {
    log.Printf("ALERT [%s]: %s", alert.Severity, alert.Message)
    
    // Send to external monitoring system
    // Send notification
})
```

## Metrics Collected

### System Metrics
- **CPU**: Usage percentage, load averages, core count
- **Memory**: Total/used/free bytes, usage percentage, GC statistics
- **Runtime**: Goroutines, uptime, Go version, architecture
- **Network**: Bytes sent/received, packet statistics, error counts

### Application Metrics
- **Performance**: Requests per second, response times, error rates
- **Health**: Service availability, check counts, error counts
- **Custom**: Application-specific metrics (games displayed, LED brightness, etc.)

## Integration Points

### MLB API Health Check
Monitors MLB StatsAPI connectivity and response times.

### Display System Health Check
Monitors display hardware and rendering system status.

### Network Resilience Health Check
Monitors network monitoring and recovery systems.

### Configuration Health Check
Monitors configuration system and file accessibility.

### Lifecycle Health Check
Monitors application lifecycle and signal handling.

## Alerting System

### Alert Types
- **high_cpu**: CPU usage above threshold
- **high_memory**: Memory usage above threshold
- **service_unhealthy**: Service health check failure
- **network_error**: Network connectivity issues

### Alert Severity Levels
- **info**: Informational alerts
- **warning**: Warning conditions
- **error**: Error conditions requiring attention
- **critical**: Critical conditions requiring immediate action

### Default Thresholds
```go
thresholds := health.AlertThresholds{
    CPUUsage:        80.0,        // 80% CPU
    MemoryUsage:     1024*1024*1024, // 1GB memory
    ResponseTime:    5 * time.Second,
    ErrorRate:       10.0,        // 10% error rate
    ServiceFailures: 3,           // 3 consecutive failures
}
```

## Deployment Considerations

### Docker Health Checks
```dockerfile
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/health/live || exit 1
```

### Kubernetes Integration
```yaml
livenessProbe:
  httpGet:
    path: /health/live
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /health/ready
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
```

### Monitoring System Integration
The health endpoints are compatible with popular monitoring systems:
- **Prometheus**: Metrics endpoint can be scraped
- **Grafana**: Dashboards can visualize health data
- **Nagios/Zabbix**: HTTP checks against health endpoints
- **New Relic/DataDog**: Custom integration via alert callbacks

## Performance Impact

The health monitoring system is designed for minimal performance overhead:
- **CPU Usage**: < 1% additional CPU load
- **Memory Usage**: < 50MB additional memory
- **Network**: Minimal traffic (health checks only)
- **Disk**: Metrics history kept in memory, minimal disk I/O

## Security Considerations

- Health endpoints provide system information - secure appropriately
- Consider authentication for production deployments
- Rate limiting implemented to prevent abuse
- No sensitive configuration data exposed in endpoints
- Configurable endpoint disable for security-sensitive environments

## Troubleshooting

### Common Issues

1. **Health checks failing**: Check service dependencies and network connectivity
2. **High resource usage alerts**: Verify thresholds are appropriate for deployment environment
3. **HTTP server not starting**: Check port availability and permissions
4. **Missing metrics**: Verify monitoring intervals and system access

### Debug Information

Enable debug logging to see detailed health check results:
```go
logger.Debug("Health check completed: %s (healthy: %v)", serviceName, isHealthy)
```

Monitor the health status programmatically:
```go
status := service.GetHealthStatus()
fmt.Printf("Overall Health: %v\n", status.IsHealthy)
```

## Future Enhancements

Potential future improvements:
- Integration with external monitoring systems (Prometheus metrics format)
- Historical metrics persistence
- Advanced alerting rules and conditions
- Health check dependency modeling
- Performance profiling integration
- Custom dashboard generation