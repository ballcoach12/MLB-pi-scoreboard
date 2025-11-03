package coordinator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/service/data"
)

// Service implements the CoordinatorService interface for managing data updates
type Service struct {
	// Core dependencies
	dataService *data.Service
	logger      Logger

	// Configuration
	config CoordinatorConfig

	// State management
	ctx       context.Context
	cancel    context.CancelFunc
	mutex     sync.RWMutex
	isRunning bool
	isPaused  bool

	// Update coordination
	updateManager   *UpdateManager
	syncCoordinator *SyncCoordinator
	updateQueue     chan UpdateRequest
	resultQueue     chan UpdateResult
	errorQueue      chan UpdateError

	// Data state tracking
	lastUpdates map[string]time.Time
	updateStats map[string]UpdateStats
	failures    map[string]int

	// Goroutine management
	workerPool chan struct{}
	workerWg   sync.WaitGroup
	stopChan   chan struct{}
}

// CoordinatorConfig defines configuration for the coordinator service
type CoordinatorConfig struct {
	// Update intervals for different data types
	Intervals UpdateIntervals `json:"intervals"`

	// Retry and error handling configuration
	Retry RetryConfig `json:"retry"`

	// Performance and resource configuration
	Performance PerformanceConfig `json:"performance"`

	// Synchronization settings
	Sync SyncConfig `json:"sync"`
}

// UpdateIntervals defines update frequencies for different data types
type UpdateIntervals struct {
	LiveGames time.Duration `json:"live_games"` // Live game updates (10 seconds)
	Pregame   time.Duration `json:"pregame"`    // Pregame info updates (1 minute)
	Standings time.Duration `json:"standings"`  // Division standings (5 minutes)
	News      time.Duration `json:"news"`       // News updates (10 minutes)
	Weather   time.Duration `json:"weather"`    // Weather updates (15 minutes)
	Config    time.Duration `json:"config"`     // Configuration checks (30 seconds)
}

// RetryConfig defines retry behavior for failed updates
type RetryConfig struct {
	MaxRetries       int           `json:"max_retries"`       // Maximum retry attempts per update
	InitialDelay     time.Duration `json:"initial_delay"`     // Initial retry delay
	MaxDelay         time.Duration `json:"max_delay"`         // Maximum retry delay
	BackoffFactor    float64       `json:"backoff_factor"`    // Exponential backoff multiplier
	FailureThreshold int           `json:"failure_threshold"` // Consecutive failures before backing off
	CooldownPeriod   time.Duration `json:"cooldown_period"`   // Cooldown after failure threshold
}

// PerformanceConfig defines performance and resource limits
type PerformanceConfig struct {
	MaxWorkers     int           `json:"max_workers"`      // Maximum concurrent update workers
	QueueSize      int           `json:"queue_size"`       // Update queue buffer size
	UpdateTimeout  time.Duration `json:"update_timeout"`   // Maximum time per update operation
	BatchSize      int           `json:"batch_size"`       // Number of operations to batch
	RateLimitDelay time.Duration `json:"rate_limit_delay"` // Delay between API calls
}

// SyncConfig defines synchronization behavior
type SyncConfig struct {
	CoordinatedTypes []string            `json:"coordinated_types"` // Data types to coordinate together
	SyncInterval     time.Duration       `json:"sync_interval"`     // How often to perform coordinated updates
	StaggerDelay     time.Duration       `json:"stagger_delay"`     // Delay between synchronized operations
	DependencyMap    map[string][]string `json:"dependency_map"`    // Update dependencies
}

// UpdateRequest represents a data update request
type UpdateRequest struct {
	Type      string                 `json:"type"`      // Type of update (live_games, standings, etc.)
	Priority  int                    `json:"priority"`  // Update priority (1-10, higher = more important)
	Context   context.Context        `json:"-"`         // Request context
	Callback  UpdateCallback         `json:"-"`         // Callback function for the update
	Data      map[string]interface{} `json:"data"`      // Additional data for the update
	Timestamp time.Time              `json:"timestamp"` // When the request was created
	Retries   int                    `json:"retries"`   // Number of retries attempted
	Source    string                 `json:"source"`    // Source that requested the update
}

// UpdateResult represents the result of an update operation
type UpdateResult struct {
	Request   UpdateRequest `json:"request"`   // Original request
	Success   bool          `json:"success"`   // Whether update succeeded
	Data      interface{}   `json:"data"`      // Updated data (if successful)
	Duration  time.Duration `json:"duration"`  // Time taken for update
	Error     error         `json:"error"`     // Error (if failed)
	Timestamp time.Time     `json:"timestamp"` // When update completed
	Fresh     bool          `json:"fresh"`     // Whether data is from live source
	CacheHit  bool          `json:"cache_hit"` // Whether data came from cache
}

// UpdateError represents an update error with context
type UpdateError struct {
	Type      string        `json:"type"`      // Update type that failed
	Error     error         `json:"error"`     // The actual error
	Request   UpdateRequest `json:"request"`   // Original request
	Timestamp time.Time     `json:"timestamp"` // When error occurred
	Retryable bool          `json:"retryable"` // Whether error is retryable
	Severity  ErrorSeverity `json:"severity"`  // Error severity level
}

// UpdateStats tracks statistics for update operations
type UpdateStats struct {
	TotalRequests       int64         `json:"total_requests"`       // Total update requests
	SuccessfulUpdates   int64         `json:"successful_updates"`   // Successful updates
	FailedUpdates       int64         `json:"failed_updates"`       // Failed updates
	AverageDuration     time.Duration `json:"average_duration"`     // Average update duration
	LastUpdate          time.Time     `json:"last_update"`          // Last successful update
	LastError           time.Time     `json:"last_error"`           // Last error timestamp
	ConsecutiveFailures int           `json:"consecutive_failures"` // Consecutive failure count
}

// UpdateCallback represents a function that performs the actual data update
type UpdateCallback func(ctx context.Context) (interface{}, error)

// ErrorSeverity defines the severity level of update errors
type ErrorSeverity int

const (
	ErrorSeverityLow ErrorSeverity = iota
	ErrorSeverityMedium
	ErrorSeverityHigh
	ErrorSeverityCritical
)

// Logger interface for coordinator logging
type Logger interface {
	Debug(format string, args ...interface{})
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

// DefaultCoordinatorConfig returns default coordinator configuration
func DefaultCoordinatorConfig() CoordinatorConfig {
	return CoordinatorConfig{
		Intervals: UpdateIntervals{
			LiveGames: 10 * time.Second, // FR-003: 10-second update intervals for live games
			Pregame:   1 * time.Minute,
			Standings: 5 * time.Minute,
			News:      10 * time.Minute,
			Weather:   15 * time.Minute,
			Config:    30 * time.Second,
		},
		Retry: RetryConfig{
			MaxRetries:       3,
			InitialDelay:     1 * time.Second,
			MaxDelay:         30 * time.Second,
			BackoffFactor:    2.0,
			FailureThreshold: 5,
			CooldownPeriod:   5 * time.Minute,
		},
		Performance: PerformanceConfig{
			MaxWorkers:     5, // FR-029: Goroutines for coordination
			QueueSize:      100,
			UpdateTimeout:  30 * time.Second,
			BatchSize:      10,
			RateLimitDelay: 100 * time.Millisecond,
		},
		Sync: SyncConfig{
			CoordinatedTypes: []string{"live_games", "pregame", "standings"},
			SyncInterval:     30 * time.Second,
			StaggerDelay:     200 * time.Millisecond,
			DependencyMap: map[string][]string{
				"pregame": {"live_games"}, // Pregame updates depend on game data
				"news":    {"live_games"}, // News can reference current games
			},
		},
	}
}

// NewService creates a new coordinator service
func NewService(dataService *data.Service, logger Logger, config CoordinatorConfig) *Service {
	service := &Service{
		dataService: dataService,
		logger:      logger,
		config:      config,

		// Initialize state tracking
		lastUpdates: make(map[string]time.Time),
		updateStats: make(map[string]UpdateStats),
		failures:    make(map[string]int),

		// Initialize channels
		updateQueue: make(chan UpdateRequest, config.Performance.QueueSize),
		resultQueue: make(chan UpdateResult, config.Performance.QueueSize),
		errorQueue:  make(chan UpdateError, config.Performance.QueueSize/2),
		stopChan:    make(chan struct{}),

		// Initialize worker pool
		workerPool: make(chan struct{}, config.Performance.MaxWorkers),
	}

	// Initialize sub-components
	service.updateManager = NewUpdateManager(service, config)
	service.syncCoordinator = NewSyncCoordinator(service, config.Sync)

	return service
}

// Start begins coordinated data update operations
func (s *Service) Start(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.isRunning {
		return nil
	}

	s.logger.Info("Starting data update coordinator")

	// Create cancellable context
	s.ctx, s.cancel = context.WithCancel(ctx)

	// Start update manager
	if err := s.updateManager.Start(s.ctx); err != nil {
		return fmt.Errorf("failed to start update manager: %w", err)
	}

	// Start sync coordinator
	if err := s.syncCoordinator.Start(s.ctx); err != nil {
		return fmt.Errorf("failed to start sync coordinator: %w", err)
	}

	// Start worker goroutines
	for i := 0; i < s.config.Performance.MaxWorkers; i++ {
		s.workerWg.Add(1)
		go s.updateWorker()
	}

	// Start result processor
	s.workerWg.Add(1)
	go s.resultProcessor()

	// Start error handler
	s.workerWg.Add(1)
	go s.errorHandler()

	s.isRunning = true
	s.logger.Info("Data update coordinator started with %d workers", s.config.Performance.MaxWorkers)

	return nil
}

// Stop stops coordinated data update operations
func (s *Service) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.isRunning {
		return nil
	}

	s.logger.Info("Stopping data update coordinator")

	// Signal stop to all goroutines
	close(s.stopChan)

	// Cancel context
	if s.cancel != nil {
		s.cancel()
	}

	// Stop sub-components
	if err := s.syncCoordinator.Stop(); err != nil {
		s.logger.Warn("Failed to stop sync coordinator: %v", err)
	}

	if err := s.updateManager.Stop(); err != nil {
		s.logger.Warn("Failed to stop update manager: %v", err)
	}

	// Wait for workers to finish
	done := make(chan struct{})
	go func() {
		s.workerWg.Wait()
		close(done)
	}()

	select {
	case <-done:
		s.logger.Info("All coordinator workers stopped")
	case <-time.After(10 * time.Second):
		s.logger.Warn("Timeout waiting for coordinator workers to stop")
	}

	s.isRunning = false
	return nil
}

// ScheduleUpdate schedules a data update with the coordinator
func (s *Service) ScheduleUpdate(updateType string, priority int, callback UpdateCallback) error {
	if !s.isRunning {
		return fmt.Errorf("coordinator not running")
	}

	ctx, cancel := context.WithTimeout(s.ctx, s.config.Performance.UpdateTimeout)
	defer cancel()

	request := UpdateRequest{
		Type:      updateType,
		Priority:  priority,
		Context:   ctx,
		Callback:  callback,
		Data:      make(map[string]interface{}),
		Timestamp: time.Now(),
		Retries:   0,
		Source:    "scheduler",
	}

	select {
	case s.updateQueue <- request:
		s.logger.Debug("Scheduled update for type: %s (priority: %d)", updateType, priority)
		return nil
	case <-s.ctx.Done():
		return fmt.Errorf("coordinator context cancelled")
	default:
		return fmt.Errorf("update queue full, cannot schedule update for %s", updateType)
	}
}

// GetUpdateStats returns statistics for update operations
func (s *Service) GetUpdateStats() map[string]UpdateStats {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Create copy of stats to avoid data races
	stats := make(map[string]UpdateStats)
	for k, v := range s.updateStats {
		stats[k] = v
	}
	return stats
}

// IsHealthy checks if the coordinator is healthy based on recent update success
func (s *Service) IsHealthy() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if !s.isRunning {
		return false
	}

	// Check if any critical updates are failing consistently
	for updateType, failures := range s.failures {
		if failures >= s.config.Retry.FailureThreshold {
			s.logger.Warn("Update type %s has %d consecutive failures", updateType, failures)
			return false
		}
	}

	return true
}

// Private worker methods will be implemented in separate files
// These are method stubs to complete the interface

func (s *Service) updateWorker() {
	s.updateWorkerImpl()
}

func (s *Service) resultProcessor() {
	s.resultProcessorImpl()
}

func (s *Service) errorHandler() {
	s.errorHandlerImpl()
}
