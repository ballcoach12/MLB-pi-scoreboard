package health

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Service represents the complete health monitoring service
type Service struct {
	monitor     *Monitor
	integration *ServiceIntegration
	collector   *ApplicationMetricsCollector
	handler     *EndpointsHandler
	server      *http.Server
	logger      Logger
	config      ServiceConfig
}

// ServiceConfig configures the health monitoring service
type ServiceConfig struct {
	Monitor    MonitorConfig `json:"monitor"`
	Server     ServerConfig  `json:"server"`
	MLBAPIUrl  string        `json:"mlb_api_url"`
	EnableHTTP bool          `json:"enable_http"`
}

// ServerConfig configures the health HTTP server
type ServerConfig struct {
	Port         int           `json:"port"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	Enabled      bool          `json:"enabled"`
}

// NewService creates a new health monitoring service
func NewService(config ServiceConfig, logger Logger) *Service {
	monitor := NewMonitor(config.Monitor, logger)
	integration := NewServiceIntegration(monitor, logger)
	collector := NewApplicationMetricsCollector(monitor, logger)
	handler := NewEndpointsHandler(monitor, logger)

	return &Service{
		monitor:     monitor,
		integration: integration,
		collector:   collector,
		handler:     handler,
		logger:      logger,
		config:      config,
	}
}

// Start starts the health monitoring service
func (s *Service) Start(ctx context.Context) error {
	s.logger.Info("Starting health monitoring service")

	// Start the monitor
	if err := s.monitor.Start(ctx); err != nil {
		return fmt.Errorf("failed to start health monitor: %w", err)
	}

	// Register system health checkers
	s.integration.RegisterAllSystemCheckers(s.config.MLBAPIUrl)

	// Start HTTP server if enabled
	if s.config.EnableHTTP && s.config.Server.Enabled {
		if err := s.startHTTPServer(); err != nil {
			s.logger.Error("Failed to start health HTTP server: %v", err)
			// Don't fail completely if HTTP server fails
		}
	}

	s.logger.Info("Health monitoring service started successfully")
	return nil
}

// Stop stops the health monitoring service
func (s *Service) Stop(ctx context.Context) error {
	s.logger.Info("Stopping health monitoring service")

	// Stop HTTP server
	if s.server != nil {
		shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		if err := s.server.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("Error shutting down health HTTP server: %v", err)
		}
	}

	// Stop monitor
	if err := s.monitor.Stop(); err != nil {
		return fmt.Errorf("failed to stop health monitor: %w", err)
	}

	s.logger.Info("Health monitoring service stopped")
	return nil
}

// GetMonitor returns the health monitor
func (s *Service) GetMonitor() *Monitor {
	return s.monitor
}

// GetCollector returns the metrics collector
func (s *Service) GetCollector() *ApplicationMetricsCollector {
	return s.collector
}

// GetHandler returns the HTTP endpoints handler
func (s *Service) GetHandler() *EndpointsHandler {
	return s.handler
}

// IsHealthy returns overall system health status
func (s *Service) IsHealthy() bool {
	return s.monitor.GetOverallHealth().IsHealthy
}

// GetHealthStatus returns detailed health status
func (s *Service) GetHealthStatus() HealthStatus {
	return s.monitor.GetOverallHealth()
}

// RegisterCustomChecker registers a custom health checker
func (s *Service) RegisterCustomChecker(checker HealthChecker) {
	s.monitor.RegisterHealthChecker(checker)
}

// AddAlertCallback adds an alert callback
func (s *Service) AddAlertCallback(callback AlertCallback) {
	s.monitor.AddAlertCallback(callback)
}

// startHTTPServer starts the health HTTP server
func (s *Service) startHTTPServer() error {
	mux := http.NewServeMux()
	s.handler.RegisterRoutes(mux)

	s.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.Server.Port),
		Handler:      mux,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
	}

	go func() {
		s.logger.Info("Starting health HTTP server on port %d", s.config.Server.Port)
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("Health HTTP server error: %v", err)
		}
	}()

	return nil
}

// DefaultServiceConfig returns default service configuration
func DefaultServiceConfig() ServiceConfig {
	return ServiceConfig{
		Monitor:    DefaultMonitorConfig(),
		MLBAPIUrl:  "https://statsapi.mlb.com/api",
		EnableHTTP: true,
		Server: ServerConfig{
			Port:         8080,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			Enabled:      true,
		},
	}
}

// Factory provides a factory for creating health monitoring services
type Factory struct {
	logger Logger
}

// NewFactory creates a new health service factory
func NewFactory(logger Logger) *Factory {
	return &Factory{
		logger: logger,
	}
}

// CreateService creates a health monitoring service with the given configuration
func (f *Factory) CreateService(config ServiceConfig) *Service {
	return NewService(config, f.logger)
}

// CreateServiceWithDefaults creates a health monitoring service with default configuration
func (f *Factory) CreateServiceWithDefaults() *Service {
	return NewService(DefaultServiceConfig(), f.logger)
}

// CreateServiceForMLBScoreboard creates a health monitoring service configured for MLB scoreboard
func (f *Factory) CreateServiceForMLBScoreboard(mlbAPIUrl string, port int) *Service {
	config := DefaultServiceConfig()
	config.MLBAPIUrl = mlbAPIUrl
	config.Server.Port = port

	// Adjust settings for MLB scoreboard specific needs
	config.Monitor.MetricsInterval = 30 * time.Second
	config.Monitor.HealthCheckInterval = 60 * time.Second
	config.Monitor.CPUThreshold = 70.0                 // Lower threshold for embedded systems
	config.Monitor.MemoryThreshold = 512 * 1024 * 1024 // 512MB threshold

	service := NewService(config, f.logger)

	// Add MLB scoreboard specific alert callbacks
	service.AddAlertCallback(func(alert Alert) {
		f.logger.Warn("Health Alert [%s]: %s", alert.Severity, alert.Message)
	})

	return service
}

// HealthServiceBuilder provides a builder pattern for health service configuration
type HealthServiceBuilder struct {
	config ServiceConfig
	logger Logger
}

// NewHealthServiceBuilder creates a new health service builder
func NewHealthServiceBuilder(logger Logger) *HealthServiceBuilder {
	return &HealthServiceBuilder{
		config: DefaultServiceConfig(),
		logger: logger,
	}
}

// WithMLBAPI configures MLB API monitoring
func (hsb *HealthServiceBuilder) WithMLBAPI(url string) *HealthServiceBuilder {
	hsb.config.MLBAPIUrl = url
	return hsb
}

// WithHTTPServer configures the HTTP server
func (hsb *HealthServiceBuilder) WithHTTPServer(port int, enabled bool) *HealthServiceBuilder {
	hsb.config.Server.Port = port
	hsb.config.Server.Enabled = enabled
	hsb.config.EnableHTTP = enabled
	return hsb
}

// WithMonitoringIntervals configures monitoring intervals
func (hsb *HealthServiceBuilder) WithMonitoringIntervals(metricsInterval, healthCheckInterval time.Duration) *HealthServiceBuilder {
	hsb.config.Monitor.MetricsInterval = metricsInterval
	hsb.config.Monitor.HealthCheckInterval = healthCheckInterval
	return hsb
}

// WithThresholds configures alert thresholds
func (hsb *HealthServiceBuilder) WithThresholds(cpuThreshold float64, memoryThreshold int64) *HealthServiceBuilder {
	hsb.config.Monitor.CPUThreshold = cpuThreshold
	hsb.config.Monitor.MemoryThreshold = memoryThreshold
	return hsb
}

// DisableFeatures disables specific monitoring features
func (hsb *HealthServiceBuilder) DisableFeatures(systemMetrics, serviceHealth, alerts bool) *HealthServiceBuilder {
	hsb.config.Monitor.EnableSystemMetrics = !systemMetrics
	hsb.config.Monitor.EnableServiceHealth = !serviceHealth
	hsb.config.Monitor.EnableAlerts = !alerts
	return hsb
}

// Build creates the health monitoring service
func (hsb *HealthServiceBuilder) Build() *Service {
	return NewService(hsb.config, hsb.logger)
}
