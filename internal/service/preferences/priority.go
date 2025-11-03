package preferences

import (
	"context"
	"fmt"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// PriorityManager handles different priority strategies for game display
type PriorityManager struct {
	engine *Engine
	logger Logger
}

// PriorityStrategy defines different ways to prioritize games
type PriorityStrategy string

const (
	StrategyFavoritesFirst PriorityStrategy = "favorites_first" // Show favorites first
	StrategyLiveFirst      PriorityStrategy = "live_first"      // Show live games first
	StrategyTimeFirst      PriorityStrategy = "time_first"      // Show by start time
	StrategyBalanced       PriorityStrategy = "balanced"        // Balanced approach
)

// PrioritySettings configures priority behavior
type PrioritySettings struct {
	Strategy         PriorityStrategy `json:"strategy"`
	RotationInterval time.Duration    `json:"rotation_interval"`
	MaxGamesShown    int              `json:"max_games_shown"`
	MinDisplayTime   time.Duration    `json:"min_display_time"`
	MaxDisplayTime   time.Duration    `json:"max_display_time"`
}

// GameRotationPlan defines how games should be rotated
type GameRotationPlan struct {
	Games         []GamePriority   `json:"games"`
	TotalDuration time.Duration    `json:"total_duration"`
	Strategy      PriorityStrategy `json:"strategy"`
	CreatedAt     time.Time        `json:"created_at"`
}

// NewPriorityManager creates a new priority manager
func NewPriorityManager(engine *Engine, logger Logger) *PriorityManager {
	return &PriorityManager{
		engine: engine,
		logger: logger,
	}
}

// CreateRotationPlan creates an optimized game rotation plan
func (pm *PriorityManager) CreateRotationPlan(
	ctx context.Context,
	games []models.Game,
	settings PrioritySettings,
) (*GameRotationPlan, error) {

	pm.logger.Debug("Creating rotation plan for %d games with strategy: %s",
		len(games), settings.Strategy)

	// Get prioritized games from engine
	priorities, err := pm.engine.PrioritizeGames(ctx, games)
	if err != nil {
		return nil, err
	}

	// Apply strategy-specific adjustments
	switch settings.Strategy {
	case StrategyFavoritesFirst:
		priorities = pm.applyFavoritesFirstStrategy(priorities, settings)
	case StrategyLiveFirst:
		priorities = pm.applyLiveFirstStrategy(priorities, settings)
	case StrategyTimeFirst:
		priorities = pm.applyTimeFirstStrategy(priorities, settings)
	case StrategyBalanced:
		priorities = pm.applyBalancedStrategy(priorities, settings)
	default:
		pm.logger.Warn("Unknown priority strategy: %s, using balanced", settings.Strategy)
		priorities = pm.applyBalancedStrategy(priorities, settings)
	}

	// Limit number of games if specified
	if settings.MaxGamesShown > 0 && len(priorities) > settings.MaxGamesShown {
		priorities = priorities[:settings.MaxGamesShown]
	}

	// Calculate total rotation duration
	totalDuration := pm.calculateTotalDuration(priorities, settings)

	plan := &GameRotationPlan{
		Games:         priorities,
		TotalDuration: totalDuration,
		Strategy:      settings.Strategy,
		CreatedAt:     time.Now(),
	}

	pm.logger.Info("Rotation plan created: %d games, %v total duration, strategy: %s",
		len(plan.Games), plan.TotalDuration, plan.Strategy)

	return plan, nil
}

// applyFavoritesFirstStrategy prioritizes favorite teams above all else
func (pm *PriorityManager) applyFavoritesFirstStrategy(
	priorities []GamePriority,
	settings PrioritySettings,
) []GamePriority {

	var favorites, others []GamePriority

	// Separate favorites from others
	for _, priority := range priorities {
		teamMatch := pm.engine.getTeamMatch(priority.Game)
		if teamMatch == FavoriteMatch {
			favorites = append(favorites, priority)
		} else {
			others = append(others, priority)
		}
	}

	// Boost favorite priorities significantly
	for i := range favorites {
		favorites[i].Priority += 1000 // Large boost to ensure they come first
		favorites[i].Reasons = append(favorites[i].Reasons, "favorites_first_strategy")
	}

	// Combine lists (favorites first, then others)
	result := append(favorites, others...)
	pm.engine.sortByPriority(result)

	pm.logger.Debug("Favorites-first strategy: %d favorites, %d others",
		len(favorites), len(others))

	return result
}

// applyLiveFirstStrategy prioritizes live games above all else
func (pm *PriorityManager) applyLiveFirstStrategy(
	priorities []GamePriority,
	settings PrioritySettings,
) []GamePriority {

	var live, others []GamePriority

	// Separate live games from others
	for _, priority := range priorities {
		if pm.engine.isLiveGame(priority.Game) {
			live = append(live, priority)
		} else {
			others = append(others, priority)
		}
	}

	// Boost live game priorities
	for i := range live {
		live[i].Priority += 500
		live[i].Reasons = append(live[i].Reasons, "live_first_strategy")
	}

	// Combine and sort
	result := append(live, others...)
	pm.engine.sortByPriority(result)

	pm.logger.Debug("Live-first strategy: %d live games, %d others",
		len(live), len(others))

	return result
}

// applyTimeFirstStrategy prioritizes by game start time
func (pm *PriorityManager) applyTimeFirstStrategy(
	priorities []GamePriority,
	settings PrioritySettings,
) []GamePriority {

	now := time.Now()

	// Adjust priorities based on time relevance
	for i := range priorities {
		game := priorities[i].Game
		timeBonus := 0

		// Current/recent games get highest priority
		if game.Status == models.StatusLive {
			timeBonus = 300
		} else if game.StartTime.Before(now) && game.StartTime.After(now.Add(-2*time.Hour)) {
			timeBonus = 200 // Recently finished
		} else if game.StartTime.After(now) && game.StartTime.Before(now.Add(2*time.Hour)) {
			timeBonus = 150 // Starting soon
		} else if game.StartTime.After(now) && game.StartTime.Before(now.Add(6*time.Hour)) {
			timeBonus = 100 // Later today
		}

		if timeBonus > 0 {
			priorities[i].Priority += timeBonus
			priorities[i].Reasons = append(priorities[i].Reasons,
				fmt.Sprintf("time_strategy=+%d", timeBonus))
		}
	}

	pm.engine.sortByPriority(priorities)

	pm.logger.Debug("Time-first strategy applied to %d games", len(priorities))
	return priorities
}

// applyBalancedStrategy uses a balanced approach considering all factors
func (pm *PriorityManager) applyBalancedStrategy(
	priorities []GamePriority,
	settings PrioritySettings,
) []GamePriority {

	// Balanced strategy uses the existing priority calculation
	// but applies smaller boosts to ensure variety

	for i := range priorities {
		game := priorities[i].Game
		teamMatch := pm.engine.getTeamMatch(game)

		// Moderate boosts for balance
		if teamMatch == FavoriteMatch {
			priorities[i].Priority += 100
			priorities[i].Reasons = append(priorities[i].Reasons, "balanced_favorite")
		}

		if pm.engine.isLiveGame(game) {
			priorities[i].Priority += 80
			priorities[i].Reasons = append(priorities[i].Reasons, "balanced_live")
		}

		// Add some randomization to prevent always showing same order
		randomBoost := int(time.Now().Unix() % 20) // 0-19 points
		priorities[i].Priority += randomBoost
		if randomBoost > 0 {
			priorities[i].Reasons = append(priorities[i].Reasons,
				fmt.Sprintf("balanced_random=+%d", randomBoost))
		}
	}

	pm.engine.sortByPriority(priorities)

	pm.logger.Debug("Balanced strategy applied to %d games", len(priorities))
	return priorities
}

// calculateTotalDuration calculates the total time for one complete rotation
func (pm *PriorityManager) calculateTotalDuration(
	priorities []GamePriority,
	settings PrioritySettings,
) time.Duration {

	if len(priorities) == 0 {
		return 0
	}

	totalDuration := time.Duration(0)

	for _, priority := range priorities {
		// Calculate display duration for this game
		baseDuration := settings.RotationInterval

		// Apply preference multiplier
		displayDuration := pm.engine.GetDisplayDuration(priority.Game, baseDuration)

		// Ensure within min/max bounds
		if displayDuration < settings.MinDisplayTime {
			displayDuration = settings.MinDisplayTime
		}
		if displayDuration > settings.MaxDisplayTime {
			displayDuration = settings.MaxDisplayTime
		}

		totalDuration += displayDuration
	}

	return totalDuration
}

// GetNextGame returns the next game to display based on rotation plan
func (pm *PriorityManager) GetNextGame(
	plan *GameRotationPlan,
	currentIndex int,
	lastRotation time.Time,
) (nextIndex int, shouldRotate bool) {

	if len(plan.Games) == 0 {
		return 0, false
	}

	// Check if it's time to rotate
	currentGame := plan.Games[currentIndex%len(plan.Games)]

	// Get display duration for current game
	baseDuration := 10 * time.Second // Default rotation interval
	displayDuration := pm.engine.GetDisplayDuration(currentGame.Game, baseDuration)

	shouldRotate = time.Since(lastRotation) >= displayDuration

	if shouldRotate {
		nextIndex = (currentIndex + 1) % len(plan.Games)
		pm.logger.Debug("Rotating from game %d to %d (%s to %s)",
			currentIndex, nextIndex,
			pm.getGameTitle(currentGame.Game),
			pm.getGameTitle(plan.Games[nextIndex].Game))
	} else {
		nextIndex = currentIndex
	}

	return nextIndex, shouldRotate
}

// getGameTitle returns a short title for a game for logging
func (pm *PriorityManager) getGameTitle(game *models.Game) string {
	return fmt.Sprintf("%s@%s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
}

// DefaultPrioritySettings returns default priority settings
func DefaultPrioritySettings() PrioritySettings {
	return PrioritySettings{
		Strategy:         StrategyBalanced,
		RotationInterval: 10 * time.Second,
		MaxGamesShown:    10,
		MinDisplayTime:   5 * time.Second,
		MaxDisplayTime:   30 * time.Second,
	}
}
