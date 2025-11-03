package retry

import (
	"errors"
	"net"
	"net/http"
	"strings"
	"syscall"
	"time"
)

// Policy defines retry behavior for operations
type Policy struct {
	MaxAttempts      int              `json:"max_attempts"`
	BackoffStrategy  BackoffStrategy  `json:"backoff_strategy"`
	OperationTimeout time.Duration    `json:"operation_timeout"`
	RetryConditions  []RetryCondition `json:"-"` // Functions can't be JSON serialized
	JitterEnabled    bool             `json:"jitter_enabled"`
	MaxRetryTime     time.Duration    `json:"max_retry_time"`
}

// RetryCondition is a function that determines if an error should trigger a retry
type RetryCondition func(error) bool

// BackoffStrategy defines the backoff behavior between retries
type BackoffStrategy struct {
	Type         BackoffType   `json:"type"`
	InitialDelay time.Duration `json:"initial_delay"`
	MaxDelay     time.Duration `json:"max_delay"`
	Multiplier   float64       `json:"multiplier"`
	Jitter       bool          `json:"jitter"`
}

// BackoffType defines different backoff algorithms
type BackoffType string

const (
	BackoffFixed       BackoffType = "fixed"
	BackoffLinear      BackoffType = "linear"
	BackoffExponential BackoffType = "exponential"
	BackoffCustom      BackoffType = "custom"
)

// Predefined retry policies for common scenarios

// DefaultPolicy returns a sensible default retry policy
func DefaultPolicy() Policy {
	return Policy{
		MaxAttempts:      3,
		BackoffStrategy:  ExponentialBackoff(1*time.Second, 30*time.Second, 2.0),
		OperationTimeout: 30 * time.Second,
		RetryConditions:  DefaultRetryConditions(),
		JitterEnabled:    true,
		MaxRetryTime:     5 * time.Minute,
	}
}

// AggressivePolicy returns a policy for critical operations that should be retried aggressively
func AggressivePolicy() Policy {
	return Policy{
		MaxAttempts:      5,
		BackoffStrategy:  ExponentialBackoff(500*time.Millisecond, 60*time.Second, 1.5),
		OperationTimeout: 60 * time.Second,
		RetryConditions:  DefaultRetryConditions(),
		JitterEnabled:    true,
		MaxRetryTime:     10 * time.Minute,
	}
}

// ConservativePolicy returns a policy for operations that should be retried cautiously
func ConservativePolicy() Policy {
	return Policy{
		MaxAttempts:      2,
		BackoffStrategy:  FixedBackoff(5 * time.Second),
		OperationTimeout: 15 * time.Second,
		RetryConditions:  NetworkErrorsOnly(),
		JitterEnabled:    false,
		MaxRetryTime:     2 * time.Minute,
	}
}

// APIPolicy returns a policy optimized for API calls
func APIPolicy() Policy {
	return Policy{
		MaxAttempts:      4,
		BackoffStrategy:  ExponentialBackoff(2*time.Second, 60*time.Second, 2.0),
		OperationTimeout: 45 * time.Second,
		RetryConditions:  APIRetryConditions(),
		JitterEnabled:    true,
		MaxRetryTime:     8 * time.Minute,
	}
}

// DatabasePolicy returns a policy optimized for database operations
func DatabasePolicy() Policy {
	return Policy{
		MaxAttempts:      3,
		BackoffStrategy:  LinearBackoff(2*time.Second, 20*time.Second),
		OperationTimeout: 30 * time.Second,
		RetryConditions:  DatabaseRetryConditions(),
		JitterEnabled:    false,
		MaxRetryTime:     3 * time.Minute,
	}
}

// FileSystemPolicy returns a policy for file system operations
func FileSystemPolicy() Policy {
	return Policy{
		MaxAttempts:      2,
		BackoffStrategy:  FixedBackoff(1 * time.Second),
		OperationTimeout: 10 * time.Second,
		RetryConditions:  FileSystemRetryConditions(),
		JitterEnabled:    false,
		MaxRetryTime:     1 * time.Minute,
	}
}

// Backoff strategy constructors

// FixedBackoff creates a fixed delay backoff strategy
func FixedBackoff(delay time.Duration) BackoffStrategy {
	return BackoffStrategy{
		Type:         BackoffFixed,
		InitialDelay: delay,
		MaxDelay:     delay,
		Multiplier:   1.0,
		Jitter:       false,
	}
}

// LinearBackoff creates a linear backoff strategy
func LinearBackoff(initialDelay, maxDelay time.Duration) BackoffStrategy {
	return BackoffStrategy{
		Type:         BackoffLinear,
		InitialDelay: initialDelay,
		MaxDelay:     maxDelay,
		Multiplier:   1.0,
		Jitter:       true,
	}
}

// ExponentialBackoff creates an exponential backoff strategy
func ExponentialBackoff(initialDelay, maxDelay time.Duration, multiplier float64) BackoffStrategy {
	return BackoffStrategy{
		Type:         BackoffExponential,
		InitialDelay: initialDelay,
		MaxDelay:     maxDelay,
		Multiplier:   multiplier,
		Jitter:       true,
	}
}

// Retry condition sets

// DefaultRetryConditions returns a set of common retry conditions
func DefaultRetryConditions() []RetryCondition {
	return []RetryCondition{
		IsNetworkError,
		IsTemporaryError,
		IsTimeoutError,
		IsServerError,
	}
}

// NetworkErrorsOnly returns conditions that only retry on network errors
func NetworkErrorsOnly() []RetryCondition {
	return []RetryCondition{
		IsNetworkError,
		IsTimeoutError,
	}
}

// APIRetryConditions returns conditions suitable for API calls
func APIRetryConditions() []RetryCondition {
	return []RetryCondition{
		IsNetworkError,
		IsTemporaryError,
		IsTimeoutError,
		IsServerError,
		IsRateLimitError,
	}
}

// DatabaseRetryConditions returns conditions suitable for database operations
func DatabaseRetryConditions() []RetryCondition {
	return []RetryCondition{
		IsNetworkError,
		IsTemporaryError,
		IsTimeoutError,
		IsConnectionError,
	}
}

// FileSystemRetryConditions returns conditions for file system operations
func FileSystemRetryConditions() []RetryCondition {
	return []RetryCondition{
		IsTemporaryError,
		IsPermissionError,
	}
}

// Individual retry condition functions

// IsNetworkError checks if an error is a network-related error
func IsNetworkError(err error) bool {
	if err == nil {
		return false
	}

	// Check for network errors
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}

	// Check for specific network error types
	if errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.ENETUNREACH) ||
		errors.Is(err, syscall.EHOSTUNREACH) {
		return true
	}

	// Check error message for network-related keywords
	errMsg := strings.ToLower(err.Error())
	networkKeywords := []string{
		"connection refused",
		"connection reset",
		"network unreachable",
		"host unreachable",
		"no route to host",
		"connection timed out",
	}

	for _, keyword := range networkKeywords {
		if strings.Contains(errMsg, keyword) {
			return true
		}
	}

	return false
}

// IsTemporaryError checks if an error is temporary
func IsTemporaryError(err error) bool {
	if err == nil {
		return false
	}

	// Check for temporary interface
	type temporary interface {
		Temporary() bool
	}

	if tempErr, ok := err.(temporary); ok {
		return tempErr.Temporary()
	}

	// Check error message for temporary keywords
	errMsg := strings.ToLower(err.Error())
	tempKeywords := []string{
		"temporary",
		"try again",
		"resource temporarily unavailable",
	}

	for _, keyword := range tempKeywords {
		if strings.Contains(errMsg, keyword) {
			return true
		}
	}

	return false
}

// IsTimeoutError checks if an error is a timeout
func IsTimeoutError(err error) bool {
	if err == nil {
		return false
	}

	// Check for timeout interface
	type timeout interface {
		Timeout() bool
	}

	if timeoutErr, ok := err.(timeout); ok {
		return timeoutErr.Timeout()
	}

	// Check for context deadline exceeded
	if errors.Is(err, syscall.ETIMEDOUT) {
		return true
	}

	// Check error message
	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "timeout") ||
		strings.Contains(errMsg, "deadline exceeded") ||
		strings.Contains(errMsg, "timed out")
}

// IsServerError checks if an error is a server error (5xx HTTP status)
func IsServerError(err error) bool {
	if err == nil {
		return false
	}

	// Check for HTTP response errors
	errMsg := err.Error()
	if strings.Contains(errMsg, "500") ||
		strings.Contains(errMsg, "502") ||
		strings.Contains(errMsg, "503") ||
		strings.Contains(errMsg, "504") {
		return true
	}

	return false
}

// IsRateLimitError checks if an error is due to rate limiting
func IsRateLimitError(err error) bool {
	if err == nil {
		return false
	}

	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "rate limit") ||
		strings.Contains(errMsg, "429") ||
		strings.Contains(errMsg, "too many requests")
}

// IsConnectionError checks if an error is a connection error
func IsConnectionError(err error) bool {
	if err == nil {
		return false
	}

	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "connection") ||
		strings.Contains(errMsg, "connect")
}

// IsPermissionError checks if an error is a permission error
func IsPermissionError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM) {
		return true
	}

	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "permission") ||
		strings.Contains(errMsg, "access denied") ||
		strings.Contains(errMsg, "forbidden")
}

// HTTP status code retry conditions

// IsRetryableHTTPStatus checks if an HTTP status code is retryable
func IsRetryableHTTPStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusInternalServerError, // 500
		http.StatusBadGateway,                    // 502
		http.StatusServiceUnavailable,            // 503
		http.StatusGatewayTimeout,                // 504
		http.StatusInsufficientStorage,           // 507
		http.StatusNetworkAuthenticationRequired: // 511
		return true
	case http.StatusTooManyRequests: // 429
		return true
	default:
		return false
	}
}

// HTTPErrorRetryCondition creates a retry condition for HTTP errors
func HTTPErrorRetryCondition(err error) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()

	// Extract status code from error message
	if strings.Contains(errMsg, "500") ||
		strings.Contains(errMsg, "502") ||
		strings.Contains(errMsg, "503") ||
		strings.Contains(errMsg, "504") ||
		strings.Contains(errMsg, "429") {
		return true
	}

	return false
}

// Policy builder for custom configurations

// PolicyBuilder provides a fluent interface for building retry policies
type PolicyBuilder struct {
	policy Policy
}

// NewPolicyBuilder creates a new policy builder with default values
func NewPolicyBuilder() *PolicyBuilder {
	return &PolicyBuilder{
		policy: DefaultPolicy(),
	}
}

// WithMaxAttempts sets the maximum number of retry attempts
func (pb *PolicyBuilder) WithMaxAttempts(maxAttempts int) *PolicyBuilder {
	pb.policy.MaxAttempts = maxAttempts
	return pb
}

// WithBackoff sets the backoff strategy
func (pb *PolicyBuilder) WithBackoff(strategy BackoffStrategy) *PolicyBuilder {
	pb.policy.BackoffStrategy = strategy
	return pb
}

// WithTimeout sets the operation timeout
func (pb *PolicyBuilder) WithTimeout(timeout time.Duration) *PolicyBuilder {
	pb.policy.OperationTimeout = timeout
	return pb
}

// WithConditions sets the retry conditions
func (pb *PolicyBuilder) WithConditions(conditions []RetryCondition) *PolicyBuilder {
	pb.policy.RetryConditions = conditions
	return pb
}

// WithJitter enables or disables jitter
func (pb *PolicyBuilder) WithJitter(enabled bool) *PolicyBuilder {
	pb.policy.JitterEnabled = enabled
	return pb
}

// WithMaxRetryTime sets the maximum total retry time
func (pb *PolicyBuilder) WithMaxRetryTime(maxTime time.Duration) *PolicyBuilder {
	pb.policy.MaxRetryTime = maxTime
	return pb
}

// Build returns the configured policy
func (pb *PolicyBuilder) Build() Policy {
	return pb.policy
}
