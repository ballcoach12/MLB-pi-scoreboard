package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/config"
	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/service/data"
	"mlb-led-scoreboard/internal/service/preferences"
	"mlb-led-scoreboard/internal/services/coordinator"
	"mlb-led-scoreboard/internal/services/scheduler"
)

// LifecycleManager manages the complete application lifecycle
type LifecycleManager struct {
	// Core services
	configService      *config.Service
	dataService        *data.Service
	displayService     *display.Service
	preferenceEngine   *preferences.Engine
	schedulerService   *scheduler.Service
	coordinatorService *coordinator.Service

	// Lifecycle configuration
	config LifecycleConfig
	logger Logger

	// State management
	ctx          context.Context
	cancel       context.CancelFunc
	mutex        sync.RWMutex
	isRunning    bool
	startTime    time.Time
	shutdownChan chan struct{}

	// Service management
	services      map[string]ManagedService
	startupOrder  []string
	shutdownOrder []string

	// Restart coordination
	restartManager *RestartManager
	signalHandler  *SignalHandler

	// Health monitoring
	healthChecks    map[string]HealthCheck
	lastHealthCheck time.Time
}

// LifecycleConfig defines lifecycle management configuration
type LifecycleConfig struct {
	// Startup configuration
	StartupTimeout      time.Duration `json:"startup_timeout"`       // SC-009: 60-second startup limit
	ServiceStartDelay   time.Duration `json:"service_start_delay"`   // Delay between service starts
	HealthCheckInterval time.Duration `json:"health_check_interval"` // How often to check service health

	// Shutdown configuration
	ShutdownTimeout    time.Duration `json:"shutdown_timeout"`     // Maximum time for graceful shutdown
	ServiceStopDelay   time.Duration `json:"service_stop_delay"`   // Delay between service stops
	ForceShutdownDelay time.Duration `json:"force_shutdown_delay"` // Time before force shutdown

	// Configuration monitoring
	ConfigWatchEnabled bool          `json:"config_watch_enabled"` // FR-021: Config change restart
	ConfigChangeDelay  time.Duration `json:"config_change_delay"`  // Delay before restart on config change

	// Health monitoring
	HealthCheckEnabled bool `json:"health_check_enabled"` // Enable continuous health monitoring
	UnhealthyThreshold int  `json:"unhealthy_threshold"`  // Consecutive failures before restart
	RecoveryAttempts   int  `json:"recovery_attempts"`    // Max restart attempts
}

// ManagedService represents a service managed by the lifecycle manager
type ManagedService struct {
	Name         string                      `json:"name"`
	Instance     interface{}                 `json:"-"`
	StartFunc    func(context.Context) error `json:"-"`
	StopFunc     func() error                `json:"-"`
	HealthCheck  func() bool                 `json:"-"`
	Dependencies []string                    `json:"dependencies"`
	Critical     bool                        `json:"critical"` // If true, failure causes system restart
	StartTime    time.Time                   `json:"start_time"`
	Status       ServiceStatus               `json:"status"`
	LastError    error                       `json:"-"`
}

// ServiceStatus represents the current status of a managed service
type ServiceStatus int

const (
	StatusStopped ServiceStatus = iota
	StatusStarting
	StatusRunning
	StatusStopping
	StatusFailed
	StatusRestarting
)

// HealthCheck represents a health check function
type HealthCheck func() bool

// Logger interface for lifecycle management
type Logger interface {
	Debug(format string, args ...interface{})
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

// DefaultLifecycleConfig returns default lifecycle configuration
func DefaultLifecycleConfig() LifecycleConfig {
	return LifecycleConfig{
		// Startup settings (SC-009: 60-second startup limit)
		StartupTimeout:      60 * time.Second,
		ServiceStartDelay:   2 * time.Second,
		HealthCheckInterval: 30 * time.Second,

		// Shutdown settings
		ShutdownTimeout:    30 * time.Second,
		ServiceStopDelay:   1 * time.Second,
		ForceShutdownDelay: 10 * time.Second,

		// Configuration monitoring (FR-021)
		ConfigWatchEnabled: true,
		ConfigChangeDelay:  5 * time.Second,

		// Health monitoring
		HealthCheckEnabled: true,
		UnhealthyThreshold: 3,
		RecoveryAttempts:   5,
	}
}

// NewLifecycleManager creates a new lifecycle manager
func NewLifecycleManager(
	configService *config.Service,
	dataService *data.Service,
	displayService *display.Service,
	preferenceEngine *preferences.Engine,
	schedulerService *scheduler.Service,
	coordinatorService *coordinator.Service,
	config LifecycleConfig,
	logger Logger,
) *LifecycleManager {

	manager := &LifecycleManager{
		configService:      configService,
		dataService:        dataService,
		displayService:     displayService,
		preferenceEngine:   preferenceEngine,
		schedulerService:   schedulerService,
		coordinatorService: coordinatorService,
		config:             config,
		logger:             logger,
		shutdownChan:       make(chan struct{}),
		services:           make(map[string]ManagedService),
		healthChecks:       make(map[string]HealthCheck),
	}

	// Initialize restart manager and signal handler
	manager.restartManager = NewRestartManager(manager, config, logger)
	manager.signalHandler = NewSignalHandler(manager, logger)

	// Register services in dependency order
	manager.registerServices()

	return manager
}

// registerServices registers all services with their dependencies and health checks
func (lm *LifecycleManager) registerServices() {
	// Register services in startup order (respecting dependencies)

	// 1. Configuration service (no dependencies)
	lm.registerService("config", ManagedService{
		Name:         "Configuration Service",
		Instance:     lm.configService,
		StartFunc:    func(ctx context.Context) error { return nil }, // Already initialized
		StopFunc:     func() error { return lm.configService.Close() },
		HealthCheck:  func() bool { return lm.configService.Get() != nil },
		Dependencies: []string{},
		Critical:     true,
	})

	// 2. Display service (depends on config)
	lm.registerService("display", ManagedService{
		Name:     "Display Service",
		Instance: lm.displayService,
		StartFunc: func(ctx context.Context) error {
			// Display service is initialized, not started with context
			return lm.displayService.Initialize()
		},
		StopFunc: func() error { return lm.displayService.Close() },
		HealthCheck: func() bool {
			// Check if display service is responsive
			return lm.displayService != nil && lm.displayService.GetDisplay() != nil
		},
		Dependencies: []string{"config"},
		Critical:     true,
	})

	// 3. Data service (depends on config)
	lm.registerService("data", ManagedService{
		Name:     "Data Service",
		Instance: lm.dataService,
		StartFunc: func(ctx context.Context) error {
			// Data service doesn't have explicit Start method, already initialized
			return nil
		},
		StopFunc: func() error {
			// Data service cleanup - clear cache
			lm.dataService.ClearCache()
			return nil
		},
		HealthCheck: func() bool {
			// Check if data service can provide data
			if lm.dataService == nil {
				return false
			}
			// Test by getting cache stats (simple check)
			stats := lm.dataService.GetCacheStats()
			return stats != nil
		},
		Dependencies: []string{"config"},
		Critical:     true,
	})

	// 4. Preference engine (depends on config)
	lm.registerService("preferences", ManagedService{
		Name:      "Preference Engine",
		Instance:  lm.preferenceEngine,
		StartFunc: func(ctx context.Context) error { return nil }, // No explicit start needed
		StopFunc:  func() error { return nil },                    // No explicit stop needed
		HealthCheck: func() bool {
			return lm.preferenceEngine != nil
		},
		Dependencies: []string{"config"},
		Critical:     false,
	})

	// 5. Coordinator service (depends on data service)
	lm.registerService("coordinator", ManagedService{
		Name:      "Data Update Coordinator",
		Instance:  lm.coordinatorService,
		StartFunc: func(ctx context.Context) error { return lm.coordinatorService.Start(ctx) },
		StopFunc:  func() error { return lm.coordinatorService.Stop() },
		HealthCheck: func() bool {
			return lm.coordinatorService != nil && lm.coordinatorService.IsHealthy()
		},
		Dependencies: []string{"data"},
		Critical:     true,
	})

	// 6. Scheduler service (depends on display, data, preferences, coordinator)
	lm.registerService("scheduler", ManagedService{
		Name:     "Game Rotation Scheduler",
		Instance: lm.schedulerService,
		StartFunc: func(ctx context.Context) error {
			prefs := scheduler.RotationPrefs{
				Mode:                scheduler.ModeAuto,
				DisplayDuration:     15 * time.Second,
				UpdateInterval:      10 * time.Second,
				FavoriteTeamsOnly:   false,
				PreferredMultiplier: 2.0,
			}
			return lm.schedulerService.Start(ctx, prefs)
		},
		StopFunc: func() error { return lm.schedulerService.Stop() },
		HealthCheck: func() bool {
			status := lm.schedulerService.GetStatus()
			if running, ok := status["running"].(bool); ok {
				return running
			}
			return false
		},
		Dependencies: []string{"display", "data", "preferences", "coordinator"},
		Critical:     true,
	})

	// Define startup and shutdown order
	lm.startupOrder = []string{"config", "display", "data", "preferences", "coordinator", "scheduler"}
	lm.shutdownOrder = []string{"scheduler", "coordinator", "preferences", "data", "display", "config"}

	// Register health checks
	for name, service := range lm.services {
		if service.HealthCheck != nil {
			lm.healthChecks[name] = service.HealthCheck
		}
	}
}

// registerService registers a service with the lifecycle manager
func (lm *LifecycleManager) registerService(name string, service ManagedService) {
	service.Status = StatusStopped
	lm.services[name] = service
}

// Start starts the application and all managed services
func (lm *LifecycleManager) Start(ctx context.Context) error {
	lm.mutex.Lock()
	defer lm.mutex.Unlock()

	if lm.isRunning {
		return fmt.Errorf("lifecycle manager already running")
	}

	lm.logger.Info("Starting MLB LED Scoreboard application...")
	lm.startTime = time.Now()

	// Create cancellable context with startup timeout
	startupCtx, cancel := context.WithTimeout(ctx, lm.config.StartupTimeout)
	defer cancel()

	// Set main context
	lm.ctx, lm.cancel = context.WithCancel(ctx)

	// Start signal handler
	if err := lm.signalHandler.Start(lm.ctx); err != nil {
		return fmt.Errorf("failed to start signal handler: %w", err)
	}

	// Start restart manager (for configuration watching)
	if lm.config.ConfigWatchEnabled {
		if err := lm.restartManager.Start(lm.ctx); err != nil {
			return fmt.Errorf("failed to start restart manager: %w", err)
		}
	}

	// Start services in dependency order
	for _, serviceName := range lm.startupOrder {
		if err := lm.startService(startupCtx, serviceName); err != nil {
			// Cleanup already started services
			lm.cleanup()
			return fmt.Errorf("failed to start service %s: %w", serviceName, err)
		}

		// Add delay between service starts
		time.Sleep(lm.config.ServiceStartDelay)
	}

	// Start health monitoring
	if lm.config.HealthCheckEnabled {
		go lm.healthMonitor(lm.ctx)
	}

	lm.isRunning = true

	startupDuration := time.Since(lm.startTime)
	lm.logger.Info("Application started successfully in %v", startupDuration)

	// Validate startup time requirement (SC-009)
	if startupDuration > lm.config.StartupTimeout {
		lm.logger.Warn("Startup time %v exceeded limit %v (SC-009)",
			startupDuration, lm.config.StartupTimeout)
	} else {
		lm.logger.Info("Startup time %v within %v limit (SC-009)",
			startupDuration, lm.config.StartupTimeout)
	}

	return nil
}

// startService starts a specific service and its dependencies
func (lm *LifecycleManager) startService(ctx context.Context, serviceName string) error {
	service, exists := lm.services[serviceName]
	if !exists {
		return fmt.Errorf("service %s not found", serviceName)
	}

	// Check if already running
	if service.Status == StatusRunning {
		return nil
	}

	// Start dependencies first
	for _, dep := range service.Dependencies {
		if err := lm.startService(ctx, dep); err != nil {
			return fmt.Errorf("failed to start dependency %s for %s: %w", dep, serviceName, err)
		}
	}

	lm.logger.Info("Starting service: %s", service.Name)

	// Update service status
	service.Status = StatusStarting
	service.StartTime = time.Now()
	lm.services[serviceName] = service

	// Start the service
	if err := service.StartFunc(ctx); err != nil {
		service.Status = StatusFailed
		service.LastError = err
		lm.services[serviceName] = service
		return fmt.Errorf("service %s failed to start: %w", service.Name, err)
	}

	// Update status to running
	service.Status = StatusRunning
	service.LastError = nil
	lm.services[serviceName] = service

	lm.logger.Info("Service started successfully: %s", service.Name)
	return nil
}

// Stop stops the application and all managed services gracefully
func (lm *LifecycleManager) Stop() error {
	lm.mutex.Lock()
	defer lm.mutex.Unlock()

	if !lm.isRunning {
		return nil
	}

	lm.logger.Info("Stopping MLB LED Scoreboard application...")

	// Signal shutdown
	close(lm.shutdownChan)

	// Cancel context to stop all background operations
	if lm.cancel != nil {
		lm.cancel()
	}

	// Stop services in reverse dependency order
	lm.cleanup()

	lm.isRunning = false
	lm.logger.Info("Application stopped successfully")

	return nil
}

// cleanup stops all services in reverse order
func (lm *LifecycleManager) cleanup() {
	for _, serviceName := range lm.shutdownOrder {
		if err := lm.stopService(serviceName); err != nil {
			lm.logger.Error("Failed to stop service %s: %v", serviceName, err)
		}

		// Add delay between service stops
		time.Sleep(lm.config.ServiceStopDelay)
	}
}

// stopService stops a specific service
func (lm *LifecycleManager) stopService(serviceName string) error {
	service, exists := lm.services[serviceName]
	if !exists {
		return fmt.Errorf("service %s not found", serviceName)
	}

	if service.Status == StatusStopped || service.Status == StatusStopping {
		return nil
	}

	lm.logger.Info("Stopping service: %s", service.Name)

	// Update status
	service.Status = StatusStopping
	lm.services[serviceName] = service

	// Stop the service
	if err := service.StopFunc(); err != nil {
		lm.logger.Error("Error stopping service %s: %v", service.Name, err)
		service.Status = StatusFailed
		service.LastError = err
	} else {
		service.Status = StatusStopped
		service.LastError = nil
	}

	lm.services[serviceName] = service
	return service.LastError
}

// Restart restarts the entire application
func (lm *LifecycleManager) Restart() error {
	lm.logger.Info("Restarting application...")

	// Stop application
	if err := lm.Stop(); err != nil {
		lm.logger.Error("Error during shutdown for restart: %v", err)
	}

	// Wait a moment before restarting
	time.Sleep(2 * time.Second)

	// Start application
	ctx := context.Background()
	return lm.Start(ctx)
}

// healthMonitor continuously monitors service health
func (lm *LifecycleManager) healthMonitor(ctx context.Context) {
	ticker := time.NewTicker(lm.config.HealthCheckInterval)
	defer ticker.Stop()

	unhealthyCount := make(map[string]int)

	for {
		select {
		case <-ticker.C:
			lm.performHealthChecks(unhealthyCount)
		case <-ctx.Done():
			return
		}
	}
}

// performHealthChecks performs health checks on all services
func (lm *LifecycleManager) performHealthChecks(unhealthyCount map[string]int) {
	lm.lastHealthCheck = time.Now()

	for serviceName, healthCheck := range lm.healthChecks {
		service := lm.services[serviceName]

		if service.Status != StatusRunning {
			continue
		}

		isHealthy := healthCheck()

		if !isHealthy {
			unhealthyCount[serviceName]++
			lm.logger.Warn("Service %s failed health check (%d/%d)",
				service.Name, unhealthyCount[serviceName], lm.config.UnhealthyThreshold)

			// Check if threshold exceeded
			if unhealthyCount[serviceName] >= lm.config.UnhealthyThreshold {
				lm.logger.Error("Service %s exceeded unhealthy threshold, triggering restart", service.Name)

				if service.Critical {
					// Critical service failure triggers full restart
					go lm.Restart()
				} else {
					// Non-critical service, try to restart just this service
					go lm.restartService(serviceName)
				}

				unhealthyCount[serviceName] = 0 // Reset counter
			}
		} else {
			// Reset counter on successful health check
			unhealthyCount[serviceName] = 0
		}
	}
}

// restartService restarts a specific service
func (lm *LifecycleManager) restartService(serviceName string) error {
	lm.logger.Info("Restarting service: %s", serviceName)

	// Stop service
	if err := lm.stopService(serviceName); err != nil {
		lm.logger.Error("Failed to stop service %s for restart: %v", serviceName, err)
	}

	// Wait a moment
	time.Sleep(lm.config.ServiceStopDelay)

	// Start service
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return lm.startService(ctx, serviceName)
}

// GetStatus returns the current status of the application and all services
func (lm *LifecycleManager) GetStatus() map[string]interface{} {
	lm.mutex.RLock()
	defer lm.mutex.RUnlock()

	status := map[string]interface{}{
		"running":           lm.isRunning,
		"start_time":        lm.startTime,
		"uptime":            time.Since(lm.startTime),
		"last_health_check": lm.lastHealthCheck,
		"services":          make(map[string]interface{}),
	}

	for name, service := range lm.services {
		status["services"].(map[string]interface{})[name] = map[string]interface{}{
			"name":       service.Name,
			"status":     service.Status,
			"start_time": service.StartTime,
			"critical":   service.Critical,
			"last_error": service.LastError,
		}
	}

	return status
}

// IsRunning returns true if the application is running
func (lm *LifecycleManager) IsRunning() bool {
	lm.mutex.RLock()
	defer lm.mutex.RUnlock()
	return lm.isRunning
}

// WaitForShutdown waits for the application to be shut down
func (lm *LifecycleManager) WaitForShutdown() <-chan struct{} {
	return lm.shutdownChan
}
