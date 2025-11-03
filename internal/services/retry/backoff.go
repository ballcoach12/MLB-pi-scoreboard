package retry

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

// Backoff provides backoff delay calculations for retry operations
type Backoff struct {
	strategy BackoffStrategy
	attempt  int
	rng      *rand.Rand
}

// NewBackoff creates a new backoff calculator
func NewBackoff(strategy BackoffStrategy) *Backoff {
	return &Backoff{
		strategy: strategy,
		attempt:  0,
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// NextDelay calculates the next delay duration
func (b *Backoff) NextDelay() time.Duration {
	b.attempt++

	var delay time.Duration

	switch b.strategy.Type {
	case BackoffFixed:
		delay = b.fixedDelay()
	case BackoffLinear:
		delay = b.linearDelay()
	case BackoffExponential:
		delay = b.exponentialDelay()
	case BackoffCustom:
		delay = b.customDelay()
	default:
		delay = b.exponentialDelay() // Default to exponential
	}

	// Apply jitter if enabled
	if b.strategy.Jitter {
		delay = b.applyJitter(delay)
	}

	// Ensure delay doesn't exceed maximum
	if delay > b.strategy.MaxDelay {
		delay = b.strategy.MaxDelay
	}

	return delay
}

// Reset resets the backoff to its initial state
func (b *Backoff) Reset() {
	b.attempt = 0
}

// GetAttempt returns the current attempt number
func (b *Backoff) GetAttempt() int {
	return b.attempt
}

// fixedDelay returns a fixed delay
func (b *Backoff) fixedDelay() time.Duration {
	return b.strategy.InitialDelay
}

// linearDelay calculates linear backoff delay
func (b *Backoff) linearDelay() time.Duration {
	delay := time.Duration(int64(b.strategy.InitialDelay) * int64(b.attempt))
	if delay > b.strategy.MaxDelay {
		return b.strategy.MaxDelay
	}
	return delay
}

// exponentialDelay calculates exponential backoff delay
func (b *Backoff) exponentialDelay() time.Duration {
	if b.attempt == 1 {
		return b.strategy.InitialDelay
	}

	// Calculate exponential delay: initialDelay * multiplier^(attempt-1)
	power := float64(b.attempt - 1)
	multiplier := math.Pow(b.strategy.Multiplier, power)
	delay := time.Duration(float64(b.strategy.InitialDelay) * multiplier)

	if delay > b.strategy.MaxDelay {
		return b.strategy.MaxDelay
	}

	return delay
}

// customDelay placeholder for custom backoff implementations
func (b *Backoff) customDelay() time.Duration {
	// This can be extended for custom backoff algorithms
	// For now, fall back to exponential
	return b.exponentialDelay()
}

// applyJitter adds random jitter to reduce thundering herd effect
func (b *Backoff) applyJitter(delay time.Duration) time.Duration {
	// Apply up to ±25% jitter
	jitterRange := float64(delay) * 0.25
	jitter := (b.rng.Float64() - 0.5) * 2 * jitterRange // -25% to +25%

	newDelay := time.Duration(float64(delay) + jitter)

	// Ensure delay is not negative
	if newDelay < 0 {
		return time.Duration(float64(delay) * 0.1) // Minimum 10% of original delay
	}

	return newDelay
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	config          CircuitBreakerConfig
	state           CircuitBreakerState
	failureCount    int
	lastFailureTime time.Time
	halfOpenCalls   int
	logger          Logger
	mu              *sync.RWMutex
}

// CircuitBreakerConfig configures circuit breaker behavior
type CircuitBreakerConfig struct {
	FailureThreshold int           `json:"failure_threshold"`   // Number of failures to open circuit
	RecoveryTimeout  time.Duration `json:"recovery_timeout"`    // Time to wait before trying half-open
	HalfOpenMaxCalls int           `json:"half_open_max_calls"` // Max calls in half-open state
	SuccessThreshold int           `json:"success_threshold"`   // Successes needed to close circuit
}

// CircuitBreakerState represents the state of a circuit breaker
type CircuitBreakerState string

const (
	CircuitClosed   CircuitBreakerState = "closed"    // Normal operation
	CircuitOpen     CircuitBreakerState = "open"      // Blocking calls
	CircuitHalfOpen CircuitBreakerState = "half-open" // Testing recovery
)

// CircuitBreakerStatus provides status information about a circuit breaker
type CircuitBreakerStatus struct {
	State           CircuitBreakerState `json:"state"`
	FailureCount    int                 `json:"failure_count"`
	LastFailureTime time.Time           `json:"last_failure_time,omitempty"`
	HalfOpenCalls   int                 `json:"half_open_calls"`
	NextRetryTime   time.Time           `json:"next_retry_time,omitempty"`
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(config CircuitBreakerConfig, logger Logger) *CircuitBreaker {
	return &CircuitBreaker{
		config: config,
		state:  CircuitClosed,
		logger: logger,
		mu:     &sync.RWMutex{},
	}
}

// IsOpen returns true if the circuit is open (blocking calls)
func (cb *CircuitBreaker) IsOpen() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	if cb.state == CircuitOpen {
		// Check if it's time to try half-open
		if time.Since(cb.lastFailureTime) >= cb.config.RecoveryTimeout {
			cb.mu.RUnlock()
			cb.mu.Lock()
			// Double-check after acquiring write lock
			if cb.state == CircuitOpen && time.Since(cb.lastFailureTime) >= cb.config.RecoveryTimeout {
				cb.state = CircuitHalfOpen
				cb.halfOpenCalls = 0
				cb.logger.Debug("Circuit breaker transitioning to half-open state")
			}
			cb.mu.Unlock()
			cb.mu.RLock()
		}
	}

	return cb.state == CircuitOpen
}

// CanExecute returns true if the operation can be executed
func (cb *CircuitBreaker) CanExecute() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitOpen:
		// Check if recovery timeout has passed
		return time.Since(cb.lastFailureTime) >= cb.config.RecoveryTimeout
	case CircuitHalfOpen:
		return cb.halfOpenCalls < cb.config.HalfOpenMaxCalls
	default:
		return false
	}
}

// RecordSuccess records a successful operation
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitClosed:
		// Reset failure count on success
		if cb.failureCount > 0 {
			cb.failureCount = 0
		}
	case CircuitHalfOpen:
		cb.halfOpenCalls++
		// If we have enough successes, close the circuit
		if cb.halfOpenCalls >= cb.config.SuccessThreshold {
			cb.state = CircuitClosed
			cb.failureCount = 0
			cb.halfOpenCalls = 0
			cb.logger.Info("Circuit breaker closed after successful recovery")
		}
	}
}

// RecordFailure records a failed operation
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailureTime = time.Now()

	switch cb.state {
	case CircuitClosed:
		if cb.failureCount >= cb.config.FailureThreshold {
			cb.state = CircuitOpen
			cb.logger.Warn("Circuit breaker opened due to %d failures", cb.failureCount)
		}
	case CircuitHalfOpen:
		// Any failure in half-open state opens the circuit
		cb.state = CircuitOpen
		cb.halfOpenCalls = 0
		cb.logger.Warn("Circuit breaker reopened after failure in half-open state")
	}
}

// Reset manually resets the circuit breaker to closed state
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = CircuitClosed
	cb.failureCount = 0
	cb.halfOpenCalls = 0
	cb.lastFailureTime = time.Time{}

	cb.logger.Info("Circuit breaker manually reset")
}

// GetStatus returns the current status of the circuit breaker
func (cb *CircuitBreaker) GetStatus() CircuitBreakerStatus {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	status := CircuitBreakerStatus{
		State:         cb.state,
		FailureCount:  cb.failureCount,
		HalfOpenCalls: cb.halfOpenCalls,
	}

	if !cb.lastFailureTime.IsZero() {
		status.LastFailureTime = cb.lastFailureTime
	}

	if cb.state == CircuitOpen {
		status.NextRetryTime = cb.lastFailureTime.Add(cb.config.RecoveryTimeout)
	}

	return status
}

// DefaultCircuitBreakerConfig returns default circuit breaker configuration
func DefaultCircuitBreakerConfig() CircuitBreakerConfig {
	return CircuitBreakerConfig{
		FailureThreshold: 5,
		RecoveryTimeout:  30 * time.Second,
		HalfOpenMaxCalls: 3,
		SuccessThreshold: 2,
	}
}

// Metrics for retry operations
type Metrics struct {
	mu                *sync.RWMutex
	totalOperations   map[string]int64
	successOperations map[string]int64
	failureOperations map[string]int64
	totalAttempts     map[string]int64
	totalDuration     map[string]time.Duration
	lastErrors        map[string]error
	startTime         time.Time
}

// NewMetrics creates a new metrics collector
func NewMetrics() *Metrics {
	return &Metrics{
		mu:                &sync.RWMutex{},
		totalOperations:   make(map[string]int64),
		successOperations: make(map[string]int64),
		failureOperations: make(map[string]int64),
		totalAttempts:     make(map[string]int64),
		totalDuration:     make(map[string]time.Duration),
		lastErrors:        make(map[string]error),
		startTime:         time.Now(),
	}
}

// RecordSuccess records a successful operation
func (m *Metrics) RecordSuccess(serviceName string, attempts int, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.totalOperations[serviceName]++
	m.successOperations[serviceName]++
	m.totalAttempts[serviceName] += int64(attempts)
	m.totalDuration[serviceName] += duration
}

// RecordFailure records a failed operation
func (m *Metrics) RecordFailure(serviceName string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.totalOperations[serviceName]++
	m.failureOperations[serviceName]++
	m.lastErrors[serviceName] = err
}

// GetServiceMetrics returns metrics for a specific service
func (m *Metrics) GetServiceMetrics(serviceName string) ServiceMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	total := m.totalOperations[serviceName]
	success := m.successOperations[serviceName]
	failure := m.failureOperations[serviceName]

	var successRate float64
	if total > 0 {
		successRate = float64(success) / float64(total) * 100.0
	}

	var averageDuration time.Duration
	if success > 0 {
		averageDuration = m.totalDuration[serviceName] / time.Duration(success)
	}

	var averageAttempts float64
	if total > 0 {
		averageAttempts = float64(m.totalAttempts[serviceName]) / float64(total)
	}

	return ServiceMetrics{
		ServiceName:     serviceName,
		TotalOperations: total,
		SuccessCount:    success,
		FailureCount:    failure,
		SuccessRate:     successRate,
		AverageDuration: averageDuration,
		AverageAttempts: averageAttempts,
		LastError:       m.lastErrors[serviceName],
	}
}

// GetAllMetrics returns metrics for all services
func (m *Metrics) GetAllMetrics() map[string]ServiceMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]ServiceMetrics)

	for serviceName := range m.totalOperations {
		result[serviceName] = m.GetServiceMetrics(serviceName)
	}

	return result
}

// Clone creates a copy of the metrics
func (m *Metrics) Clone() *Metrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	clone := &Metrics{
		mu:                &sync.RWMutex{},
		totalOperations:   make(map[string]int64),
		successOperations: make(map[string]int64),
		failureOperations: make(map[string]int64),
		totalAttempts:     make(map[string]int64),
		totalDuration:     make(map[string]time.Duration),
		lastErrors:        make(map[string]error),
		startTime:         m.startTime,
	}

	for k, v := range m.totalOperations {
		clone.totalOperations[k] = v
	}
	for k, v := range m.successOperations {
		clone.successOperations[k] = v
	}
	for k, v := range m.failureOperations {
		clone.failureOperations[k] = v
	}
	for k, v := range m.totalAttempts {
		clone.totalAttempts[k] = v
	}
	for k, v := range m.totalDuration {
		clone.totalDuration[k] = v
	}
	for k, v := range m.lastErrors {
		clone.lastErrors[k] = v
	}

	return clone
}

// ServiceMetrics contains metrics for a specific service
type ServiceMetrics struct {
	ServiceName     string        `json:"service_name"`
	TotalOperations int64         `json:"total_operations"`
	SuccessCount    int64         `json:"success_count"`
	FailureCount    int64         `json:"failure_count"`
	SuccessRate     float64       `json:"success_rate"`
	AverageDuration time.Duration `json:"average_duration"`
	AverageAttempts float64       `json:"average_attempts"`
	LastError       error         `json:"last_error,omitempty"`
}
