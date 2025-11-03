package network

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// ResilienceHandler manages network outage handling and graceful degradation
type ResilienceHandler struct {
	mu              sync.RWMutex
	monitor         *Monitor
	recoveryManager *RecoveryManager
	isNetworkUp     bool
	lastOutage      time.Time
	outageCount     int
	config          ResilienceConfig
	logger          Logger
	ctx             context.Context
	cancel          context.CancelFunc

	// Callbacks for network state changes
	onNetworkDown func()
	onNetworkUp   func()
	onRecovery    func(duration time.Duration)
}

// ResilienceConfig configures network resilience behavior
type ResilienceConfig struct {
	// Network monitoring
	CheckInterval   time.Duration `json:"check_interval"`   // How often to check network status
	TimeoutDuration time.Duration `json:"timeout_duration"` // Network request timeout
	RetryAttempts   int           `json:"retry_attempts"`   // Number of retry attempts
	RetryDelay      time.Duration `json:"retry_delay"`      // Delay between retry attempts

	// Recovery settings
	RecoveryTimeout time.Duration `json:"recovery_timeout"` // Max time to wait for recovery
	GracefulTimeout time.Duration `json:"graceful_timeout"` // Time to wait before marking as down

	// Monitoring endpoints
	HealthCheckURLs []string `json:"health_check_urls"` // URLs to check for connectivity

	// Caching behavior during outages
	CacheRotationRate time.Duration `json:"cache_rotation_rate"` // How often to rotate cached content
	MaxCacheAge       time.Duration `json:"max_cache_age"`       // Maximum age for cached data

	// Alerting
	AlertThreshold int           `json:"alert_threshold"` // Number of failures before alert
	AlertCooldown  time.Duration `json:"alert_cooldown"`  // Cooldown period between alerts
}

// Logger interface for network resilience
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// NetworkStatus represents the current network state
type NetworkStatus struct {
	IsUp           bool          `json:"is_up"`
	LastChecked    time.Time     `json:"last_checked"`
	ResponseTime   time.Duration `json:"response_time"`
	FailureCount   int           `json:"failure_count"`
	LastError      string        `json:"last_error,omitempty"`
	OutageDuration time.Duration `json:"outage_duration"`
}

// NewResilienceHandler creates a new network resilience handler
func NewResilienceHandler(config ResilienceConfig, logger Logger) *ResilienceHandler {
	ctx, cancel := context.WithCancel(context.Background())

	handler := &ResilienceHandler{
		config:      config,
		logger:      logger,
		ctx:         ctx,
		cancel:      cancel,
		isNetworkUp: true, // Assume network is up initially
		lastOutage:  time.Time{},
		outageCount: 0,
	}

	// Create monitor and recovery manager
	handler.monitor = NewMonitor(config, logger)
	handler.recoveryManager = NewRecoveryManager(config, logger)

	return handler
}

// Start begins network monitoring and resilience handling
func (rh *ResilienceHandler) Start() error {
	rh.mu.Lock()
	defer rh.mu.Unlock()

	rh.logger.Info("Starting network resilience handler")

	// Start network monitor
	if err := rh.monitor.Start(rh.ctx); err != nil {
		return fmt.Errorf("failed to start network monitor: %v", err)
	}

	// Start recovery manager
	if err := rh.recoveryManager.Start(rh.ctx); err != nil {
		return fmt.Errorf("failed to start recovery manager: %v", err)
	}

	// Start main resilience loop
	go rh.resilienceLoop()

	rh.logger.Info("Network resilience handler started")
	return nil
}

// Stop stops the resilience handler
func (rh *ResilienceHandler) Stop() error {
	rh.mu.Lock()
	defer rh.mu.Unlock()

	rh.logger.Info("Stopping network resilience handler")

	// Cancel context to stop all goroutines
	rh.cancel()

	// Stop monitor and recovery manager
	if rh.monitor != nil {
		rh.monitor.Stop()
	}
	if rh.recoveryManager != nil {
		rh.recoveryManager.Stop()
	}

	rh.logger.Info("Network resilience handler stopped")
	return nil
}

// resilienceLoop is the main monitoring and recovery loop
func (rh *ResilienceHandler) resilienceLoop() {
	ticker := time.NewTicker(rh.config.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-rh.ctx.Done():
			return
		case <-ticker.C:
			rh.checkNetworkHealth()
		}
	}
}

// checkNetworkHealth performs a network health check
func (rh *ResilienceHandler) checkNetworkHealth() {
	status := rh.monitor.GetStatus()

	rh.mu.Lock()
	previousState := rh.isNetworkUp
	rh.isNetworkUp = status.IsUp
	rh.mu.Unlock()

	// Handle state transitions
	if previousState && !status.IsUp {
		// Network just went down
		rh.handleNetworkDown()
	} else if !previousState && status.IsUp {
		// Network just came back up
		rh.handleNetworkUp()
	}
}

// handleNetworkDown handles network outage
func (rh *ResilienceHandler) handleNetworkDown() {
	rh.mu.Lock()
	rh.lastOutage = time.Now()
	rh.outageCount++
	rh.mu.Unlock()

	rh.logger.Warn("Network outage detected (outage #%d)", rh.outageCount)

	// Trigger network down callback
	if rh.onNetworkDown != nil {
		rh.onNetworkDown()
	}

	// Start recovery process
	rh.recoveryManager.StartRecovery()

	// Enable graceful degradation mode
	rh.enableGracefulDegradation()
}

// handleNetworkUp handles network recovery
func (rh *ResilienceHandler) handleNetworkUp() {
	rh.mu.RLock()
	outageStart := rh.lastOutage
	rh.mu.RUnlock()

	outageDuration := time.Since(outageStart)

	rh.logger.Info("Network recovered after %v", outageDuration)

	// Trigger network up callback
	if rh.onNetworkUp != nil {
		rh.onNetworkUp()
	}

	// Trigger recovery callback
	if rh.onRecovery != nil {
		rh.onRecovery(outageDuration)
	}

	// Stop recovery process
	rh.recoveryManager.StopRecovery()

	// Disable graceful degradation mode
	rh.disableGracefulDegradation()
}

// enableGracefulDegradation enables degraded operation mode
func (rh *ResilienceHandler) enableGracefulDegradation() {
	rh.logger.Info("Enabling graceful degradation mode")

	// Implementation would:
	// 1. Switch to cached data rotation
	// 2. Reduce update frequency
	// 3. Display network status indicator
	// 4. Enable offline mode features
}

// disableGracefulDegradation disables degraded operation mode
func (rh *ResilienceHandler) disableGracefulDegradation() {
	rh.logger.Info("Disabling graceful degradation mode - returning to normal operation")

	// Implementation would:
	// 1. Resume normal data fetching
	// 2. Restore update frequency
	// 3. Clear network status indicators
	// 4. Re-sync with live data
}

// IsNetworkUp returns current network status
func (rh *ResilienceHandler) IsNetworkUp() bool {
	rh.mu.RLock()
	defer rh.mu.RUnlock()
	return rh.isNetworkUp
}

// GetStatus returns detailed network status
func (rh *ResilienceHandler) GetStatus() NetworkStatus {
	rh.mu.RLock()
	defer rh.mu.RUnlock()

	status := rh.monitor.GetStatus()

	var outageDuration time.Duration
	if !rh.isNetworkUp && !rh.lastOutage.IsZero() {
		outageDuration = time.Since(rh.lastOutage)
	}

	return NetworkStatus{
		IsUp:           rh.isNetworkUp,
		LastChecked:    status.LastChecked,
		ResponseTime:   status.ResponseTime,
		FailureCount:   status.FailureCount,
		LastError:      status.LastError,
		OutageDuration: outageDuration,
	}
}

// GetOutageCount returns the total number of outages
func (rh *ResilienceHandler) GetOutageCount() int {
	rh.mu.RLock()
	defer rh.mu.RUnlock()
	return rh.outageCount
}

// SetNetworkDownCallback sets the callback for network down events
func (rh *ResilienceHandler) SetNetworkDownCallback(callback func()) {
	rh.mu.Lock()
	defer rh.mu.Unlock()
	rh.onNetworkDown = callback
}

// SetNetworkUpCallback sets the callback for network up events
func (rh *ResilienceHandler) SetNetworkUpCallback(callback func()) {
	rh.mu.Lock()
	defer rh.mu.Unlock()
	rh.onNetworkUp = callback
}

// SetRecoveryCallback sets the callback for network recovery events
func (rh *ResilienceHandler) SetRecoveryCallback(callback func(duration time.Duration)) {
	rh.mu.Lock()
	defer rh.mu.Unlock()
	rh.onRecovery = callback
}

// TestConnectivity performs a manual connectivity test
func (rh *ResilienceHandler) TestConnectivity() error {
	rh.logger.Debug("Performing manual connectivity test")

	for _, url := range rh.config.HealthCheckURLs {
		if err := rh.testURL(url); err == nil {
			rh.logger.Debug("Connectivity test passed for %s", url)
			return nil
		}
	}

	return fmt.Errorf("all connectivity tests failed")
}

// testURL tests connectivity to a specific URL
func (rh *ResilienceHandler) testURL(url string) error {
	client := &http.Client{
		Timeout: rh.config.TimeoutDuration,
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout: rh.config.TimeoutDuration,
			}).DialContext,
		},
	}

	req, err := http.NewRequestWithContext(rh.ctx, "HEAD", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return nil
	}

	return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
}

// DefaultResilienceConfig returns default resilience configuration
func DefaultResilienceConfig() ResilienceConfig {
	return ResilienceConfig{
		CheckInterval:   30 * time.Second,
		TimeoutDuration: 10 * time.Second,
		RetryAttempts:   3,
		RetryDelay:      5 * time.Second,
		RecoveryTimeout: 2 * time.Minute,
		GracefulTimeout: 30 * time.Second,
		HealthCheckURLs: []string{
			"https://statsapi.mlb.com",
			"https://www.mlb.com",
			"https://httpbin.org/status/200",
		},
		CacheRotationRate: 60 * time.Second,
		MaxCacheAge:       10 * time.Minute,
		AlertThreshold:    3,
		AlertCooldown:     5 * time.Minute,
	}
}
