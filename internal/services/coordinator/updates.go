package coordinator

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// UpdateManager handles the execution and coordination of data updates
type UpdateManager struct {
	service *Service
	config  CoordinatorConfig

	// Timer management
	timers     map[string]*time.Ticker
	timerMutex sync.RWMutex

	// Update scheduling and batching
	pendingUpdates map[string][]UpdateRequest
	batchTimer     *time.Timer

	// State tracking
	isRunning bool
	stopChan  chan struct{}
}

// NewUpdateManager creates a new update manager
func NewUpdateManager(service *Service, config CoordinatorConfig) *UpdateManager {
	return &UpdateManager{
		service:        service,
		config:         config,
		timers:         make(map[string]*time.Ticker),
		pendingUpdates: make(map[string][]UpdateRequest),
		stopChan:       make(chan struct{}),
	}
}

// Start begins update management operations
func (um *UpdateManager) Start(ctx context.Context) error {
	if um.isRunning {
		return nil
	}

	um.service.logger.Info("Starting update manager")

	// Start periodic update timers
	um.startUpdateTimers()

	// Start batch processor
	go um.batchProcessor(ctx)

	um.isRunning = true
	return nil
}

// Stop stops update management operations
func (um *UpdateManager) Stop() error {
	if !um.isRunning {
		return nil
	}

	um.service.logger.Info("Stopping update manager")

	// Stop all timers
	um.stopUpdateTimers()

	// Signal stop
	close(um.stopChan)

	um.isRunning = false
	return nil
}

// schedulePeriodicUpdate schedules a periodic update for the given type
func (um *UpdateManager) schedulePeriodicUpdate(updateType string, interval time.Duration) {
	um.timerMutex.Lock()
	defer um.timerMutex.Unlock()

	// Stop existing timer if any
	if timer, exists := um.timers[updateType]; exists {
		timer.Stop()
	}

	// Create new timer
	ticker := time.NewTicker(interval)
	um.timers[updateType] = ticker

	// Start timer goroutine
	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				um.triggerUpdate(updateType)
			case <-um.stopChan:
				return
			}
		}
	}()

	um.service.logger.Debug("Scheduled periodic updates for %s every %v", updateType, interval)
}

// triggerUpdate triggers an immediate update for the specified type
func (um *UpdateManager) triggerUpdate(updateType string) {
	var callback UpdateCallback
	var priority int

	// Determine callback and priority based on update type
	switch updateType {
	case "live_games":
		callback = um.updateLiveGames
		priority = 10 // Highest priority for live games
	case "pregame":
		callback = um.updatePregame
		priority = 8
	case "standings":
		callback = um.updateStandings
		priority = 6
	case "news":
		callback = um.updateNews
		priority = 4
	case "weather":
		callback = um.updateWeather
		priority = 3
	case "config":
		callback = um.updateConfig
		priority = 2
	default:
		um.service.logger.Warn("Unknown update type: %s", updateType)
		return
	}

	// Schedule the update
	if err := um.service.ScheduleUpdate(updateType, priority, callback); err != nil {
		um.service.logger.Error("Failed to schedule update for %s: %v", updateType, err)
	}
}

// startUpdateTimers initializes all periodic update timers
func (um *UpdateManager) startUpdateTimers() {
	intervals := um.config.Intervals

	um.schedulePeriodicUpdate("live_games", intervals.LiveGames)
	um.schedulePeriodicUpdate("pregame", intervals.Pregame)
	um.schedulePeriodicUpdate("standings", intervals.Standings)
	um.schedulePeriodicUpdate("news", intervals.News)
	um.schedulePeriodicUpdate("weather", intervals.Weather)
	um.schedulePeriodicUpdate("config", intervals.Config)
}

// stopUpdateTimers stops all periodic update timers
func (um *UpdateManager) stopUpdateTimers() {
	um.timerMutex.Lock()
	defer um.timerMutex.Unlock()

	for updateType, timer := range um.timers {
		timer.Stop()
		um.service.logger.Debug("Stopped timer for %s", updateType)
	}

	um.timers = make(map[string]*time.Ticker)
}

// batchProcessor handles batching of related updates
func (um *UpdateManager) batchProcessor(ctx context.Context) {
	batchTicker := time.NewTicker(1 * time.Second) // Check for batching every second
	defer batchTicker.Stop()

	for {
		select {
		case <-batchTicker.C:
			um.processPendingBatches()
		case <-ctx.Done():
			return
		case <-um.stopChan:
			return
		}
	}
}

// processPendingBatches processes any pending update batches
func (um *UpdateManager) processPendingBatches() {
	// For now, we'll implement simple batching logic
	// This could be enhanced to batch related updates together

	for updateType, requests := range um.pendingUpdates {
		if len(requests) >= um.config.Performance.BatchSize {
			um.service.logger.Debug("Processing batch of %d updates for %s", len(requests), updateType)

			// Process the batch (for now, just process individually)
			for _, request := range requests {
				select {
				case um.service.updateQueue <- request:
					// Successfully queued
				default:
					um.service.logger.Warn("Failed to queue batched update for %s", updateType)
				}
			}

			// Clear processed batch
			delete(um.pendingUpdates, updateType)
		}
	}
}

// Update callback implementations for different data types

// updateLiveGames updates live game data
func (um *UpdateManager) updateLiveGames(ctx context.Context) (interface{}, error) {
	um.service.logger.Debug("Updating live games data")

	if um.service.dataService == nil {
		return nil, fmt.Errorf("data service not available")
	}

	// Fetch today's games
	games, err := um.service.dataService.GetTodaysGames(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch live games: %w", err)
	}

	um.service.logger.Debug("Successfully updated live games data: %d games", len(games))
	return games, nil
}

// updatePregame updates pregame information
func (um *UpdateManager) updatePregame(ctx context.Context) (interface{}, error) {
	um.service.logger.Debug("Updating pregame data")

	if um.service.dataService == nil {
		return nil, fmt.Errorf("data service not available")
	}

	// Fetch today's games for pregame info
	games, err := um.service.dataService.GetTodaysGames(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch pregame data: %w", err)
	}

	// Filter for upcoming games (pregame)
	var pregameGames []models.Game
	now := time.Now()
	for _, game := range games {
		if game.Status == models.StatusPreview && game.StartTime.After(now) {
			pregameGames = append(pregameGames, game)
		}
	}

	um.service.logger.Debug("Successfully updated pregame data: %d upcoming games", len(pregameGames))
	return pregameGames, nil
}

// updateStandings updates division standings
func (um *UpdateManager) updateStandings(ctx context.Context) (interface{}, error) {
	um.service.logger.Debug("Updating standings data")

	if um.service.dataService == nil {
		return nil, fmt.Errorf("data service not available")
	}

	// Fetch current standings
	divisions, err := um.service.dataService.GetStandings(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch standings: %w", err)
	}

	um.service.logger.Debug("Successfully updated standings data: %d divisions", len(divisions))
	return divisions, nil
}

// updateNews updates news data
func (um *UpdateManager) updateNews(ctx context.Context) (interface{}, error) {
	um.service.logger.Debug("Updating news data")

	// Future implementation: News service integration
	// For now, return placeholder
	newsItems := []models.NewsItem{
		{
			Title:       "MLB Update Coordinator Active",
			Summary:     "Data coordination system is operational",
			Source:      "System",
			PublishedAt: time.Now(),
		},
	}

	um.service.logger.Debug("Successfully updated news data: %d items", len(newsItems))
	return newsItems, nil
}

// updateWeather updates weather data
func (um *UpdateManager) updateWeather(ctx context.Context) (interface{}, error) {
	um.service.logger.Debug("Updating weather data")

	// Future implementation: Weather service integration
	// For now, return placeholder
	weather := map[string]interface{}{
		"location":    "System Location",
		"temperature": 72.0,
		"condition":   "Clear",
		"humidity":    65,
		"wind_speed":  8.5,
		"updated_at":  time.Now(),
	}

	um.service.logger.Debug("Successfully updated weather data")
	return weather, nil
}

// updateConfig checks for configuration changes
func (um *UpdateManager) updateConfig(ctx context.Context) (interface{}, error) {
	um.service.logger.Debug("Checking configuration updates")

	// Future implementation: Configuration change detection
	configStatus := map[string]interface{}{
		"last_check":    time.Now(),
		"changes_found": false,
		"status":        "stable",
	}

	um.service.logger.Debug("Configuration check completed")
	return configStatus, nil
}

// updateWorker processes update requests from the queue (implementation for service.go)
func (s *Service) updateWorkerImpl() {
	defer s.workerWg.Done()

	for {
		select {
		case request := <-s.updateQueue:
			s.processUpdateRequest(request)
		case <-s.stopChan:
			return
		case <-s.ctx.Done():
			return
		}
	}
}

// processUpdateRequest processes a single update request with retry logic
func (s *Service) processUpdateRequest(request UpdateRequest) {
	// Acquire worker slot
	select {
	case s.workerPool <- struct{}{}:
		defer func() { <-s.workerPool }()
	case <-s.ctx.Done():
		return
	}

	startTime := time.Now()

	// Execute the update callback
	data, err := s.executeUpdateWithRetry(request)

	duration := time.Since(startTime)

	// Create result
	result := UpdateResult{
		Request:   request,
		Success:   err == nil,
		Data:      data,
		Duration:  duration,
		Error:     err,
		Timestamp: time.Now(),
		Fresh:     true, // Assume fresh for now
		CacheHit:  false,
	}

	// Send result to processor
	select {
	case s.resultQueue <- result:
	default:
		s.logger.Warn("Result queue full, dropping result for %s", request.Type)
	}

	// Handle errors
	if err != nil {
		updateError := UpdateError{
			Type:      request.Type,
			Error:     err,
			Request:   request,
			Timestamp: time.Now(),
			Retryable: s.isRetryableError(err),
			Severity:  s.getErrorSeverity(request.Type, err),
		}

		select {
		case s.errorQueue <- updateError:
		default:
			s.logger.Warn("Error queue full, dropping error for %s", request.Type)
		}
	}
}

// executeUpdateWithRetry executes an update with retry logic
func (s *Service) executeUpdateWithRetry(request UpdateRequest) (interface{}, error) {
	var lastErr error

	for attempt := 0; attempt <= s.config.Retry.MaxRetries; attempt++ {
		if attempt > 0 {
			// Calculate backoff delay
			delay := time.Duration(float64(s.config.Retry.InitialDelay) *
				math.Pow(s.config.Retry.BackoffFactor, float64(attempt-1)))

			if delay > s.config.Retry.MaxDelay {
				delay = s.config.Retry.MaxDelay
			}

			s.logger.Debug("Retrying update for %s (attempt %d/%d) after %v delay",
				request.Type, attempt+1, s.config.Retry.MaxRetries+1, delay)

			select {
			case <-time.After(delay):
			case <-request.Context.Done():
				return nil, request.Context.Err()
			case <-s.ctx.Done():
				return nil, s.ctx.Err()
			}
		}

		// Execute the callback
		data, err := request.Callback(request.Context)
		if err == nil {
			// Success
			if attempt > 0 {
				s.logger.Info("Update for %s succeeded after %d retries", request.Type, attempt)
			}
			return data, nil
		}

		lastErr = err

		// Check if error is retryable
		if !s.isRetryableError(err) {
			s.logger.Warn("Non-retryable error for %s: %v", request.Type, err)
			break
		}
	}

	s.logger.Error("Update for %s failed after %d attempts: %v",
		request.Type, s.config.Retry.MaxRetries+1, lastErr)
	return nil, lastErr
}

// resultProcessor processes update results (implementation for service.go)
func (s *Service) resultProcessorImpl() {
	defer s.workerWg.Done()

	for {
		select {
		case result := <-s.resultQueue:
			s.processUpdateResult(result)
		case <-s.stopChan:
			return
		case <-s.ctx.Done():
			return
		}
	}
}

// processUpdateResult processes an update result and updates statistics
func (s *Service) processUpdateResult(result UpdateResult) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Update statistics
	stats := s.updateStats[result.Request.Type]
	stats.TotalRequests++

	if result.Success {
		stats.SuccessfulUpdates++
		stats.LastUpdate = result.Timestamp

		// Reset failure count on success
		s.failures[result.Request.Type] = 0

		// Update last update time
		s.lastUpdates[result.Request.Type] = result.Timestamp
	} else {
		stats.FailedUpdates++
		stats.LastError = result.Timestamp

		// Increment failure count
		s.failures[result.Request.Type]++
	}

	// Update average duration (simple moving average)
	if stats.AverageDuration == 0 {
		stats.AverageDuration = result.Duration
	} else {
		stats.AverageDuration = (stats.AverageDuration + result.Duration) / 2
	}

	s.updateStats[result.Request.Type] = stats

	s.logger.Debug("Processed result for %s: success=%v, duration=%v",
		result.Request.Type, result.Success, result.Duration)
}

// errorHandler processes update errors (implementation for service.go)
func (s *Service) errorHandlerImpl() {
	defer s.workerWg.Done()

	for {
		select {
		case updateError := <-s.errorQueue:
			s.processUpdateError(updateError)
		case <-s.stopChan:
			return
		case <-s.ctx.Done():
			return
		}
	}
}

// processUpdateError processes an update error and takes appropriate action
func (s *Service) processUpdateError(updateError UpdateError) {
	s.logger.Error("Update error for %s: %v (severity: %d, retryable: %v)",
		updateError.Type, updateError.Error, updateError.Severity, updateError.Retryable)

	// Track consecutive failures
	s.mutex.Lock()
	stats := s.updateStats[updateError.Type]
	stats.ConsecutiveFailures++
	s.updateStats[updateError.Type] = stats
	s.mutex.Unlock()

	// Handle critical errors
	if updateError.Severity == ErrorSeverityCritical {
		s.logger.Error("Critical error in %s update: %v", updateError.Type, updateError.Error)

		// Could implement additional alerting here
	}

	// Implement cooldown for persistent failures
	if s.failures[updateError.Type] >= s.config.Retry.FailureThreshold {
		s.logger.Warn("Update type %s has reached failure threshold, implementing cooldown",
			updateError.Type)

		// Future: Implement cooldown logic to temporarily reduce update frequency
	}
}

// Helper methods for error handling

// isRetryableError determines if an error is retryable
func (s *Service) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	errorStr := err.Error()

	// Network-related errors are usually retryable
	retryableErrors := []string{
		"timeout",
		"connection refused",
		"no such host",
		"network is unreachable",
		"temporary failure",
		"service unavailable",
	}

	for _, retryable := range retryableErrors {
		if contains(errorStr, retryable) {
			return true
		}
	}

	return false
}

// getErrorSeverity determines the severity of an error
func (s *Service) getErrorSeverity(updateType string, err error) ErrorSeverity {
	if err == nil {
		return ErrorSeverityLow
	}

	// Critical update types get higher severity
	if updateType == "live_games" {
		return ErrorSeverityHigh
	}

	if updateType == "pregame" || updateType == "standings" {
		return ErrorSeverityMedium
	}

	return ErrorSeverityLow
}

// contains checks if a string contains a substring (case-insensitive)
func contains(str, substr string) bool {
	return len(str) >= len(substr) &&
		(str == substr ||
			(len(str) > len(substr) &&
				(str[:len(substr)] == substr ||
					str[len(str)-len(substr):] == substr ||
					findInString(str, substr))))
}

// findInString searches for substring in string
func findInString(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
