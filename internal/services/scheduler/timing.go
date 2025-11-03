package scheduler

import (
	"context"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// TimingCoordinator manages update intervals and schedules for different content types
type TimingCoordinator struct {
	service *Service
	config  UpdateConfig

	// Update timers
	timers map[string]*time.Ticker
	mutex  sync.RWMutex

	// Coordination state
	lastUpdates map[string]time.Time
	updateQueue chan UpdateRequest
	isRunning   bool
	stopChan    chan struct{}
}

// UpdateRequest represents a scheduled update request
type UpdateRequest struct {
	Type     string
	Priority int
	Context  context.Context
	Callback func(context.Context) error
}

// NewTimingCoordinator creates a new timing coordinator
func NewTimingCoordinator(service *Service, config UpdateConfig) *TimingCoordinator {
	return &TimingCoordinator{
		service:     service,
		config:      config,
		timers:      make(map[string]*time.Ticker),
		lastUpdates: make(map[string]time.Time),
		updateQueue: make(chan UpdateRequest, 50), // Buffered channel
		stopChan:    make(chan struct{}),
	}
}

// Start begins timing coordination
func (tc *TimingCoordinator) Start(ctx context.Context) error {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	if tc.isRunning {
		return nil
	}

	tc.service.logger.Debug("Starting timing coordinator")

	// Initialize update timers
	tc.startUpdateTimers(ctx)

	// Start update processor
	go tc.processUpdateQueue(ctx)

	tc.isRunning = true
	tc.service.logger.Info("Timing coordinator started")

	return nil
}

// Stop stops timing coordination
func (tc *TimingCoordinator) Stop() error {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	if !tc.isRunning {
		return nil
	}

	tc.service.logger.Debug("Stopping timing coordinator")

	// Stop all timers
	tc.stopAllTimers()

	// Signal stop
	close(tc.stopChan)

	tc.isRunning = false
	tc.service.logger.Info("Timing coordinator stopped")

	return nil
}

// ScheduleUpdate schedules an immediate update for the specified type
func (tc *TimingCoordinator) ScheduleUpdate(updateType string, priority int, callback func(context.Context) error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	request := UpdateRequest{
		Type:     updateType,
		Priority: priority,
		Context:  ctx,
		Callback: callback,
	}

	select {
	case tc.updateQueue <- request:
		tc.service.logger.Debug("Scheduled update for type: %s (priority: %d)", updateType, priority)
	default:
		tc.service.logger.Warn("Update queue full, dropping update request for type: %s", updateType)
	}
}

// UpdateInterval changes the update interval for a specific type
func (tc *TimingCoordinator) UpdateInterval(updateType string, interval time.Duration) error {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	tc.service.logger.Debug("Updating interval for %s to %v", updateType, interval)

	// Update configuration
	switch updateType {
	case "live_games":
		tc.config.LiveGameInterval = interval
	case "pregame":
		tc.config.PregameInterval = interval
	case "standings":
		tc.config.StandingsInterval = interval
	case "news":
		tc.config.NewsInterval = interval
	case "weather":
		tc.config.WeatherInterval = interval
	case "config":
		tc.config.ConfigCheckInterval = interval
	default:
		tc.service.logger.Warn("Unknown update type: %s", updateType)
		return nil
	}

	// Restart timer with new interval
	tc.restartTimer(updateType, interval)

	return nil
}

// GetUpdateStatus returns status information about updates
func (tc *TimingCoordinator) GetUpdateStatus() map[string]interface{} {
	tc.mutex.RLock()
	defer tc.mutex.RUnlock()

	status := make(map[string]interface{})
	status["is_running"] = tc.isRunning
	status["queue_length"] = len(tc.updateQueue)
	status["active_timers"] = len(tc.timers)

	// Last update times
	lastUpdates := make(map[string]interface{})
	for updateType, lastTime := range tc.lastUpdates {
		lastUpdates[updateType] = map[string]interface{}{
			"last_update": lastTime,
			"age":         time.Since(lastTime),
		}
	}
	status["last_updates"] = lastUpdates

	// Current intervals
	intervals := make(map[string]interface{})
	intervals["live_games"] = tc.config.LiveGameInterval
	intervals["pregame"] = tc.config.PregameInterval
	intervals["standings"] = tc.config.StandingsInterval
	intervals["news"] = tc.config.NewsInterval
	intervals["weather"] = tc.config.WeatherInterval
	intervals["config"] = tc.config.ConfigCheckInterval
	status["intervals"] = intervals

	return status
}

// GetLastUpdate returns the last update time for a specific type
func (tc *TimingCoordinator) GetLastUpdate(updateType string) time.Time {
	tc.mutex.RLock()
	defer tc.mutex.RUnlock()

	return tc.lastUpdates[updateType]
}

// IsUpdateOverdue checks if an update is overdue for a specific type
func (tc *TimingCoordinator) IsUpdateOverdue(updateType string, maxAge time.Duration) bool {
	tc.mutex.RLock()
	defer tc.mutex.RUnlock()

	lastUpdate, exists := tc.lastUpdates[updateType]
	if !exists {
		return true // Never updated, so overdue
	}

	return time.Since(lastUpdate) > maxAge
}

// Private methods

// startUpdateTimers initializes all update timers
func (tc *TimingCoordinator) startUpdateTimers(ctx context.Context) {
	// Live games timer (highest frequency for active games)
	tc.startTimer("live_games", tc.config.LiveGameInterval, func() {
		tc.ScheduleUpdate("live_games", 100, tc.updateLiveGames)
	})

	// Pregame timer (medium frequency)
	tc.startTimer("pregame", tc.config.PregameInterval, func() {
		tc.ScheduleUpdate("pregame", 80, tc.updatePregame)
	})

	// Standings timer (lower frequency)
	tc.startTimer("standings", tc.config.StandingsInterval, func() {
		tc.ScheduleUpdate("standings", 60, tc.updateStandings)
	})

	// News timer (low frequency, future feature)
	tc.startTimer("news", tc.config.NewsInterval, func() {
		tc.ScheduleUpdate("news", 40, tc.updateNews)
	})

	// Weather timer (low frequency, future feature)
	tc.startTimer("weather", tc.config.WeatherInterval, func() {
		tc.ScheduleUpdate("weather", 30, tc.updateWeather)
	})

	// Configuration check timer (periodic config reload)
	tc.startTimer("config", tc.config.ConfigCheckInterval, func() {
		tc.ScheduleUpdate("config", 20, tc.updateConfig)
	})
}

// startTimer creates and starts a timer for a specific update type
func (tc *TimingCoordinator) startTimer(updateType string, interval time.Duration, callback func()) {
	if interval <= 0 {
		tc.service.logger.Debug("Skipping timer for %s (interval: %v)", updateType, interval)
		return
	}

	// Stop existing timer if any
	if timer, exists := tc.timers[updateType]; exists {
		timer.Stop()
	}

	// Create new timer
	ticker := time.NewTicker(interval)
	tc.timers[updateType] = ticker

	tc.service.logger.Debug("Started timer for %s (interval: %v)", updateType, interval)

	// Start timer goroutine
	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				callback()
			case <-tc.stopChan:
				return
			}
		}
	}()
}

// restartTimer restarts a timer with a new interval
func (tc *TimingCoordinator) restartTimer(updateType string, interval time.Duration) {
	// Stop existing timer
	if timer, exists := tc.timers[updateType]; exists {
		timer.Stop()
		delete(tc.timers, updateType)
	}

	// Start new timer based on type
	switch updateType {
	case "live_games":
		tc.startTimer(updateType, interval, func() {
			tc.ScheduleUpdate("live_games", 100, tc.updateLiveGames)
		})
	case "pregame":
		tc.startTimer(updateType, interval, func() {
			tc.ScheduleUpdate("pregame", 80, tc.updatePregame)
		})
	case "standings":
		tc.startTimer(updateType, interval, func() {
			tc.ScheduleUpdate("standings", 60, tc.updateStandings)
		})
	case "news":
		tc.startTimer(updateType, interval, func() {
			tc.ScheduleUpdate("news", 40, tc.updateNews)
		})
	case "weather":
		tc.startTimer(updateType, interval, func() {
			tc.ScheduleUpdate("weather", 30, tc.updateWeather)
		})
	case "config":
		tc.startTimer(updateType, interval, func() {
			tc.ScheduleUpdate("config", 20, tc.updateConfig)
		})
	}
}

// stopAllTimers stops all active timers
func (tc *TimingCoordinator) stopAllTimers() {
	for updateType, timer := range tc.timers {
		timer.Stop()
		tc.service.logger.Debug("Stopped timer for: %s", updateType)
	}
	tc.timers = make(map[string]*time.Ticker)
}

// processUpdateQueue processes update requests from the queue
func (tc *TimingCoordinator) processUpdateQueue(ctx context.Context) {
	tc.service.logger.Debug("Started update queue processor")

	for {
		select {
		case request := <-tc.updateQueue:
			tc.processUpdateRequest(request)
		case <-ctx.Done():
			tc.service.logger.Debug("Update queue processor stopped: context cancelled")
			return
		case <-tc.stopChan:
			tc.service.logger.Debug("Update queue processor stopped: stop signal")
			return
		}
	}
}

// processUpdateRequest processes a single update request
func (tc *TimingCoordinator) processUpdateRequest(request UpdateRequest) {
	startTime := time.Now()
	tc.service.logger.Debug("Processing update request: %s (priority: %d)", request.Type, request.Priority)

	// Execute update callback
	err := request.Callback(request.Context)
	duration := time.Since(startTime)

	if err != nil {
		tc.service.logger.Warn("Update failed for %s: %v (took %v)", request.Type, err, duration)
	} else {
		tc.service.logger.Debug("Update completed for %s (took %v)", request.Type, duration)

		// Record successful update time
		tc.mutex.Lock()
		tc.lastUpdates[request.Type] = time.Now()
		tc.mutex.Unlock()
	}

	// Notify update handlers
	for _, handler := range tc.service.updateHandlers {
		go func(h UpdateHandler) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := h.HandleUpdate(ctx, request.Type, nil); err != nil {
				tc.service.logger.Warn("Update handler failed for %s: %v", request.Type, err)
			}
		}(handler)
	}
}

// Update callback functions

// updateLiveGames updates live game data
func (tc *TimingCoordinator) updateLiveGames(ctx context.Context) error {
	tc.service.logger.Debug("Updating live games data")

	if tc.service.dataService == nil {
		return nil
	}

	// Fetch live games from data service
	games, err := tc.service.dataService.GetTodaysGames(ctx)
	if err != nil {
		return err
	}

	// Filter for live games only
	var liveGames []models.Game
	for _, game := range games {
		if game.Status == models.StatusLive {
			liveGames = append(liveGames, game)
		}
	}

	// Update scheduler with live games
	return tc.service.SetGames(liveGames)
}

// updatePregame updates pregame information
func (tc *TimingCoordinator) updatePregame(ctx context.Context) error {
	tc.service.logger.Debug("Updating pregame data")

	if tc.service.dataService == nil {
		return nil
	}

	// Fetch today's games for pregame info
	games, err := tc.service.dataService.GetTodaysGames(ctx)
	if err != nil {
		return err
	}

	// Update pregame service with all games (it will filter for upcoming)
	if tc.service.pregameService != nil {
		tc.service.pregameService.UpdateGames(games)
	}

	return nil
}

// updateStandings updates division standings
func (tc *TimingCoordinator) updateStandings(ctx context.Context) error {
	tc.service.logger.Debug("Updating standings data")

	if tc.service.dataService == nil {
		return nil
	}

	// Fetch current standings
	divisions, err := tc.service.dataService.GetStandings(ctx)
	if err != nil {
		return err
	}

	// Update scheduler with standings
	return tc.service.SetDivisions(divisions)
}

// updateNews updates news data (future feature)
func (tc *TimingCoordinator) updateNews(ctx context.Context) error {
	tc.service.logger.Debug("Updating news data (placeholder)")
	// Future: implement news updates
	return nil
}

// updateWeather updates weather data (future feature)
func (tc *TimingCoordinator) updateWeather(ctx context.Context) error {
	tc.service.logger.Debug("Updating weather data (placeholder)")
	// Future: implement weather updates
	return nil
}

// updateConfig checks for configuration changes
func (tc *TimingCoordinator) updateConfig(ctx context.Context) error {
	tc.service.logger.Debug("Checking configuration updates")

	// Check if preference configuration has changed
	if tc.service.prefEngine != nil {
		// This could trigger a preference reload if implemented
		// For now, just log that we're checking
		tc.service.logger.Debug("Configuration check completed")
	}

	return nil
}

// CoordinatedUpdate performs a coordinated update of multiple data types
func (tc *TimingCoordinator) CoordinatedUpdate(ctx context.Context, updateTypes []string) error {
	tc.service.logger.Info("Performing coordinated update for: %v", updateTypes)

	var errors []error

	for i, updateType := range updateTypes {
		// Stagger updates slightly to avoid overwhelming services
		if i > 0 {
			time.Sleep(100 * time.Millisecond)
		}

		var callback func(context.Context) error
		switch updateType {
		case "live_games":
			callback = tc.updateLiveGames
		case "pregame":
			callback = tc.updatePregame
		case "standings":
			callback = tc.updateStandings
		case "news":
			callback = tc.updateNews
		case "weather":
			callback = tc.updateWeather
		default:
			tc.service.logger.Warn("Unknown update type in coordinated update: %s", updateType)
			continue
		}

		if err := callback(ctx); err != nil {
			tc.service.logger.Warn("Coordinated update failed for %s: %v", updateType, err)
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		tc.service.logger.Warn("Coordinated update completed with %d errors", len(errors))
		return errors[0] // Return first error
	}

	tc.service.logger.Info("Coordinated update completed successfully")
	return nil
}

// GetUpdateSchedule returns the current update schedule
func (tc *TimingCoordinator) GetUpdateSchedule() map[string]interface{} {
	tc.mutex.RLock()
	defer tc.mutex.RUnlock()

	schedule := make(map[string]interface{})

	for updateType, ticker := range tc.timers {
		var interval time.Duration
		switch updateType {
		case "live_games":
			interval = tc.config.LiveGameInterval
		case "pregame":
			interval = tc.config.PregameInterval
		case "standings":
			interval = tc.config.StandingsInterval
		case "news":
			interval = tc.config.NewsInterval
		case "weather":
			interval = tc.config.WeatherInterval
		case "config":
			interval = tc.config.ConfigCheckInterval
		}

		lastUpdate := tc.lastUpdates[updateType]
		nextUpdate := lastUpdate.Add(interval)

		schedule[updateType] = map[string]interface{}{
			"interval":    interval,
			"last_update": lastUpdate,
			"next_update": nextUpdate,
			"overdue":     time.Now().After(nextUpdate),
			"active":      ticker != nil,
		}
	}

	return schedule
}

// TriggerImmediateUpdate triggers an immediate update for all active types
func (tc *TimingCoordinator) TriggerImmediateUpdate(ctx context.Context) error {
	tc.service.logger.Info("Triggering immediate update for all data types")

	updateTypes := []string{"live_games", "pregame", "standings"}
	return tc.CoordinatedUpdate(ctx, updateTypes)
}
