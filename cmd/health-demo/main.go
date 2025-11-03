package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mlb-led-scoreboard/internal/services/health"
)

// SimpleLogger implements the health.Logger interface
type SimpleLogger struct{}

func (sl *SimpleLogger) Info(msg string, args ...interface{}) {
	log.Printf("[INFO] "+msg, args...)
}

func (sl *SimpleLogger) Error(msg string, args ...interface{}) {
	log.Printf("[ERROR] "+msg, args...)
}

func (sl *SimpleLogger) Debug(msg string, args ...interface{}) {
	log.Printf("[DEBUG] "+msg, args...)
}

func (sl *SimpleLogger) Warn(msg string, args ...interface{}) {
	log.Printf("[WARN] "+msg, args...)
}

func main() {
	logger := &SimpleLogger{}

	// Create health monitoring service using builder pattern
	service := health.NewHealthServiceBuilder(logger).
		WithMLBAPI("https://statsapi.mlb.com/api").
		WithHTTPServer(8080, true).
		WithMonitoringIntervals(30*time.Second, 60*time.Second).
		WithThresholds(80.0, 1024*1024*1024).
		Build()

	// Start the service
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := service.Start(ctx); err != nil {
		logger.Error("Failed to start health service: %v", err)
		os.Exit(1)
	}

	// Add custom alert handling
	service.AddAlertCallback(func(alert health.Alert) {
		logger.Warn("ALERT [%s]: %s", alert.Severity, alert.Message)
	})

	logger.Info("Health monitoring service started")
	logger.Info("Health endpoints available at:")
	logger.Info("  http://localhost:8080/health")
	logger.Info("  http://localhost:8080/health/live")
	logger.Info("  http://localhost:8080/health/ready")
	logger.Info("  http://localhost:8080/health/metrics")
	logger.Info("  http://localhost:8080/health/services")
	logger.Info("  http://localhost:8080/health/detailed")

	// Simulate some application activity
	collector := service.GetCollector()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// Simulate requests
				collector.RecordRequest()

				// Simulate occasional errors
				if time.Now().Unix()%10 == 0 {
					collector.RecordError()
				}

				// Record custom metrics
				collector.RecordCustomMetric("active_games", 5)
				collector.RecordCustomMetric("led_brightness", 75)

				time.Sleep(5 * time.Second)
			}
		}
	}()

	// Print health status periodically
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				status := service.GetHealthStatus()
				logger.Info("System Health: %s (Healthy: %v)", status.Status, status.IsHealthy)
				if !status.IsHealthy {
					logger.Warn("Health Issues: %s", status.Message)
				}
			}
		}
	}()

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Shutting down health monitoring service...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := service.Stop(shutdownCtx); err != nil {
		logger.Error("Error during shutdown: %v", err)
	} else {
		logger.Info("Health monitoring service stopped successfully")
	}
}
