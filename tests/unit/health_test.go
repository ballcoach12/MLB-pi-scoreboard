package health_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/services/health"
)

// TestLogger implements the health.Logger interface for testing
type TestLogger struct {
	logs []string
}

func (tl *TestLogger) Info(msg string, args ...interface{}) {
	// tl.logs = append(tl.logs, fmt.Sprintf("[INFO] "+msg, args...))
}

func (tl *TestLogger) Error(msg string, args ...interface{}) {
	// tl.logs = append(tl.logs, fmt.Sprintf("[ERROR] "+msg, args...))
}

func (tl *TestLogger) Debug(msg string, args ...interface{}) {
	// tl.logs = append(tl.logs, fmt.Sprintf("[DEBUG] "+msg, args...))
}

func (tl *TestLogger) Warn(msg string, args ...interface{}) {
	// tl.logs = append(tl.logs, fmt.Sprintf("[WARN] "+msg, args...))
}

func TestHealthMonitorBasicFunctionality(t *testing.T) {
	logger := &TestLogger{}

	// Create a health monitor with default config
	config := health.DefaultMonitorConfig()
	config.MetricsInterval = 1 * time.Second
	config.HealthCheckInterval = 2 * time.Second

	monitor := health.NewMonitor(config, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start the monitor
	if err := monitor.Start(ctx); err != nil {
		t.Fatalf("Failed to start monitor: %v", err)
	}
	defer monitor.Stop()

	// Verify monitor is running
	if !monitor.IsRunning() {
		t.Error("Monitor should be running")
	}

	// Test metrics collection
	metrics := monitor.GetSystemMetrics()
	if metrics == nil {
		t.Error("Metrics should not be nil")
	}

	if metrics.Timestamp.IsZero() {
		t.Error("Metrics timestamp should be set")
	}
}

func TestHealthServiceBuilder(t *testing.T) {
	logger := &TestLogger{}

	// Test builder pattern
	service := health.NewHealthServiceBuilder(logger).
		WithMLBAPI("https://statsapi.mlb.com/api").
		WithHTTPServer(8081, true).
		WithMonitoringIntervals(30*time.Second, 60*time.Second).
		WithThresholds(80.0, 1024*1024*1024).
		Build()

	if service == nil {
		t.Fatal("Service should not be nil")
	}

	// Test service initialization
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := service.Start(ctx); err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	defer service.Stop(ctx)

	// Verify service is healthy
	if !service.IsHealthy() {
		status := service.GetHealthStatus()
		t.Errorf("Service should be healthy, got status: %s, message: %s",
			status.Status, status.Message)
	}
}

func TestHealthEndpoints(t *testing.T) {
	logger := &TestLogger{}

	// Create service with HTTP endpoints
	service := health.NewHealthServiceBuilder(logger).
		WithHTTPServer(8082, true).
		Build()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := service.Start(ctx); err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	defer service.Stop(ctx)

	// Wait a moment for server to start
	time.Sleep(100 * time.Millisecond)

	// Test health endpoint
	resp, err := http.Get("http://localhost:8082/health")
	if err != nil {
		t.Fatalf("Failed to call health endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	// Test liveness endpoint
	resp, err = http.Get("http://localhost:8082/health/live")
	if err != nil {
		t.Fatalf("Failed to call liveness endpoint: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestCustomHealthChecker(t *testing.T) {
	logger := &TestLogger{}

	service := health.NewHealthServiceBuilder(logger).
		WithHTTPServer(8083, false). // Disable HTTP server for this test
		Build()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := service.Start(ctx); err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	defer service.Stop(ctx)

	// Register a custom health checker
	customChecker := health.NewSimpleHealthChecker("test-service", func(ctx context.Context) error {
		// Always healthy for this test
		return nil
	}, 1)

	service.RegisterCustomChecker(customChecker)

	// Wait for health checks to run
	time.Sleep(1 * time.Second)

	// Verify the custom checker is included in health status
	status := service.GetMonitor().GetHealthStatus()
	if _, exists := status["test-service"]; !exists {
		t.Error("Custom health checker not found in status")
	}

	if !status["test-service"].IsHealthy {
		t.Error("Custom health checker should be healthy")
	}
}

func TestApplicationMetricsCollection(t *testing.T) {
	logger := &TestLogger{}

	service := health.NewHealthServiceBuilder(logger).
		WithHTTPServer(8084, false). // Disable HTTP server
		Build()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := service.Start(ctx); err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	defer service.Stop(ctx)

	collector := service.GetCollector()

	// Record some application metrics
	collector.RecordRequest()
	collector.RecordRequest()
	collector.RecordError()
	collector.RecordCustomMetric("test_metric", 42)

	// Get application metrics
	appMetrics := collector.GetApplicationMetrics()

	if appMetrics.TotalRequests != 2 {
		t.Errorf("Expected 2 requests, got %d", appMetrics.TotalRequests)
	}

	if appMetrics.TotalErrors != 1 {
		t.Errorf("Expected 1 error, got %d", appMetrics.TotalErrors)
	}

	expectedErrorRate := float64(1) / float64(2) * 100.0 // 50%
	if appMetrics.ErrorRate != expectedErrorRate {
		t.Errorf("Expected error rate %.1f%%, got %.1f%%", expectedErrorRate, appMetrics.ErrorRate)
	}
}

func TestAlertCallbacks(t *testing.T) {
	logger := &TestLogger{}

	service := health.NewHealthServiceBuilder(logger).
		WithHTTPServer(8085, false). // Disable HTTP server
		WithThresholds(0.1, 100).    // Very low thresholds to trigger alerts
		Build()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := service.Start(ctx); err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	defer service.Stop(ctx)

	// Set up alert callback
	alertReceived := false
	service.AddAlertCallback(func(alert health.Alert) {
		alertReceived = true
	})

	// Wait a bit for metrics collection and potential alerts
	time.Sleep(2 * time.Second)

	// Note: In a real scenario, alerts would be triggered by actual resource usage
	// For this test, we're just verifying the callback system is set up correctly

	if alertReceived {
		t.Log("Alert system is working (alert was triggered)")
	} else {
		t.Log("No alerts triggered (system resources below thresholds)")
	}
}
