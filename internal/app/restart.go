package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/config"
)

// RestartManager handles application restart coordination, particularly for configuration changes
type RestartManager struct {
	manager       *LifecycleManager
	configService *config.Service
	config        LifecycleConfig
	logger        Logger

	// State management
	ctx       context.Context
	cancel    context.CancelFunc
	mutex     sync.RWMutex
	isRunning bool

	// Configuration monitoring
	configWatcher    chan bool
	lastConfigChange time.Time
	restartPending   bool
	restartTimer     *time.Timer

	// Restart tracking
	restartCount    int
	lastRestartTime time.Time
	maxRestarts     int
	restartWindow   time.Duration
}

// RestartReason represents the reason for a restart
type RestartReason int

const (
	ReasonConfigChange RestartReason = iota
	ReasonHealthFailure
	ReasonSignal
	ReasonManual
	ReasonError
)

// RestartEvent represents a restart event
type RestartEvent struct {
	Time       time.Time     `json:"time"`
	Reason     RestartReason `json:"reason"`
	Message    string        `json:"message"`
	Successful bool          `json:"successful"`
	Duration   time.Duration `json:"duration"`
}

// NewRestartManager creates a new restart manager
func NewRestartManager(manager *LifecycleManager, config LifecycleConfig, logger Logger) *RestartManager {
	return &RestartManager{
		manager:       manager,
		configService: manager.configService,
		config:        config,
		logger:        logger,
		configWatcher: make(chan bool, 10),
		maxRestarts:   5,
		restartWindow: 5 * time.Minute,
	}
}

// Start starts the restart manager
func (rm *RestartManager) Start(ctx context.Context) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if rm.isRunning {
		return fmt.Errorf("restart manager already running")
	}

	rm.ctx, rm.cancel = context.WithCancel(ctx)

	// Start configuration monitoring if enabled (FR-021)
	if rm.config.ConfigWatchEnabled {
		if err := rm.startConfigWatcher(); err != nil {
			return fmt.Errorf("failed to start config watcher: %w", err)
		}
	}

	// Start restart coordination goroutine
	go rm.restartCoordinator()

	rm.isRunning = true
	rm.logger.Info("Restart manager started")

	return nil
}

// Stop stops the restart manager
func (rm *RestartManager) Stop() error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if !rm.isRunning {
		return nil
	}

	// Cancel context
	if rm.cancel != nil {
		rm.cancel()
	}

	// Cancel pending restart timer
	if rm.restartTimer != nil {
		rm.restartTimer.Stop()
		rm.restartTimer = nil
	}

	rm.isRunning = false
	rm.logger.Info("Restart manager stopped")

	return nil
}

// startConfigWatcher starts monitoring configuration changes
func (rm *RestartManager) startConfigWatcher() error {
	// Subscribe to configuration changes from the config service
	configChangeChan, err := rm.configService.Watch(rm.ctx)
	if err != nil {
		return fmt.Errorf("failed to watch config changes: %w", err)
	}

	// Start watching configuration files
	go func() {
		for {
			select {
			case config := <-configChangeChan:
				if config != nil {
					rm.handleConfigChange()
				}
			case <-rm.ctx.Done():
				return
			}
		}
	}()

	rm.logger.Info("Configuration change monitoring started (FR-021)")
	return nil
}

// handleConfigChange handles configuration file changes
func (rm *RestartManager) handleConfigChange() {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	rm.logger.Info("Configuration change detected")
	rm.lastConfigChange = time.Now()

	// Check if restart is already pending
	if rm.restartPending {
		rm.logger.Debug("Restart already pending, resetting timer")
		if rm.restartTimer != nil {
			rm.restartTimer.Stop()
		}
	}

	// Set restart pending
	rm.restartPending = true

	// Start or reset restart timer with delay (FR-021)
	rm.restartTimer = time.AfterFunc(rm.config.ConfigChangeDelay, func() {
		rm.triggerRestart(ReasonConfigChange, "Configuration file changed")
	})

	rm.logger.Info("Restart scheduled in %v due to configuration change", rm.config.ConfigChangeDelay)
}

// triggerRestart triggers an application restart
func (rm *RestartManager) triggerRestart(reason RestartReason, message string) {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	// Check restart limits
	if !rm.canRestart() {
		rm.logger.Error("Restart limit exceeded, ignoring restart request: %s", message)
		rm.restartPending = false
		return
	}

	rm.logger.Info("Triggering application restart: %s", message)

	startTime := time.Now()
	rm.restartCount++
	rm.lastRestartTime = startTime
	rm.restartPending = false

	// Create restart event
	event := RestartEvent{
		Time:    startTime,
		Reason:  reason,
		Message: message,
	}

	// Perform restart asynchronously
	go func() {
		err := rm.manager.Restart()

		event.Duration = time.Since(startTime)
		event.Successful = (err == nil)

		if err != nil {
			rm.logger.Error("Restart failed: %v", err)
		} else {
			rm.logger.Info("Restart completed successfully in %v", event.Duration)
		}

		// Log restart event
		rm.logRestartEvent(event)
	}()
}

// canRestart checks if a restart is allowed based on limits
func (rm *RestartManager) canRestart() bool {
	// Check if we're within the restart window
	if time.Since(rm.lastRestartTime) > rm.restartWindow {
		rm.restartCount = 0 // Reset counter if outside window
	}

	return rm.restartCount < rm.maxRestarts
}

// restartCoordinator coordinates restart operations
func (rm *RestartManager) restartCoordinator() {
	ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rm.checkRestartConditions()
		case <-rm.ctx.Done():
			return
		}
	}
}

// checkRestartConditions periodically checks if restart conditions are met
func (rm *RestartManager) checkRestartConditions() {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	// Check for stale restart timer
	if rm.restartPending && rm.restartTimer == nil {
		rm.logger.Warn("Restart pending but no timer found, clearing pending state")
		rm.restartPending = false
	}

	// Log restart status periodically
	if rm.restartCount > 0 {
		rm.logger.Debug("Restart status: %d/%d restarts in last %v",
			rm.restartCount, rm.maxRestarts, rm.restartWindow)
	}
}

// RequestRestart requests an application restart for the specified reason
func (rm *RestartManager) RequestRestart(reason RestartReason, message string) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if !rm.isRunning {
		return fmt.Errorf("restart manager not running")
	}

	rm.logger.Info("Restart requested: %s", message)

	// For immediate restart reasons (signals, manual), restart immediately
	switch reason {
	case ReasonSignal, ReasonManual, ReasonError:
		go func() {
			rm.triggerRestart(reason, message)
		}()
	case ReasonConfigChange:
		// Config changes use delayed restart
		rm.handleConfigChange()
	case ReasonHealthFailure:
		// Health failures get immediate restart
		go func() {
			rm.triggerRestart(reason, message)
		}()
	}

	return nil
}

// CancelPendingRestart cancels any pending restart
func (rm *RestartManager) CancelPendingRestart() {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if rm.restartPending && rm.restartTimer != nil {
		rm.restartTimer.Stop()
		rm.restartTimer = nil
		rm.restartPending = false
		rm.logger.Info("Pending restart cancelled")
	}
}

// GetStatus returns the current restart manager status
func (rm *RestartManager) GetStatus() map[string]interface{} {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	var nextRestart *time.Time
	if rm.restartPending && rm.restartTimer != nil {
		next := rm.lastConfigChange.Add(rm.config.ConfigChangeDelay)
		nextRestart = &next
	}

	return map[string]interface{}{
		"running":              rm.isRunning,
		"config_watch_enabled": rm.config.ConfigWatchEnabled,
		"restart_pending":      rm.restartPending,
		"next_restart":         nextRestart,
		"last_config_change":   rm.lastConfigChange,
		"restart_count":        rm.restartCount,
		"last_restart_time":    rm.lastRestartTime,
		"max_restarts":         rm.maxRestarts,
		"restart_window":       rm.restartWindow,
	}
}

// logRestartEvent logs a restart event
func (rm *RestartManager) logRestartEvent(event RestartEvent) {
	reasonStr := map[RestartReason]string{
		ReasonConfigChange:  "Configuration Change",
		ReasonHealthFailure: "Health Failure",
		ReasonSignal:        "Signal",
		ReasonManual:        "Manual",
		ReasonError:         "Error",
	}[event.Reason]

	if event.Successful {
		rm.logger.Info("Restart completed: %s (%s) in %v",
			reasonStr, event.Message, event.Duration)
	} else {
		rm.logger.Error("Restart failed: %s (%s) after %v",
			reasonStr, event.Message, event.Duration)
	}
}
