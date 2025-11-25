package ws

import (
	"math"
	"math/rand"
	"time"
)

// ReconnectPolicy defines the strategy for WebSocket reconnection attempts
type ReconnectPolicy struct {
	InitialDelay time.Duration // First retry delay
	MaxDelay     time.Duration // Maximum delay cap
	Multiplier   float64       // Backoff multiplier
	JitterFactor float64       // Random jitter (0.0 to 1.0)
	MaxAttempts  int           // Maximum reconnection attempts (0 = unlimited)
}

// DefaultReconnectPolicy returns recommended reconnection settings
func DefaultReconnectPolicy() ReconnectPolicy {
	return ReconnectPolicy{
		InitialDelay: 1 * time.Second,
		MaxDelay:     30 * time.Second,
		Multiplier:   2.0,
		JitterFactor: 0.2,
		MaxAttempts:  0, // Unlimited
	}
}

// BackoffStrategy calculates exponential backoff with jitter
type BackoffStrategy struct {
	policy   ReconnectPolicy
	attempt  int
	lastWait time.Duration
}

// NewBackoffStrategy creates a backoff strategy with the given policy
func NewBackoffStrategy(policy ReconnectPolicy) *BackoffStrategy {
	return &BackoffStrategy{
		policy:   policy,
		attempt:  0,
		lastWait: 0,
	}
}

// NextDelay calculates the next reconnection delay with exponential backoff and jitter
func (bs *BackoffStrategy) NextDelay() time.Duration {
	bs.attempt++

	// Calculate exponential backoff
	delay := float64(bs.policy.InitialDelay) * math.Pow(bs.policy.Multiplier, float64(bs.attempt-1))

	// Apply maximum delay cap
	if delay > float64(bs.policy.MaxDelay) {
		delay = float64(bs.policy.MaxDelay)
	}

	// Add random jitter to prevent thundering herd
	if bs.policy.JitterFactor > 0 {
		jitter := delay * bs.policy.JitterFactor * (rand.Float64()*2 - 1) // -jitter to +jitter
		delay += jitter

		// Ensure non-negative
		if delay < 0 {
			delay = 0
		}
	}

	bs.lastWait = time.Duration(delay)
	return bs.lastWait
}

// ShouldRetry checks if another reconnection attempt should be made
func (bs *BackoffStrategy) ShouldRetry() bool {
	if bs.policy.MaxAttempts == 0 {
		return true // Unlimited attempts
	}
	return bs.attempt < bs.policy.MaxAttempts
}

// Reset clears the backoff state (call on successful connection)
func (bs *BackoffStrategy) Reset() {
	bs.attempt = 0
	bs.lastWait = 0
}

// GetAttempt returns the current attempt number (1-indexed)
func (bs *BackoffStrategy) GetAttempt() int {
	return bs.attempt
}

// GetLastWait returns the last calculated wait duration
func (bs *BackoffStrategy) GetLastWait() time.Duration {
	return bs.lastWait
}

// AggressiveReconnectPolicy returns a policy for low-latency scenarios
func AggressiveReconnectPolicy() ReconnectPolicy {
	return ReconnectPolicy{
		InitialDelay: 500 * time.Millisecond,
		MaxDelay:     10 * time.Second,
		Multiplier:   1.5,
		JitterFactor: 0.1,
		MaxAttempts:  10,
	}
}

// ConservativeReconnectPolicy returns a policy for bandwidth-constrained scenarios
func ConservativeReconnectPolicy() ReconnectPolicy {
	return ReconnectPolicy{
		InitialDelay: 5 * time.Second,
		MaxDelay:     5 * time.Minute,
		Multiplier:   2.5,
		JitterFactor: 0.3,
		MaxAttempts:  5,
	}
}
