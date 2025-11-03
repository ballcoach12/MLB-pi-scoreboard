package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestLogger for testing
type testLogger struct{}

func (tl *testLogger) Info(msg string, args ...interface{})  {}
func (tl *testLogger) Error(msg string, args ...interface{}) {}
func (tl *testLogger) Debug(msg string, args ...interface{}) {}
func (tl *testLogger) Warn(msg string, args ...interface{})  {}

func TestRetryEngineBasicFunctionality(t *testing.T) {
	logger := &testLogger{}
	config := DefaultEngineConfig()
	engine := NewEngine(config, logger)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	attemptCount := 0
	operation := func(ctx context.Context) error {
		attemptCount++
		if attemptCount < 2 {
			return errors.New("temporary failure")
		}
		return nil
	}

	result := engine.Execute(ctx, "test-service", operation)

	if !result.Success {
		t.Errorf("Expected successful result, got failure: %v", result.LastError)
	}

	if result.Attempts != 2 {
		t.Errorf("Expected 2 attempts, got %d", result.Attempts)
	}
}

func TestRetryPolicies(t *testing.T) {
	logger := &testLogger{}
	config := DefaultEngineConfig()
	engine := NewEngine(config, logger)

	// Test default policy
	defaultPolicy := DefaultPolicy()
	if defaultPolicy.MaxAttempts != 3 {
		t.Errorf("Expected 3 max attempts, got %d", defaultPolicy.MaxAttempts)
	}

	// Register and retrieve policy
	engine.RegisterPolicy("test-service", defaultPolicy)
	retrieved := engine.GetPolicy("test-service")

	if retrieved.MaxAttempts != defaultPolicy.MaxAttempts {
		t.Errorf("Expected %d max attempts, got %d", defaultPolicy.MaxAttempts, retrieved.MaxAttempts)
	}
}

func TestCircuitBreaker(t *testing.T) {
	logger := &testLogger{}
	cb := NewCircuitBreaker(DefaultCircuitBreakerConfig(), logger)

	// Test initial state
	if cb.IsOpen() {
		t.Error("Circuit breaker should start closed")
	}

	// Record failures to open circuit
	for i := 0; i < 6; i++ {
		cb.RecordFailure()
	}

	if !cb.IsOpen() {
		t.Error("Circuit breaker should be open after failures")
	}

	// Reset circuit breaker
	cb.Reset()
	if cb.IsOpen() {
		t.Error("Circuit breaker should be closed after reset")
	}
}

func TestBackoffCalculation(t *testing.T) {
	// Test exponential backoff
	backoff := NewBackoff(ExponentialBackoff(1*time.Second, 10*time.Second, 2.0))

	delay1 := backoff.NextDelay()
	delay2 := backoff.NextDelay()

	if delay2 <= delay1 {
		t.Errorf("Exponential backoff should increase, got %v then %v", delay1, delay2)
	}

	// Test reset
	backoff.Reset()
	if backoff.GetAttempt() != 0 {
		t.Error("Backoff should reset attempt count")
	}
}

func TestRetryConditions(t *testing.T) {
	// Test network error detection
	networkErr := errors.New("connection refused")
	if !IsNetworkError(networkErr) {
		t.Error("Should detect connection refused as network error")
	}

	// Test timeout error detection
	timeoutErr := errors.New("timeout")
	if !IsTimeoutError(timeoutErr) {
		t.Error("Should detect timeout error")
	}

	// Test server error detection
	serverErr := errors.New("500 internal server error")
	if !IsServerError(serverErr) {
		t.Error("Should detect 500 as server error")
	}
}
