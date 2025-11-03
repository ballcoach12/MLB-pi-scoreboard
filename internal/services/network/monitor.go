package network

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"
)

// Monitor handles network connectivity monitoring
type Monitor struct {
	mu        sync.RWMutex
	config    ResilienceConfig
	logger    Logger
	ctx       context.Context
	cancel    context.CancelFunc
	status    NetworkStatus
	client    *http.Client
	isRunning bool
}

// NewMonitor creates a new network monitor
func NewMonitor(config ResilienceConfig, logger Logger) *Monitor {
	return &Monitor{
		config: config,
		logger: logger,
		status: NetworkStatus{
			IsUp:        true, // Assume up initially
			LastChecked: time.Now(),
		},
		client: &http.Client{
			Timeout: config.TimeoutDuration,
			Transport: &http.Transport{
				DialContext: (&net.Dialer{
					Timeout: config.TimeoutDuration,
				}).DialContext,
				MaxIdleConns:       10,
				IdleConnTimeout:    30 * time.Second,
				DisableCompression: true,
			},
		},
	}
}

// Start begins network monitoring
func (m *Monitor) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.isRunning {
		return nil
	}

	m.ctx, m.cancel = context.WithCancel(ctx)
	m.isRunning = true

	// Start monitoring goroutine
	go m.monitorLoop()

	m.logger.Info("Network monitor started")
	return nil
}

// Stop stops the network monitor
func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.isRunning {
		return
	}

	m.cancel()
	m.isRunning = false

	m.logger.Info("Network monitor stopped")
}

// monitorLoop is the main monitoring loop
func (m *Monitor) monitorLoop() {
	ticker := time.NewTicker(m.config.CheckInterval)
	defer ticker.Stop()

	// Perform initial check
	m.performHealthCheck()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.performHealthCheck()
		}
	}
}

// performHealthCheck performs a connectivity health check
func (m *Monitor) performHealthCheck() {
	startTime := time.Now()

	m.logger.Debug("Performing network health check")

	success := false
	var lastError string

	// Try each health check URL
	for _, url := range m.config.HealthCheckURLs {
		if err := m.checkURL(url); err == nil {
			success = true
			break
		} else {
			lastError = err.Error()
			m.logger.Debug("Health check failed for %s: %v", url, err)
		}
	}

	responseTime := time.Since(startTime)

	// Update status
	m.mu.Lock()
	m.status.LastChecked = time.Now()
	m.status.ResponseTime = responseTime

	if success {
		if !m.status.IsUp {
			m.logger.Info("Network connectivity restored (response time: %v)", responseTime)
		}
		m.status.IsUp = true
		m.status.FailureCount = 0
		m.status.LastError = ""
	} else {
		if m.status.IsUp {
			m.logger.Warn("Network connectivity lost: %s", lastError)
		}
		m.status.IsUp = false
		m.status.FailureCount++
		m.status.LastError = lastError
	}
	m.mu.Unlock()

	if success {
		m.logger.Debug("Network health check passed (response time: %v)", responseTime)
	} else {
		m.logger.Debug("Network health check failed after %d attempts", len(m.config.HealthCheckURLs))
	}
}

// checkURL performs a health check on a specific URL
func (m *Monitor) checkURL(url string) error {
	req, err := http.NewRequestWithContext(m.ctx, "HEAD", url, nil)
	if err != nil {
		return err
	}

	// Set a reasonable User-Agent
	req.Header.Set("User-Agent", "MLB-LED-Scoreboard/1.0 (Network Monitor)")

	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Consider 2xx and 3xx status codes as success
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return nil
	}

	return http.ErrServerClosed // Use as generic error
}

// GetStatus returns current network status
func (m *Monitor) GetStatus() NetworkStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return a copy to avoid race conditions
	return NetworkStatus{
		IsUp:         m.status.IsUp,
		LastChecked:  m.status.LastChecked,
		ResponseTime: m.status.ResponseTime,
		FailureCount: m.status.FailureCount,
		LastError:    m.status.LastError,
	}
}

// IsRunning returns whether the monitor is currently running
func (m *Monitor) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.isRunning
}

// ForceCheck performs an immediate health check
func (m *Monitor) ForceCheck() NetworkStatus {
	m.performHealthCheck()
	return m.GetStatus()
}

// GetFailureRate returns the current failure rate
func (m *Monitor) GetFailureRate() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.status.FailureCount == 0 {
		return 0.0
	}

	// Simple failure rate calculation - could be enhanced with time windows
	return float64(m.status.FailureCount) / 100.0
}

// GetAverageResponseTime returns average response time (simplified)
func (m *Monitor) GetAverageResponseTime() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// For now, just return the last response time
	// Could be enhanced with rolling average
	return m.status.ResponseTime
}

// UpdateConfig updates the monitor configuration
func (m *Monitor) UpdateConfig(config ResilienceConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.config = config

	// Update HTTP client timeout
	m.client.Timeout = config.TimeoutDuration

	m.logger.Info("Network monitor configuration updated")
}
