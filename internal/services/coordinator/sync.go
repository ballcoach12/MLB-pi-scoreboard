package coordinator

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// SyncCoordinator manages synchronized data updates across multiple services
type SyncCoordinator struct {
	service *Service
	config  SyncConfig

	// Synchronization state
	syncMutex sync.RWMutex
	isRunning bool
	stopChan  chan struct{}

	// Coordination scheduling
	syncTicker   *time.Ticker
	pendingSync  map[string]bool
	lastSyncTime map[string]time.Time

	// Dependency tracking
	dependencies map[string][]string  // Maps update type to its dependencies
	completions  map[string]chan bool // Signals when an update type completes
}

// NewSyncCoordinator creates a new synchronization coordinator
func NewSyncCoordinator(service *Service, config SyncConfig) *SyncCoordinator {
	return &SyncCoordinator{
		service:      service,
		config:       config,
		stopChan:     make(chan struct{}),
		pendingSync:  make(map[string]bool),
		lastSyncTime: make(map[string]time.Time),
		dependencies: config.DependencyMap,
		completions:  make(map[string]chan bool),
	}
}

// Start begins synchronized update coordination
func (sc *SyncCoordinator) Start(ctx context.Context) error {
	if sc.isRunning {
		return nil
	}

	sc.service.logger.Info("Starting sync coordinator")

	// Initialize completion channels
	for _, updateType := range sc.config.CoordinatedTypes {
		sc.completions[updateType] = make(chan bool, 10) // Buffered to prevent blocking
	}

	// Start coordination timer
	sc.syncTicker = time.NewTicker(sc.config.SyncInterval)

	// Start coordination goroutine
	go sc.coordinationLoop(ctx)

	sc.isRunning = true
	return nil
}

// Stop stops synchronized update coordination
func (sc *SyncCoordinator) Stop() error {
	if !sc.isRunning {
		return nil
	}

	sc.service.logger.Info("Stopping sync coordinator")

	// Stop ticker
	if sc.syncTicker != nil {
		sc.syncTicker.Stop()
	}

	// Close completion channels
	for updateType, ch := range sc.completions {
		close(ch)
		delete(sc.completions, updateType)
	}

	// Signal stop
	close(sc.stopChan)

	sc.isRunning = false
	return nil
}

// coordinationLoop runs the main coordination loop
func (sc *SyncCoordinator) coordinationLoop(ctx context.Context) {
	defer sc.syncTicker.Stop()

	for {
		select {
		case <-sc.syncTicker.C:
			sc.performCoordinatedUpdate()
		case <-sc.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}

// performCoordinatedUpdate performs a coordinated update of all related data types
func (sc *SyncCoordinator) performCoordinatedUpdate() {
	sc.service.logger.Debug("Performing coordinated update of types: %v", sc.config.CoordinatedTypes)

	// Create execution plan based on dependencies
	executionPlan := sc.createExecutionPlan()

	// Execute updates in dependency order
	for _, phase := range executionPlan {
		sc.executePhase(phase)
	}

	sc.service.logger.Debug("Coordinated update completed")
}

// createExecutionPlan creates an execution plan based on update dependencies
func (sc *SyncCoordinator) createExecutionPlan() [][]string {
	// Simple dependency resolution - in a real implementation, this would be more sophisticated

	var plan [][]string
	remaining := make(map[string]bool)

	// Initialize remaining updates
	for _, updateType := range sc.config.CoordinatedTypes {
		remaining[updateType] = true
	}

	// Create phases until all updates are scheduled
	for len(remaining) > 0 {
		var currentPhase []string

		// Find updates with no unsatisfied dependencies
		for updateType := range remaining {
			if sc.dependenciesSatisfied(updateType, remaining) {
				currentPhase = append(currentPhase, updateType)
			}
		}

		// If no updates can be scheduled, break potential circular dependencies
		if len(currentPhase) == 0 {
			// Add one arbitrary remaining update to break deadlock
			for updateType := range remaining {
				currentPhase = append(currentPhase, updateType)
				break
			}
		}

		// Remove scheduled updates from remaining
		for _, updateType := range currentPhase {
			delete(remaining, updateType)
		}

		plan = append(plan, currentPhase)
	}

	return plan
}

// dependenciesSatisfied checks if all dependencies for an update type are satisfied
func (sc *SyncCoordinator) dependenciesSatisfied(updateType string, remaining map[string]bool) bool {
	dependencies, hasDeps := sc.dependencies[updateType]
	if !hasDeps {
		return true // No dependencies
	}

	// Check if any dependencies are still remaining
	for _, dep := range dependencies {
		if remaining[dep] {
			return false // Dependency not yet satisfied
		}
	}

	return true // All dependencies satisfied
}

// executePhase executes all updates in a phase (potentially in parallel)
func (sc *SyncCoordinator) executePhase(phase []string) {
	sc.service.logger.Debug("Executing coordination phase with updates: %v", phase)

	var wg sync.WaitGroup

	// Execute all updates in this phase
	for _, updateType := range phase {
		wg.Add(1)
		go func(ut string) {
			defer wg.Done()
			sc.executeSynchronizedUpdate(ut)
		}(updateType)

		// Stagger updates to avoid overwhelming services
		if len(phase) > 1 {
			time.Sleep(sc.config.StaggerDelay)
		}
	}

	// Wait for all updates in this phase to complete
	wg.Wait()

	sc.service.logger.Debug("Phase execution completed for: %v", phase)
}

// executeSynchronizedUpdate executes a single synchronized update
func (sc *SyncCoordinator) executeSynchronizedUpdate(updateType string) {
	startTime := time.Now()

	sc.service.logger.Debug("Executing synchronized update for: %s", updateType)

	// Determine callback based on update type
	var callback UpdateCallback
	switch updateType {
	case "live_games":
		callback = sc.service.updateManager.updateLiveGames
	case "pregame":
		callback = sc.service.updateManager.updatePregame
	case "standings":
		callback = sc.service.updateManager.updateStandings
	case "news":
		callback = sc.service.updateManager.updateNews
	case "weather":
		callback = sc.service.updateManager.updateWeather
	default:
		sc.service.logger.Warn("Unknown synchronized update type: %s", updateType)
		return
	}

	// Execute the update with high priority (synchronized updates are important)
	priority := 9 // High priority for synchronized updates

	if err := sc.service.ScheduleUpdate(updateType, priority, callback); err != nil {
		sc.service.logger.Error("Failed to schedule synchronized update for %s: %v", updateType, err)
		return
	}

	// Update timing tracking
	sc.syncMutex.Lock()
	sc.lastSyncTime[updateType] = startTime
	sc.syncMutex.Unlock()

	// Signal completion (non-blocking)
	select {
	case sc.completions[updateType] <- true:
	default:
		// Channel full, continue anyway
	}

	sc.service.logger.Debug("Synchronized update for %s completed in %v", updateType, time.Since(startTime))
}

// TriggerCoordinatedUpdate manually triggers a coordinated update for specific types
func (sc *SyncCoordinator) TriggerCoordinatedUpdate(updateTypes []string) error {
	if !sc.isRunning {
		return fmt.Errorf("sync coordinator not running")
	}

	sc.service.logger.Info("Manually triggering coordinated update for: %v", updateTypes)

	// Create temporary execution plan for the requested types
	executionPlan := sc.createExecutionPlanFor(updateTypes)

	// Execute the plan
	for _, phase := range executionPlan {
		sc.executePhase(phase)
	}

	return nil
}

// createExecutionPlanFor creates an execution plan for specific update types
func (sc *SyncCoordinator) createExecutionPlanFor(updateTypes []string) [][]string {
	var plan [][]string
	remaining := make(map[string]bool)

	// Initialize with requested types
	for _, updateType := range updateTypes {
		remaining[updateType] = true
	}

	// Add dependencies recursively
	sc.addDependencies(remaining)

	// Create execution plan
	for len(remaining) > 0 {
		var currentPhase []string

		for updateType := range remaining {
			if sc.dependenciesSatisfied(updateType, remaining) {
				currentPhase = append(currentPhase, updateType)
			}
		}

		if len(currentPhase) == 0 {
			// Break circular dependencies
			for updateType := range remaining {
				currentPhase = append(currentPhase, updateType)
				break
			}
		}

		for _, updateType := range currentPhase {
			delete(remaining, updateType)
		}

		plan = append(plan, currentPhase)
	}

	return plan
}

// addDependencies recursively adds dependencies to the update set
func (sc *SyncCoordinator) addDependencies(updateSet map[string]bool) {
	added := true

	for added {
		added = false

		for updateType := range updateSet {
			if dependencies, hasDeps := sc.dependencies[updateType]; hasDeps {
				for _, dep := range dependencies {
					if !updateSet[dep] {
						updateSet[dep] = true
						added = true
					}
				}
			}
		}
	}
}

// IsCoordinated checks if an update type is part of coordinated updates
func (sc *SyncCoordinator) IsCoordinated(updateType string) bool {
	for _, coordType := range sc.config.CoordinatedTypes {
		if coordType == updateType {
			return true
		}
	}
	return false
}

// GetLastSyncTime returns the last synchronization time for an update type
func (sc *SyncCoordinator) GetLastSyncTime(updateType string) time.Time {
	sc.syncMutex.RLock()
	defer sc.syncMutex.RUnlock()

	return sc.lastSyncTime[updateType]
}

// GetSyncStatus returns the current synchronization status
func (sc *SyncCoordinator) GetSyncStatus() map[string]interface{} {
	sc.syncMutex.RLock()
	defer sc.syncMutex.RUnlock()

	status := map[string]interface{}{
		"running":           sc.isRunning,
		"coordinated_types": sc.config.CoordinatedTypes,
		"sync_interval":     sc.config.SyncInterval,
		"last_sync_times":   sc.lastSyncTime,
		"dependencies":      sc.dependencies,
	}

	return status
}

// WaitForCompletion waits for a specific update type to complete (with timeout)
func (sc *SyncCoordinator) WaitForCompletion(updateType string, timeout time.Duration) bool {
	completionChan, exists := sc.completions[updateType]
	if !exists {
		return false
	}

	select {
	case <-completionChan:
		return true
	case <-time.After(timeout):
		return false
	}
}

// SetDependency adds or updates a dependency relationship
func (sc *SyncCoordinator) SetDependency(updateType string, dependencies []string) {
	sc.syncMutex.Lock()
	defer sc.syncMutex.Unlock()

	sc.dependencies[updateType] = dependencies
	sc.service.logger.Debug("Updated dependencies for %s: %v", updateType, dependencies)
}

// RemoveDependency removes a dependency relationship
func (sc *SyncCoordinator) RemoveDependency(updateType string) {
	sc.syncMutex.Lock()
	defer sc.syncMutex.Unlock()

	delete(sc.dependencies, updateType)
	sc.service.logger.Debug("Removed dependencies for %s", updateType)
}
