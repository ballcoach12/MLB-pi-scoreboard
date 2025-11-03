package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"mlb-led-scoreboard/internal/services/retry"
)

// SimpleLogger implements the retry.Logger interface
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

// SimulatedError implements RetryableError for testing
type SimulatedError struct {
	message    string
	retryable  bool
	retryAfter time.Duration
}

func (e *SimulatedError) Error() string {
	return e.message
}

func (e *SimulatedError) IsRetryable() bool {
	return e.retryable
}

func (e *SimulatedError) GetRetryAfter() time.Duration {
	return e.retryAfter
}

func main() {
	logger := &SimpleLogger{}

	// Create retry engine with default configuration
	config := retry.DefaultEngineConfig()
	engine := retry.NewEngine(config, logger)

	// Register different policies for different services
	engine.RegisterPolicy("mlb-api", retry.APIPolicy())
	engine.RegisterPolicy("database", retry.DatabasePolicy())
	engine.RegisterPolicy("filesystem", retry.FileSystemPolicy())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger.Info("Starting retry engine demonstration")

	// Demonstrate basic retry functionality
	demonstrateBasicRetry(ctx, engine, logger)

	// Demonstrate circuit breaker
	demonstrateCircuitBreaker(ctx, engine, logger)

	// Demonstrate different policies
	demonstratePolicies(ctx, engine, logger)

	// Demonstrate integration with HTTP client
	demonstrateHTTPRetry(ctx, engine, logger)

	// Show metrics
	showMetrics(engine, logger)

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	logger.Info("Retry engine demo running. Press Ctrl+C to exit...")
	<-sigChan

	logger.Info("Shutting down retry engine...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := engine.Shutdown(shutdownCtx); err != nil {
		logger.Error("Error during shutdown: %v", err)
	} else {
		logger.Info("Retry engine shutdown complete")
	}
}

func demonstrateBasicRetry(ctx context.Context, engine *retry.Engine, logger *SimpleLogger) {
	logger.Info("=== Demonstrating Basic Retry Functionality ===")

	attemptCount := 0

	// Operation that fails twice then succeeds
	operation := func(ctx context.Context) error {
		attemptCount++
		logger.Info("Attempt #%d", attemptCount)

		if attemptCount < 3 {
			return &SimulatedError{
				message:   fmt.Sprintf("Temporary failure on attempt %d", attemptCount),
				retryable: true,
			}
		}

		logger.Info("Operation succeeded!")
		return nil
	}

	result := engine.Execute(ctx, "test-service", operation)

	logger.Info("Basic retry result: Success=%v, Attempts=%d, Duration=%v",
		result.Success, result.Attempts, result.TotalTime)

	if result.LastError != nil {
		logger.Error("Final error: %v", result.LastError)
	}
}

func demonstrateCircuitBreaker(ctx context.Context, engine *retry.Engine, logger *SimpleLogger) {
	logger.Info("=== Demonstrating Circuit Breaker Pattern ===")

	// Create a service that always fails to trigger circuit breaker
	failingOperation := func(ctx context.Context) error {
		return &SimulatedError{
			message:   "Service unavailable",
			retryable: true,
		}
	}

	// Execute multiple operations to trigger circuit breaker
	for i := 0; i < 8; i++ {
		result := engine.Execute(ctx, "failing-service", failingOperation)
		logger.Info("Operation %d: Success=%v, CircuitOpen=%v", i+1, result.Success, result.CircuitOpen)

		if result.CircuitOpen {
			logger.Warn("Circuit breaker is now OPEN - blocking further requests")
			break
		}

		time.Sleep(100 * time.Millisecond)
	}

	// Show circuit breaker status
	status := engine.GetCircuitBreakerStatus()
	for service, cbStatus := range status {
		logger.Info("Circuit breaker for %s: State=%s, Failures=%d",
			service, cbStatus.State, cbStatus.FailureCount)
	}
}

func demonstratePolicies(ctx context.Context, engine *retry.Engine, logger *SimpleLogger) {
	logger.Info("=== Demonstrating Different Retry Policies ===")

	// Create different operations for different services
	operations := map[string]func(context.Context) error{
		"mlb-api": func(ctx context.Context) error {
			return &SimulatedError{message: "API rate limit exceeded", retryable: true}
		},
		"database": func(ctx context.Context) error {
			return &SimulatedError{message: "Connection timeout", retryable: true}
		},
		"filesystem": func(ctx context.Context) error {
			return &SimulatedError{message: "Permission denied", retryable: false}
		},
	}

	for serviceName, operation := range operations {
		logger.Info("Testing %s policy...", serviceName)
		result := engine.Execute(ctx, serviceName, operation)

		logger.Info("%s result: Success=%v, Attempts=%d, Duration=%v",
			serviceName, result.Success, result.Attempts, result.TotalTime)
	}
}

func demonstrateHTTPRetry(ctx context.Context, engine *retry.Engine, logger *SimpleLogger) {
	logger.Info("=== Demonstrating HTTP Client with Retry ===")

	// HTTP operation that may fail
	httpOperation := func(ctx context.Context) error {
		client := &http.Client{Timeout: 2 * time.Second}

		// Try to fetch from a URL that may be unreliable
		resp, err := client.Get("http://httpbin.org/status/503") // Always returns 503
		if err != nil {
			if strings.Contains(err.Error(), "timeout") {
				return retry.NewRetryableError(err, true)
			}
			return retry.NewRetryableError(err, false)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 500 {
			return retry.NewRetryableError(
				fmt.Errorf("server error: %d", resp.StatusCode),
				true,
			)
		}

		return nil
	}

	result := engine.Execute(ctx, "http-client", httpOperation)

	logger.Info("HTTP retry result: Success=%v, Attempts=%d, Duration=%v",
		result.Success, result.Attempts, result.TotalTime)

	// Demonstrate ExecuteWithResult
	httpWithResult := func(ctx context.Context) (interface{}, error) {
		client := &http.Client{Timeout: 2 * time.Second}

		resp, err := client.Get("http://httpbin.org/json")
		if err != nil {
			return nil, retry.NewRetryableError(err, true)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 500 {
			return nil, retry.NewRetryableError(
				fmt.Errorf("server error: %d", resp.StatusCode),
				true,
			)
		}

		return resp.Status, nil
	}

	value, result := engine.ExecuteWithResult(ctx, "http-client", httpWithResult)
	if result.Success && value != nil {
		logger.Info("HTTP with result: %v", value)
	}
}

func showMetrics(engine *retry.Engine, logger *SimpleLogger) {
	logger.Info("=== Retry Engine Metrics ===")

	metrics := engine.GetMetrics()
	if metrics == nil {
		logger.Warn("Metrics not available (disabled)")
		return
	}

	allMetrics := metrics.GetAllMetrics()

	for serviceName, serviceMetrics := range allMetrics {
		logger.Info("Service: %s", serviceName)
		logger.Info("  Total Operations: %d", serviceMetrics.TotalOperations)
		logger.Info("  Success Count: %d", serviceMetrics.SuccessCount)
		logger.Info("  Failure Count: %d", serviceMetrics.FailureCount)
		logger.Info("  Success Rate: %.1f%%", serviceMetrics.SuccessRate)
		logger.Info("  Average Duration: %v", serviceMetrics.AverageDuration)
		logger.Info("  Average Attempts: %.1f", serviceMetrics.AverageAttempts)
		if serviceMetrics.LastError != nil {
			logger.Info("  Last Error: %v", serviceMetrics.LastError)
		}
		logger.Info("")
	}

	// Show circuit breaker status
	cbStatus := engine.GetCircuitBreakerStatus()
	if len(cbStatus) > 0 {
		logger.Info("=== Circuit Breaker Status ===")
		for service, status := range cbStatus {
			logger.Info("Service: %s, State: %s, Failures: %d",
				service, status.State, status.FailureCount)
			if !status.NextRetryTime.IsZero() {
				logger.Info("  Next Retry: %v", status.NextRetryTime)
			}
		}
	}
}
