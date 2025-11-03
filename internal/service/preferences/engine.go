package preferences

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// Engine handles team preference logic and game prioritization
type Engine struct {
	config PreferenceConfig
	logger Logger
	mutex  sync.RWMutex
}

// PreferenceConfig defines preference settings
type PreferenceConfig struct {
	// Team preferences
	FavoriteTeams     []string `json:"favorite_teams"`     // Team names or abbreviations
	FavoriteDivisions []string `json:"favorite_divisions"` // Division names

	// Display behavior
	PreferredMultiplier float64 `json:"preferred_multiplier"` // Display time multiplier (2.0 = 2x longer)
	OnlyShowFavorites   bool    `json:"only_show_favorites"`  // Show only favorite teams
	FallbackToAll       bool    `json:"fallback_to_all"`      // Show all games if no favorites available

	// Division preferences
	PreferStandings []string `json:"prefer_standings"` // Divisions to prioritize in standings
	ShowWildCard    bool     `json:"show_wild_card"`   // Include wild card standings

	// Priority settings
	LiveGamePriority  int `json:"live_game_priority"` // Priority boost for live games
	PreferredPriority int `json:"preferred_priority"` // Priority boost for favorite teams
	DivisionPriority  int `json:"division_priority"`  // Priority boost for division rivals
}

// Logger interface for the preference engine
type Logger interface {
	Debug(format string, args ...interface{})
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

// GamePriority represents a game with calculated priority
type GamePriority struct {
	Game     *models.Game
	Priority int
	Reasons  []string // Human-readable reasons for priority
}

// TeamMatch represents different levels of team matching
type TeamMatch int

const (
	NoMatch TeamMatch = iota
	DivisionMatch
	FavoriteMatch
)

// NewEngine creates a new preference engine
func NewEngine(config PreferenceConfig, logger Logger) *Engine {
	return &Engine{
		config: config,
		logger: logger,
	}
}

// PrioritizeGames sorts games by preference and returns prioritized list
func (e *Engine) PrioritizeGames(ctx context.Context, games []models.Game) ([]GamePriority, error) {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	if len(games) == 0 {
		return []GamePriority{}, nil
	}

	e.logger.Debug("Prioritizing %d games with preference engine", len(games))

	// Calculate priority for each game
	priorities := make([]GamePriority, 0, len(games))

	for i := range games {
		game := &games[i]

		// Filter out games if only showing favorites
		if e.config.OnlyShowFavorites {
			if match := e.getTeamMatch(game); match == NoMatch {
				continue // Skip non-favorite games
			}
		}

		priority := e.calculateGamePriority(game)
		priorities = append(priorities, priority)
	}

	// If we have no games and fallback is enabled, include all games
	if len(priorities) == 0 && e.config.FallbackToAll {
		e.logger.Info("No preferred games found, falling back to all games")
		for i := range games {
			game := &games[i]
			priority := e.calculateBasePriority(game)
			priorities = append(priorities, priority)
		}
	}

	// Sort by priority (highest first)
	e.sortByPriority(priorities)

	e.logger.Info("Game prioritization complete: %d games, top priority: %d",
		len(priorities),
		func() int {
			if len(priorities) > 0 {
				return priorities[0].Priority
			}
			return 0
		}())

	return priorities, nil
}

// calculateGamePriority determines the priority score for a game
func (e *Engine) calculateGamePriority(game *models.Game) GamePriority {
	priority := GamePriority{
		Game:     game,
		Priority: 0,
		Reasons:  make([]string, 0),
	}

	// Base priority
	basePriority := e.getBasePriority(game.Status)
	priority.Priority += basePriority
	if basePriority > 0 {
		priority.Reasons = append(priority.Reasons, fmt.Sprintf("base(%s)=%d", game.Status, basePriority))
	}

	// Live game bonus
	if e.isLiveGame(game) {
		priority.Priority += e.config.LiveGamePriority
		priority.Reasons = append(priority.Reasons, fmt.Sprintf("live=+%d", e.config.LiveGamePriority))
	}

	// Team preference bonus
	teamMatch := e.getTeamMatch(game)
	switch teamMatch {
	case FavoriteMatch:
		priority.Priority += e.config.PreferredPriority
		priority.Reasons = append(priority.Reasons, fmt.Sprintf("favorite=+%d", e.config.PreferredPriority))
	case DivisionMatch:
		priority.Priority += e.config.DivisionPriority
		priority.Reasons = append(priority.Reasons, fmt.Sprintf("division=+%d", e.config.DivisionPriority))
	}

	// Time-based adjustments
	timeBonus := e.getTimeBonus(game)
	if timeBonus != 0 {
		priority.Priority += timeBonus
		priority.Reasons = append(priority.Reasons, fmt.Sprintf("time=+%d", timeBonus))
	}

	return priority
}

// calculateBasePriority provides basic priority without preferences (for fallback)
func (e *Engine) calculateBasePriority(game *models.Game) GamePriority {
	priority := GamePriority{
		Game:     game,
		Priority: e.getBasePriority(game.Status),
		Reasons:  []string{"fallback"},
	}

	if e.isLiveGame(game) {
		priority.Priority += e.config.LiveGamePriority
		priority.Reasons = append(priority.Reasons, "live")
	}

	return priority
}

// getBasePriority returns base priority based on game status
func (e *Engine) getBasePriority(status models.GameStatus) int {
	switch status {
	case models.StatusLive:
		return 100 // Highest priority for live games
	case models.StatusFinal:
		return 50 // Medium priority for completed games
	case models.StatusPreview:
		return 30 // Lower priority for upcoming games
	default:
		return 10 // Lowest priority for other statuses
	}
}

// isLiveGame checks if a game is currently live
func (e *Engine) isLiveGame(game *models.Game) bool {
	return game.Status == models.StatusLive
}

// getTeamMatch determines the level of team preference match
func (e *Engine) getTeamMatch(game *models.Game) TeamMatch {
	// Check for exact favorite team match
	if e.isFavoriteTeam(game.HomeTeam.Name) || e.isFavoriteTeam(game.HomeTeam.Abbreviation) ||
		e.isFavoriteTeam(game.AwayTeam.Name) || e.isFavoriteTeam(game.AwayTeam.Abbreviation) {
		return FavoriteMatch
	}

	// Check for division match
	if e.isFavoriteDivision(game.HomeTeam.Division) || e.isFavoriteDivision(game.AwayTeam.Division) {
		return DivisionMatch
	}

	return NoMatch
}

// isFavoriteTeam checks if a team name/abbreviation is in favorites
func (e *Engine) isFavoriteTeam(teamIdentifier string) bool {
	if teamIdentifier == "" {
		return false
	}

	for _, favorite := range e.config.FavoriteTeams {
		if strings.EqualFold(favorite, teamIdentifier) {
			return true
		}
	}
	return false
}

// isFavoriteDivision checks if a division is in preferred divisions
func (e *Engine) isFavoriteDivision(division string) bool {
	if division == "" {
		return false
	}

	for _, favDiv := range e.config.FavoriteDivisions {
		if strings.EqualFold(favDiv, division) {
			return true
		}
	}
	return false
}

// getTimeBonus provides priority adjustments based on game timing
func (e *Engine) getTimeBonus(game *models.Game) int {
	now := time.Now()

	// Bonus for games starting soon (within 2 hours)
	if game.StartTime.After(now) && game.StartTime.Before(now.Add(2*time.Hour)) {
		return 20
	}

	// Bonus for recent games (finished within 1 hour)
	if game.Status == models.StatusFinal && game.StartTime.Before(now) &&
		game.StartTime.After(now.Add(-3*time.Hour)) {
		return 15
	}

	return 0
}

// sortByPriority sorts games by priority in descending order
func (e *Engine) sortByPriority(priorities []GamePriority) {
	// Simple bubble sort - could use sort.Slice in real implementation
	n := len(priorities)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if priorities[j].Priority < priorities[j+1].Priority {
				priorities[j], priorities[j+1] = priorities[j+1], priorities[j]
			}
		}
	}
}

// GetDisplayDuration returns how long to display a game based on preferences
func (e *Engine) GetDisplayDuration(game *models.Game, baseDuration time.Duration) time.Duration {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	teamMatch := e.getTeamMatch(game)
	if teamMatch == FavoriteMatch {
		// Apply multiplier for favorite teams (e.g., 2x longer display)
		duration := time.Duration(float64(baseDuration) * e.config.PreferredMultiplier)
		e.logger.Debug("Extended display duration for favorite team: %v", duration)
		return duration
	}

	return baseDuration
}

// FilterStandings applies preference-based filtering to standings
func (e *Engine) FilterStandings(standings []models.Division) []models.Division {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	if len(e.config.PreferStandings) == 0 {
		return standings // No filtering configured
	}

	filtered := make([]models.Division, 0)

	// First, add preferred divisions in order
	for _, prefDiv := range e.config.PreferStandings {
		for _, division := range standings {
			if strings.EqualFold(division.Name, prefDiv) {
				filtered = append(filtered, division)
				break
			}
		}
	}

	// Then add remaining divisions
	for _, division := range standings {
		found := false
		for _, existing := range filtered {
			if existing.Name == division.Name {
				found = true
				break
			}
		}
		if !found {
			filtered = append(filtered, division)
		}
	}

	e.logger.Debug("Filtered standings: %d divisions (preferred: %v)",
		len(filtered), e.config.PreferStandings)

	return filtered
}

// UpdateConfig updates the preference configuration
func (e *Engine) UpdateConfig(newConfig PreferenceConfig) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	e.config = newConfig
	e.logger.Info("Preference configuration updated: %d favorite teams, %d divisions",
		len(newConfig.FavoriteTeams), len(newConfig.FavoriteDivisions))
}

// GetConfig returns a copy of the current configuration
func (e *Engine) GetConfig() PreferenceConfig {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	return e.config
}

// GetStats returns preference engine statistics
func (e *Engine) GetStats() map[string]interface{} {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	return map[string]interface{}{
		"favorite_teams":       len(e.config.FavoriteTeams),
		"favorite_divisions":   len(e.config.FavoriteDivisions),
		"preferred_multiplier": e.config.PreferredMultiplier,
		"only_favorites":       e.config.OnlyShowFavorites,
		"fallback_enabled":     e.config.FallbackToAll,
	}
}

// DefaultPreferenceConfig returns default preference configuration
func DefaultPreferenceConfig() PreferenceConfig {
	return PreferenceConfig{
		FavoriteTeams:       []string{},
		FavoriteDivisions:   []string{},
		PreferredMultiplier: 2.0, // Show favorite teams 2x as long
		OnlyShowFavorites:   false,
		FallbackToAll:       true,
		PreferStandings:     []string{},
		ShowWildCard:        true,
		LiveGamePriority:    50,
		PreferredPriority:   30,
		DivisionPriority:    15,
	}
}
