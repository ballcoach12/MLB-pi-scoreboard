package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// EndpointsHandler provides HTTP endpoints for health monitoring
type EndpointsHandler struct {
	monitor *Monitor
	logger  Logger
}

// HealthResponse represents the response format for health endpoints
type HealthResponse struct {
	Status    string                  `json:"status"`
	Timestamp time.Time               `json:"timestamp"`
	Services  map[string]HealthStatus `json:"services,omitempty"`
	Metrics   *SystemMetrics          `json:"metrics,omitempty"`
	Summary   map[string]interface{}  `json:"summary,omitempty"`
	Error     string                  `json:"error,omitempty"`
}

// NewEndpointsHandler creates a new health endpoints handler
func NewEndpointsHandler(monitor *Monitor, logger Logger) *EndpointsHandler {
	return &EndpointsHandler{
		monitor: monitor,
		logger:  logger,
	}
}

// RegisterRoutes registers health check routes with an HTTP mux
func (eh *EndpointsHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/health", eh.handleHealth)
	mux.HandleFunc("/health/live", eh.handleLiveness)
	mux.HandleFunc("/health/ready", eh.handleReadiness)
	mux.HandleFunc("/health/metrics", eh.handleMetrics)
	mux.HandleFunc("/health/services", eh.handleServices)
	mux.HandleFunc("/health/detailed", eh.handleDetailed)
}

// handleHealth provides basic health status
func (eh *EndpointsHandler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		eh.writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	overallHealth := eh.monitor.GetOverallHealth()

	response := HealthResponse{
		Status:    overallHealth.Status,
		Timestamp: time.Now(),
		Summary: map[string]interface{}{
			"healthy":         overallHealth.IsHealthy,
			"message":         overallHealth.Message,
			"last_update":     eh.monitor.GetLastUpdate(),
			"monitor_running": eh.monitor.IsRunning(),
		},
	}

	statusCode := http.StatusOK
	if !overallHealth.IsHealthy {
		statusCode = http.StatusServiceUnavailable
	}

	eh.writeJSONResponse(w, statusCode, response)
}

// handleLiveness provides Kubernetes-style liveness probe
func (eh *EndpointsHandler) handleLiveness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		eh.writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Liveness check: is the monitor running and responsive?
	isAlive := eh.monitor.IsRunning()
	lastUpdate := eh.monitor.GetLastUpdate()

	// Consider dead if no update in last 5 minutes
	staleThreshold := 5 * time.Minute
	isStale := time.Since(lastUpdate) > staleThreshold

	response := HealthResponse{
		Status:    "alive",
		Timestamp: time.Now(),
		Summary: map[string]interface{}{
			"alive":       isAlive && !isStale,
			"running":     isAlive,
			"stale":       isStale,
			"last_update": lastUpdate,
		},
	}

	statusCode := http.StatusOK
	if !isAlive || isStale {
		response.Status = "dead"
		statusCode = http.StatusServiceUnavailable
	}

	eh.writeJSONResponse(w, statusCode, response)
}

// handleReadiness provides Kubernetes-style readiness probe
func (eh *EndpointsHandler) handleReadiness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		eh.writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	overallHealth := eh.monitor.GetOverallHealth()
	serviceStatuses := eh.monitor.GetHealthStatus()

	// Count healthy services
	totalServices := len(serviceStatuses)
	healthyServices := 0
	for _, status := range serviceStatuses {
		if status.IsHealthy {
			healthyServices++
		}
	}

	// Consider ready if more than 50% of services are healthy
	isReady := float64(healthyServices)/float64(totalServices) > 0.5 || totalServices == 0

	response := HealthResponse{
		Status:    "ready",
		Timestamp: time.Now(),
		Summary: map[string]interface{}{
			"ready":            isReady && overallHealth.IsHealthy,
			"healthy_services": healthyServices,
			"total_services":   totalServices,
			"overall_healthy":  overallHealth.IsHealthy,
		},
	}

	statusCode := http.StatusOK
	if !isReady || !overallHealth.IsHealthy {
		response.Status = "not_ready"
		statusCode = http.StatusServiceUnavailable
	}

	eh.writeJSONResponse(w, statusCode, response)
}

// handleMetrics provides system metrics
func (eh *EndpointsHandler) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		eh.writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	metrics := eh.monitor.GetSystemMetrics()

	// Check for summary parameter
	query := r.URL.Query()
	if query.Get("summary") == "true" {
		response := HealthResponse{
			Status:    "ok",
			Timestamp: time.Now(),
			Summary:   metrics.GetMetricsSummary(),
		}
		eh.writeJSONResponse(w, http.StatusOK, response)
		return
	}

	// Check for history parameter
	if historyParam := query.Get("history"); historyParam != "" {
		duration, err := time.ParseDuration(historyParam)
		if err != nil {
			eh.writeErrorResponse(w, http.StatusBadRequest, "Invalid history duration")
			return
		}

		history := metrics.GetHistoryInRange(time.Now().Add(-duration), time.Now())
		response := map[string]interface{}{
			"status":    "ok",
			"timestamp": time.Now(),
			"history":   history,
			"count":     len(history),
		}
		eh.writeJSONResponse(w, http.StatusOK, response)
		return
	}

	response := HealthResponse{
		Status:    "ok",
		Timestamp: time.Now(),
		Metrics:   metrics,
	}

	eh.writeJSONResponse(w, http.StatusOK, response)
}

// handleServices provides service health status
func (eh *EndpointsHandler) handleServices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		eh.writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	services := eh.monitor.GetHealthStatus()

	// Calculate summary statistics
	totalServices := len(services)
	healthyServices := 0
	degradedServices := 0
	unhealthyServices := 0

	for _, status := range services {
		switch status.Status {
		case "healthy":
			healthyServices++
		case "degraded":
			degradedServices++
		case "unhealthy":
			unhealthyServices++
		default:
			if status.IsHealthy {
				healthyServices++
			} else {
				unhealthyServices++
			}
		}
	}

	response := HealthResponse{
		Status:    "ok",
		Timestamp: time.Now(),
		Services:  services,
		Summary: map[string]interface{}{
			"total_services":     totalServices,
			"healthy_services":   healthyServices,
			"degraded_services":  degradedServices,
			"unhealthy_services": unhealthyServices,
			"health_percentage":  float64(healthyServices) / float64(totalServices) * 100.0,
		},
	}

	eh.writeJSONResponse(w, http.StatusOK, response)
}

// handleDetailed provides comprehensive health information
func (eh *EndpointsHandler) handleDetailed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		eh.writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	overallHealth := eh.monitor.GetOverallHealth()
	services := eh.monitor.GetHealthStatus()
	metrics := eh.monitor.GetSystemMetrics()

	response := HealthResponse{
		Status:    overallHealth.Status,
		Timestamp: time.Now(),
		Services:  services,
		Metrics:   metrics,
		Summary: map[string]interface{}{
			"overall_healthy": overallHealth.IsHealthy,
			"monitor_running": eh.monitor.IsRunning(),
			"last_update":     eh.monitor.GetLastUpdate(),
			"service_count":   len(services),
			"metrics_summary": metrics.GetMetricsSummary(),
		},
	}

	statusCode := http.StatusOK
	if !overallHealth.IsHealthy {
		statusCode = http.StatusServiceUnavailable
	}

	eh.writeJSONResponse(w, statusCode, response)
}

// writeJSONResponse writes a JSON response
func (eh *EndpointsHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		eh.logger.Error("Failed to encode JSON response: %v", err)
	}
}

// writeErrorResponse writes an error response
func (eh *EndpointsHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := HealthResponse{
		Status:    "error",
		Timestamp: time.Now(),
		Error:     message,
	}

	eh.writeJSONResponse(w, statusCode, response)
}

// SimpleHealthChecker implements HealthChecker for basic service checks
type SimpleHealthChecker struct {
	name       string
	checkFunc  func(ctx context.Context) error
	priority   int
	checkCount int64
	errorCount int64
	lastCheck  time.Time
	lastError  error
}

// NewSimpleHealthChecker creates a new simple health checker
func NewSimpleHealthChecker(name string, checkFunc func(ctx context.Context) error, priority int) *SimpleHealthChecker {
	return &SimpleHealthChecker{
		name:      name,
		checkFunc: checkFunc,
		priority:  priority,
	}
}

// Name returns the checker name
func (shc *SimpleHealthChecker) Name() string {
	return shc.name
}

// Check performs the health check
func (shc *SimpleHealthChecker) Check(ctx context.Context) HealthStatus {
	start := time.Now()
	shc.checkCount++
	shc.lastCheck = start

	err := shc.checkFunc(ctx)
	responseTime := time.Since(start)

	status := HealthStatus{
		ServiceName:  shc.name,
		IsHealthy:    err == nil,
		Status:       "healthy",
		ResponseTime: responseTime,
		LastChecked:  shc.lastCheck,
		CheckCount:   shc.checkCount,
		ErrorCount:   shc.errorCount,
	}

	if err != nil {
		shc.errorCount++
		shc.lastError = err
		status.IsHealthy = false
		status.Status = "unhealthy"
		status.Message = err.Error()
		status.Metadata = map[string]interface{}{
			"last_error": err.Error(),
		}
	}

	return status
}

// Priority returns the checker priority
func (shc *SimpleHealthChecker) Priority() int {
	return shc.priority
}

// DatabaseHealthChecker implements HealthChecker for database connections
type DatabaseHealthChecker struct {
	*SimpleHealthChecker
	connectionString string
}

// NewDatabaseHealthChecker creates a database health checker
func NewDatabaseHealthChecker(name, connectionString string, pingFunc func(ctx context.Context) error) *DatabaseHealthChecker {
	return &DatabaseHealthChecker{
		SimpleHealthChecker: NewSimpleHealthChecker(name, pingFunc, 1),
		connectionString:    connectionString,
	}
}

// APIHealthChecker implements HealthChecker for external API dependencies
type APIHealthChecker struct {
	*SimpleHealthChecker
	endpoint string
	timeout  time.Duration
}

// NewAPIHealthChecker creates an API health checker
func NewAPIHealthChecker(name, endpoint string, timeout time.Duration) *APIHealthChecker {
	checkFunc := func(ctx context.Context) error {
		client := &http.Client{Timeout: timeout}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			return fmt.Errorf("API returned status %d", resp.StatusCode)
		}

		return nil
	}

	return &APIHealthChecker{
		SimpleHealthChecker: NewSimpleHealthChecker(name, checkFunc, 2),
		endpoint:            endpoint,
		timeout:             timeout,
	}
}

// StartHealthServer starts an HTTP server for health endpoints
func StartHealthServer(monitor *Monitor, port int, logger Logger) *http.Server {
	handler := NewEndpointsHandler(monitor, logger)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:         ":" + strconv.Itoa(port),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("Starting health server on port %d", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Health server error: %v", err)
		}
	}()

	return server
}
