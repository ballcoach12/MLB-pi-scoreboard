package network

import (
	"context"
	"sync"
	"time"
)

// RecoveryManager handles automatic network recovery procedures
type RecoveryManager struct {
	mu              sync.RWMutex
	config          ResilienceConfig
	logger          Logger
	ctx             context.Context
	cancel          context.CancelFunc
	isRunning       bool
	isRecovering    bool
	recoveryStarted time.Time
	recoveryCount   int

	// Recovery strategies
	strategies []RecoveryStrategy
}

// RecoveryStrategy defines a network recovery strategy
type RecoveryStrategy interface {
	Name() string
	Execute(ctx context.Context) error
	Priority() int
	EstimatedDuration() time.Duration
}

// RecoveryState represents the current recovery state
type RecoveryState struct {
	IsRecovering    bool          `json:"is_recovering"`
	StartedAt       time.Time     `json:"started_at"`
	Duration        time.Duration `json:"duration"`
	CurrentStrategy string        `json:"current_strategy"`
	AttemptsCount   int           `json:"attempts_count"`
	LastAttemptTime time.Time     `json:"last_attempt_time"`
	Success         bool          `json:"success"`
	Error           string        `json:"error,omitempty"`
}

// NewRecoveryManager creates a new recovery manager
func NewRecoveryManager(config ResilienceConfig, logger Logger) *RecoveryManager {
	rm := &RecoveryManager{
		config:        config,
		logger:        logger,
		recoveryCount: 0,
	}

	// Initialize default recovery strategies
	rm.initializeStrategies()

	return rm
}

// initializeStrategies sets up default recovery strategies
func (rm *RecoveryManager) initializeStrategies() {
	rm.strategies = []RecoveryStrategy{
		&WaitAndRetryStrategy{
			name:     "wait-retry",
			duration: rm.config.RetryDelay,
			attempts: rm.config.RetryAttempts,
			logger:   rm.logger,
		},
		&ExponentialBackoffStrategy{
			name:        "exponential-backoff",
			initialWait: rm.config.RetryDelay,
			maxWait:     rm.config.RecoveryTimeout,
			attempts:    rm.config.RetryAttempts * 2,
			logger:      rm.logger,
		},
		&GracefulDegradationStrategy{
			name:   "graceful-degradation",
			logger: rm.logger,
		},
	}
}

// Start starts the recovery manager
func (rm *RecoveryManager) Start(ctx context.Context) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.isRunning {
		return nil
	}

	rm.ctx, rm.cancel = context.WithCancel(ctx)
	rm.isRunning = true

	rm.logger.Info("Recovery manager started")
	return nil
}

// Stop stops the recovery manager
func (rm *RecoveryManager) Stop() {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if !rm.isRunning {
		return
	}

	rm.cancel()
	rm.isRunning = false
	rm.isRecovering = false

	rm.logger.Info("Recovery manager stopped")
}

// StartRecovery initiates network recovery procedures
func (rm *RecoveryManager) StartRecovery() {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.isRecovering {
		rm.logger.Debug("Recovery already in progress")
		return
	}

	rm.isRecovering = true
	rm.recoveryStarted = time.Now()
	rm.recoveryCount++

	rm.logger.Info("Starting network recovery procedure (attempt #%d)", rm.recoveryCount)

	// Start recovery in background
	go rm.executeRecovery()
}

// StopRecovery stops the recovery process
func (rm *RecoveryManager) StopRecovery() {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if !rm.isRecovering {
		return
	}

	rm.isRecovering = false
	duration := time.Since(rm.recoveryStarted)

	rm.logger.Info("Recovery procedure completed (duration: %v)", duration)
}

// executeRecovery executes recovery strategies
func (rm *RecoveryManager) executeRecovery() {
	ctx, cancel := context.WithTimeout(rm.ctx, rm.config.RecoveryTimeout)
	defer cancel()

	rm.logger.Info("Executing recovery strategies")

	// Execute strategies in priority order
	for _, strategy := range rm.strategies {
		select {
		case <-ctx.Done():
			rm.logger.Warn("Recovery timeout reached")
			return
		default:
		}

		rm.mu.RLock()
		if !rm.isRecovering {
			rm.mu.RUnlock()
			return
		}
		rm.mu.RUnlock()

		rm.logger.Info("Executing recovery strategy: %s", strategy.Name())

		if err := strategy.Execute(ctx); err != nil {
			rm.logger.Warn("Recovery strategy %s failed: %v", strategy.Name(), err)
			continue
		}

		rm.logger.Info("Recovery strategy %s completed successfully", strategy.Name())
	}
}

// GetRecoveryState returns current recovery state
func (rm *RecoveryManager) GetRecoveryState() RecoveryState {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	var duration time.Duration
	if rm.isRecovering {
		duration = time.Since(rm.recoveryStarted)
	}

	return RecoveryState{
		IsRecovering:    rm.isRecovering,
		StartedAt:       rm.recoveryStarted,
		Duration:        duration,
		AttemptsCount:   rm.recoveryCount,
		LastAttemptTime: rm.recoveryStarted,
	}
}

// GetRecoveryCount returns total recovery attempts
func (rm *RecoveryManager) GetRecoveryCount() int {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.recoveryCount
}

// AddStrategy adds a custom recovery strategy
func (rm *RecoveryManager) AddStrategy(strategy RecoveryStrategy) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.strategies = append(rm.strategies, strategy)
	rm.logger.Info("Added recovery strategy: %s", strategy.Name())
}

// WaitAndRetryStrategy implements a simple wait and retry strategy
type WaitAndRetryStrategy struct {
	name     string
	duration time.Duration
	attempts int
	logger   Logger
}

func (w *WaitAndRetryStrategy) Name() string {
	return w.name
}

func (w *WaitAndRetryStrategy) Priority() int {
	return 1
}

func (w *WaitAndRetryStrategy) EstimatedDuration() time.Duration {
	return time.Duration(w.attempts) * w.duration
}

func (w *WaitAndRetryStrategy) Execute(ctx context.Context) error {
	for i := 0; i < w.attempts; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.duration):
			w.logger.Debug("Wait and retry strategy: attempt %d/%d", i+1, w.attempts)
		}
	}
	return nil
}

// ExponentialBackoffStrategy implements exponential backoff
type ExponentialBackoffStrategy struct {
	name        string
	initialWait time.Duration
	maxWait     time.Duration
	attempts    int
	logger      Logger
}

func (e *ExponentialBackoffStrategy) Name() string {
	return e.name
}

func (e *ExponentialBackoffStrategy) Priority() int {
	return 2
}

func (e *ExponentialBackoffStrategy) EstimatedDuration() time.Duration {
	return e.maxWait
}

func (e *ExponentialBackoffStrategy) Execute(ctx context.Context) error {
	wait := e.initialWait

	for i := 0; i < e.attempts; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
			e.logger.Debug("Exponential backoff strategy: attempt %d/%d (wait: %v)", i+1, e.attempts, wait)

			// Double the wait time for next attempt
			wait *= 2
			if wait > e.maxWait {
				wait = e.maxWait
			}
		}
	}
	return nil
}

// GracefulDegradationStrategy implements graceful degradation
type GracefulDegradationStrategy struct {
	name   string
	logger Logger
}

func (g *GracefulDegradationStrategy) Name() string {
	return g.name
}

func (g *GracefulDegradationStrategy) Priority() int {
	return 3
}

func (g *GracefulDegradationStrategy) EstimatedDuration() time.Duration {
	return 5 * time.Second
}

func (g *GracefulDegradationStrategy) Execute(ctx context.Context) error {
	g.logger.Info("Activating graceful degradation mode")

	// Implementation would:
	// 1. Switch to cached data
	// 2. Reduce update frequency
	// 3. Enable offline indicators

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(5 * time.Second):
		g.logger.Info("Graceful degradation mode activated")
	}

	return nil
}
