package retry

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Engine provides comprehensive error recovery and retry capabilities
type Engine struct {
	mu              sync.RWMutex
	policies        map[string]Policy
	circuitBreakers map[string]*CircuitBreaker
	metrics         *Metrics
	logger          Logger
	config          EngineConfig
}

// EngineConfig configures the retry engine
type EngineConfig struct {
	DefaultPolicy           Policy        `json:"default_policy"`
	CircuitBreakerEnabled   bool          `json:"circuit_breaker_enabled"`
	MetricsEnabled          bool          `json:"metrics_enabled"`
	MaxConcurrentOperations int           `json:"max_concurrent_operations"`
	GlobalTimeout           time.Duration `json:"global_timeout"`
}

// Logger interface for retry engine
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// Operation represents a retryable operation
type Operation func(ctx context.Context) error

// OperationWithResult represents a retryable operation that returns a result
type OperationWithResult func(ctx context.Context) (interface{}, error)

// RetryableError represents an error that can be retried
type RetryableError interface {
	error
	IsRetryable() bool
	GetRetryAfter() time.Duration
}

// Result contains the result of a retry operation
type Result struct {
	Success     bool          `json:"success"`
	Attempts    int           `json:"attempts"`
	TotalTime   time.Duration `json:"total_time"`
	LastError   error         `json:"last_error,omitempty"`
	CircuitOpen bool          `json:"circuit_open"`
}

// NewEngine creates a new retry engine
func NewEngine(config EngineConfig, logger Logger) *Engine {
	return &Engine{
		policies:        make(map[string]Policy),
		circuitBreakers: make(map[string]*CircuitBreaker),
		metrics:         NewMetrics(),
		logger:          logger,
		config:          config,
	}
}

// RegisterPolicy registers a retry policy for a specific service
func (e *Engine) RegisterPolicy(serviceName string, policy Policy) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.policies[serviceName] = policy
	e.logger.Info("Registered retry policy for service: %s", serviceName)
}

// GetPolicy returns the retry policy for a service (or default if not found)
func (e *Engine) GetPolicy(serviceName string) Policy {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if policy, exists := e.policies[serviceName]; exists {
		return policy
	}

	return e.config.DefaultPolicy
}

// Execute executes an operation with retry logic
func (e *Engine) Execute(ctx context.Context, serviceName string, operation Operation) *Result {
	return e.ExecuteWithPolicy(ctx, serviceName, operation, e.GetPolicy(serviceName))
}

// ExecuteWithPolicy executes an operation with a specific retry policy
func (e *Engine) ExecuteWithPolicy(ctx context.Context, serviceName string, operation Operation, policy Policy) *Result {
	startTime := time.Now()

	// Check circuit breaker
	if e.config.CircuitBreakerEnabled {
		cb := e.getCircuitBreaker(serviceName)
		if cb.IsOpen() {
			e.logger.Debug("Circuit breaker open for service: %s", serviceName)
			return &Result{
				Success:     false,
				Attempts:    0,
				TotalTime:   time.Since(startTime),
				LastError:   fmt.Errorf("circuit breaker open for service: %s", serviceName),
				CircuitOpen: true,
			}
		}
	}

	var lastError error
	attempts := 0
	backoff := NewBackoff(policy.BackoffStrategy)

	for {
		attempts++

		// Create operation context with timeout
		opCtx := ctx
		if policy.OperationTimeout > 0 {
			var cancel context.CancelFunc
			opCtx, cancel = context.WithTimeout(ctx, policy.OperationTimeout)
			defer cancel()
		}

		// Execute operation
		err := operation(opCtx)

		// Success case
		if err == nil {
			duration := time.Since(startTime)
			e.recordSuccess(serviceName, attempts, duration)
			e.logger.Debug("Operation succeeded for service: %s (attempts: %d, duration: %v)",
				serviceName, attempts, duration)

			return &Result{
				Success:   true,
				Attempts:  attempts,
				TotalTime: duration,
			}
		}

		lastError = err
		e.recordFailure(serviceName, err)

		// Check if error is retryable
		if !e.shouldRetry(err, attempts, policy) {
			break
		}

		// Check context cancellation
		if ctx.Err() != nil {
			lastError = ctx.Err()
			break
		}

		// Calculate and wait for backoff delay
		delay := backoff.NextDelay()
		if retryableErr, ok := err.(RetryableError); ok && retryableErr.GetRetryAfter() > 0 {
			delay = retryableErr.GetRetryAfter()
		}

		e.logger.Debug("Operation failed for service: %s (attempt %d/%d), retrying in %v: %v",
			serviceName, attempts, policy.MaxAttempts, delay, err)

		// Wait for backoff delay or context cancellation
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			lastError = ctx.Err()
			goto finish
		case <-timer.C:
			// Continue to next attempt
		}
	}

finish:
	duration := time.Since(startTime)
	e.logger.Error("Operation failed for service: %s after %d attempts (%v): %v",
		serviceName, attempts, duration, lastError)

	return &Result{
		Success:   false,
		Attempts:  attempts,
		TotalTime: duration,
		LastError: lastError,
	}
}

// ExecuteWithResult executes an operation that returns a result with retry logic
func (e *Engine) ExecuteWithResult(ctx context.Context, serviceName string, operation OperationWithResult) (interface{}, *Result) {
	var lastResult interface{}

	wrappedOp := func(ctx context.Context) error {
		result, err := operation(ctx)
		if err == nil {
			lastResult = result
		}
		return err
	}

	result := e.Execute(ctx, serviceName, wrappedOp)

	if result.Success {
		return lastResult, result
	}

	return nil, result
}

// shouldRetry determines if an operation should be retried
func (e *Engine) shouldRetry(err error, attempt int, policy Policy) bool {
	// Check max attempts
	if attempt >= policy.MaxAttempts {
		return false
	}

	// Check if error is explicitly non-retryable
	if retryableErr, ok := err.(RetryableError); ok && !retryableErr.IsRetryable() {
		return false
	}

	// Check error conditions
	for _, condition := range policy.RetryConditions {
		if condition(err) {
			return true
		}
	}

	// Default to retry if no specific conditions are defined
	return len(policy.RetryConditions) == 0
}

// getCircuitBreaker gets or creates a circuit breaker for a service
func (e *Engine) getCircuitBreaker(serviceName string) *CircuitBreaker {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cb, exists := e.circuitBreakers[serviceName]; exists {
		return cb
	}

	// Create new circuit breaker with default settings
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		FailureThreshold: 5,
		RecoveryTimeout:  30 * time.Second,
		HalfOpenMaxCalls: 3,
	}, e.logger)

	e.circuitBreakers[serviceName] = cb
	return cb
}

// recordSuccess records a successful operation
func (e *Engine) recordSuccess(serviceName string, attempts int, duration time.Duration) {
	if e.config.MetricsEnabled {
		e.metrics.RecordSuccess(serviceName, attempts, duration)
	}

	if e.config.CircuitBreakerEnabled {
		cb := e.getCircuitBreaker(serviceName)
		cb.RecordSuccess()
	}
}

// recordFailure records a failed operation
func (e *Engine) recordFailure(serviceName string, err error) {
	if e.config.MetricsEnabled {
		e.metrics.RecordFailure(serviceName, err)
	}

	if e.config.CircuitBreakerEnabled {
		cb := e.getCircuitBreaker(serviceName)
		cb.RecordFailure()
	}
}

// GetMetrics returns current retry metrics
func (e *Engine) GetMetrics() *Metrics {
	if !e.config.MetricsEnabled {
		return nil
	}

	return e.metrics.Clone()
}

// GetCircuitBreakerStatus returns the status of all circuit breakers
func (e *Engine) GetCircuitBreakerStatus() map[string]CircuitBreakerStatus {
	e.mu.RLock()
	defer e.mu.RUnlock()

	status := make(map[string]CircuitBreakerStatus)
	for name, cb := range e.circuitBreakers {
		status[name] = cb.GetStatus()
	}

	return status
}

// ResetCircuitBreaker manually resets a circuit breaker
func (e *Engine) ResetCircuitBreaker(serviceName string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cb, exists := e.circuitBreakers[serviceName]; exists {
		cb.Reset()
		e.logger.Info("Reset circuit breaker for service: %s", serviceName)
	}
}

// Shutdown gracefully shuts down the retry engine
func (e *Engine) Shutdown(ctx context.Context) error {
	e.logger.Info("Shutting down retry engine")

	// Reset all circuit breakers
	e.mu.Lock()
	for name, cb := range e.circuitBreakers {
		cb.Reset()
		e.logger.Debug("Reset circuit breaker for service: %s", name)
	}
	e.mu.Unlock()

	e.logger.Info("Retry engine shutdown complete")
	return nil
}

// DefaultEngineConfig returns default retry engine configuration
func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		DefaultPolicy:           DefaultPolicy(),
		CircuitBreakerEnabled:   true,
		MetricsEnabled:          true,
		MaxConcurrentOperations: 100,
		GlobalTimeout:           5 * time.Minute,
	}
}

// SimpleRetryableError implements RetryableError for basic errors
type SimpleRetryableError struct {
	Err        error
	Retryable  bool
	RetryAfter time.Duration
}

func (e *SimpleRetryableError) Error() string {
	return e.Err.Error()
}

func (e *SimpleRetryableError) IsRetryable() bool {
	return e.Retryable
}

func (e *SimpleRetryableError) GetRetryAfter() time.Duration {
	return e.RetryAfter
}

// NewRetryableError creates a new retryable error
func NewRetryableError(err error, retryable bool) *SimpleRetryableError {
	return &SimpleRetryableError{
		Err:       err,
		Retryable: retryable,
	}
}

// NewRetryableErrorWithDelay creates a new retryable error with a specific retry delay
func NewRetryableErrorWithDelay(err error, retryable bool, retryAfter time.Duration) *SimpleRetryableError {
	return &SimpleRetryableError{
		Err:        err,
		Retryable:  retryable,
		RetryAfter: retryAfter,
	}
}
