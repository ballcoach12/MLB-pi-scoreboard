package health

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Monitor provides system health monitoring capabilities
type Monitor struct {
	mu         sync.RWMutex
	metrics    *SystemMetrics
	config     MonitorConfig
	logger     Logger
	ctx        context.Context
	cancel     context.CancelFunc
	isRunning  bool
	lastUpdate time.Time

	// Service health checkers
	healthCheckers map[string]HealthChecker

	// Alert thresholds
	alertThresholds AlertThresholds
	alertCallbacks  []AlertCallback
}

// MonitorConfig configures the health monitoring system
type MonitorConfig struct {
	// Collection intervals
	MetricsInterval     time.Duration `json:"metrics_interval"`      // How often to collect metrics
	HealthCheckInterval time.Duration `json:"health_check_interval"` // How often to check service health

	// Retention settings
	MetricsRetention time.Duration `json:"metrics_retention"` // How long to keep historical metrics
	MaxHistorySize   int           `json:"max_history_size"`  // Maximum number of historical entries

	// Performance monitoring
	CPUThreshold          float64       `json:"cpu_threshold"`           // CPU usage alert threshold (%)
	MemoryThreshold       int64         `json:"memory_threshold"`        // Memory usage alert threshold (bytes)
	ResponseTimeThreshold time.Duration `json:"response_time_threshold"` // Response time alert threshold

	// Feature flags
	EnableSystemMetrics bool `json:"enable_system_metrics"` // Enable system resource monitoring
	EnableServiceHealth bool `json:"enable_service_health"` // Enable service health checks
	EnableAlerts        bool `json:"enable_alerts"`         // Enable alerting system
}

// Logger interface for health monitoring
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// HealthChecker interface for service health checks
type HealthChecker interface {
	Name() string
	Check(ctx context.Context) HealthStatus
	Priority() int
}

// HealthStatus represents the health status of a component
type HealthStatus struct {
	ServiceName  string                 `json:"service_name"`
	IsHealthy    bool                   `json:"is_healthy"`
	Status       string                 `json:"status"` // "healthy", "degraded", "unhealthy"
	Message      string                 `json:"message,omitempty"`
	ResponseTime time.Duration          `json:"response_time"`
	LastChecked  time.Time              `json:"last_checked"`
	CheckCount   int64                  `json:"check_count"`
	ErrorCount   int64                  `json:"error_count"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// AlertThresholds defines thresholds for different alert types
type AlertThresholds struct {
	CPUUsage        float64       `json:"cpu_usage"`
	MemoryUsage     int64         `json:"memory_usage"`
	ResponseTime    time.Duration `json:"response_time"`
	ErrorRate       float64       `json:"error_rate"`
	ServiceFailures int           `json:"service_failures"`
}

// AlertCallback is called when an alert condition is detected
type AlertCallback func(alert Alert)

// Alert represents a system alert
type Alert struct {
	Type        string                 `json:"type"`
	Severity    string                 `json:"severity"` // "info", "warning", "error", "critical"
	Message     string                 `json:"message"`
	ServiceName string                 `json:"service_name,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// NewMonitor creates a new health monitor
func NewMonitor(config MonitorConfig, logger Logger) *Monitor {
	return &Monitor{
		config:          config,
		logger:          logger,
		metrics:         NewSystemMetrics(),
		healthCheckers:  make(map[string]HealthChecker),
		alertCallbacks:  make([]AlertCallback, 0),
		alertThresholds: DefaultAlertThresholds(),
		lastUpdate:      time.Now(),
	}
}

// Start begins health monitoring
func (hm *Monitor) Start(ctx context.Context) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	if hm.isRunning {
		return fmt.Errorf("health monitor already running")
	}

	hm.ctx, hm.cancel = context.WithCancel(ctx)
	hm.isRunning = true

	// Start monitoring goroutines
	if hm.config.EnableSystemMetrics {
		go hm.systemMetricsLoop()
	}

	if hm.config.EnableServiceHealth {
		go hm.healthCheckLoop()
	}

	hm.logger.Info("Health monitor started")
	return nil
}

// Stop stops health monitoring
func (hm *Monitor) Stop() error {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	if !hm.isRunning {
		return nil
	}

	hm.cancel()
	hm.isRunning = false

	hm.logger.Info("Health monitor stopped")
	return nil
}

// RegisterHealthChecker adds a service health checker
func (hm *Monitor) RegisterHealthChecker(checker HealthChecker) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.healthCheckers[checker.Name()] = checker
	hm.logger.Info("Registered health checker: %s", checker.Name())
}

// UnregisterHealthChecker removes a service health checker
func (hm *Monitor) UnregisterHealthChecker(name string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	delete(hm.healthCheckers, name)
	hm.logger.Info("Unregistered health checker: %s", name)
}

// GetSystemMetrics returns current system metrics
func (hm *Monitor) GetSystemMetrics() *SystemMetrics {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	return hm.metrics.Clone()
}

// GetHealthStatus returns health status for all registered services
func (hm *Monitor) GetHealthStatus() map[string]HealthStatus {
	hm.mu.RLock()
	checkers := make(map[string]HealthChecker)
	for name, checker := range hm.healthCheckers {
		checkers[name] = checker
	}
	hm.mu.RUnlock()

	status := make(map[string]HealthStatus)
	for name, checker := range checkers {
		ctx, cancel := context.WithTimeout(hm.ctx, 5*time.Second)
		status[name] = checker.Check(ctx)
		cancel()
	}

	return status
}

// GetOverallHealth returns overall system health
func (hm *Monitor) GetOverallHealth() HealthStatus {
	systemMetrics := hm.GetSystemMetrics()
	serviceStatuses := hm.GetHealthStatus()

	overallHealthy := true
	var issues []string

	// Check system metrics
	if systemMetrics.CPU.Usage > hm.alertThresholds.CPUUsage {
		overallHealthy = false
		issues = append(issues, fmt.Sprintf("High CPU usage: %.1f%%", systemMetrics.CPU.Usage))
	}

	if systemMetrics.Memory.UsedBytes > hm.alertThresholds.MemoryUsage {
		overallHealthy = false
		issues = append(issues, fmt.Sprintf("High memory usage: %d bytes", systemMetrics.Memory.UsedBytes))
	}

	// Check service health
	for _, status := range serviceStatuses {
		if !status.IsHealthy {
			overallHealthy = false
			issues = append(issues, fmt.Sprintf("Service unhealthy: %s", status.ServiceName))
		}
	}

	var message string
	var statusStr string
	if overallHealthy {
		statusStr = "healthy"
		message = "All systems operational"
	} else {
		statusStr = "unhealthy"
		message = fmt.Sprintf("Issues detected: %v", issues)
	}

	return HealthStatus{
		ServiceName:  "system",
		IsHealthy:    overallHealthy,
		Status:       statusStr,
		Message:      message,
		ResponseTime: 0, // Calculated elsewhere
		LastChecked:  time.Now(),
		Metadata: map[string]interface{}{
			"service_count": len(serviceStatuses),
			"issues":        issues,
		},
	}
}

// systemMetricsLoop collects system metrics periodically
func (hm *Monitor) systemMetricsLoop() {
	ticker := time.NewTicker(hm.config.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-hm.ctx.Done():
			return
		case <-ticker.C:
			hm.collectSystemMetrics()
		}
	}
}

// healthCheckLoop performs service health checks periodically
func (hm *Monitor) healthCheckLoop() {
	ticker := time.NewTicker(hm.config.HealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-hm.ctx.Done():
			return
		case <-ticker.C:
			hm.performHealthChecks()
		}
	}
}

// collectSystemMetrics gathers current system metrics
func (hm *Monitor) collectSystemMetrics() {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	// Collect runtime metrics
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	hm.metrics.UpdateMemoryStats(memStats)
	hm.metrics.UpdateCPUStats() // This would need platform-specific implementation
	hm.metrics.UpdateRuntimeStats()
	hm.metrics.Timestamp = time.Now()

	hm.lastUpdate = time.Now()

	// Check for alerts
	if hm.config.EnableAlerts {
		hm.checkMetricAlerts()
	}
}

// performHealthChecks runs all registered health checkers
func (hm *Monitor) performHealthChecks() {
	hm.mu.RLock()
	checkers := make([]HealthChecker, 0, len(hm.healthCheckers))
	for _, checker := range hm.healthCheckers {
		checkers = append(checkers, checker)
	}
	hm.mu.RUnlock()

	for _, checker := range checkers {
		ctx, cancel := context.WithTimeout(hm.ctx, 10*time.Second)
		status := checker.Check(ctx)
		cancel()

		hm.logger.Debug("Health check completed: %s (healthy: %v)", status.ServiceName, status.IsHealthy)

		// Check for alerts
		if hm.config.EnableAlerts && !status.IsHealthy {
			hm.sendAlert(Alert{
				Type:        "service_unhealthy",
				Severity:    "warning",
				Message:     fmt.Sprintf("Service %s is unhealthy: %s", status.ServiceName, status.Message),
				ServiceName: status.ServiceName,
				Timestamp:   time.Now(),
				Metadata: map[string]interface{}{
					"response_time": status.ResponseTime,
					"error_count":   status.ErrorCount,
				},
			})
		}
	}
}

// checkMetricAlerts checks system metrics against alert thresholds
func (hm *Monitor) checkMetricAlerts() {
	metrics := hm.metrics

	// CPU alert
	if metrics.CPU.Usage > hm.alertThresholds.CPUUsage {
		hm.sendAlert(Alert{
			Type:      "high_cpu",
			Severity:  "warning",
			Message:   fmt.Sprintf("High CPU usage detected: %.1f%%", metrics.CPU.Usage),
			Timestamp: time.Now(),
			Metadata: map[string]interface{}{
				"cpu_usage": metrics.CPU.Usage,
				"threshold": hm.alertThresholds.CPUUsage,
			},
		})
	}

	// Memory alert
	if metrics.Memory.UsedBytes > hm.alertThresholds.MemoryUsage {
		hm.sendAlert(Alert{
			Type:      "high_memory",
			Severity:  "warning",
			Message:   fmt.Sprintf("High memory usage detected: %d bytes", metrics.Memory.UsedBytes),
			Timestamp: time.Now(),
			Metadata: map[string]interface{}{
				"memory_used": metrics.Memory.UsedBytes,
				"threshold":   hm.alertThresholds.MemoryUsage,
			},
		})
	}
}

// sendAlert sends an alert to all registered callbacks
func (hm *Monitor) sendAlert(alert Alert) {
	hm.logger.Warn("Alert: %s - %s", alert.Type, alert.Message)

	for _, callback := range hm.alertCallbacks {
		go func(cb AlertCallback) {
			defer func() {
				if r := recover(); r != nil {
					hm.logger.Error("Alert callback panicked: %v", r)
				}
			}()
			cb(alert)
		}(callback)
	}
}

// AddAlertCallback registers an alert callback
func (hm *Monitor) AddAlertCallback(callback AlertCallback) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.alertCallbacks = append(hm.alertCallbacks, callback)
}

// SetAlertThresholds updates alert thresholds
func (hm *Monitor) SetAlertThresholds(thresholds AlertThresholds) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.alertThresholds = thresholds
	hm.logger.Info("Alert thresholds updated")
}

// IsRunning returns whether the monitor is running
func (hm *Monitor) IsRunning() bool {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	return hm.isRunning
}

// GetLastUpdate returns the timestamp of the last metrics update
func (hm *Monitor) GetLastUpdate() time.Time {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	return hm.lastUpdate
}

// DefaultMonitorConfig returns default monitoring configuration
func DefaultMonitorConfig() MonitorConfig {
	return MonitorConfig{
		MetricsInterval:       30 * time.Second,
		HealthCheckInterval:   60 * time.Second,
		MetricsRetention:      24 * time.Hour,
		MaxHistorySize:        1000,
		CPUThreshold:          80.0,               // 80%
		MemoryThreshold:       1024 * 1024 * 1024, // 1GB
		ResponseTimeThreshold: 5 * time.Second,
		EnableSystemMetrics:   true,
		EnableServiceHealth:   true,
		EnableAlerts:          true,
	}
}

// DefaultAlertThresholds returns default alert thresholds
func DefaultAlertThresholds() AlertThresholds {
	return AlertThresholds{
		CPUUsage:        80.0,               // 80%
		MemoryUsage:     1024 * 1024 * 1024, // 1GB
		ResponseTime:    5 * time.Second,
		ErrorRate:       10.0, // 10%
		ServiceFailures: 3,
	}
}
