package preferences

import (
	"context"
	"strings"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// FilterManager handles game and content filtering based on preferences
type FilterManager struct {
	engine *Engine
	logger Logger
}

// FilterCriteria defines filtering options
type FilterCriteria struct {
	// Team filters
	OnlyFavorites bool     `json:"only_favorites"`
	ExcludeTeams  []string `json:"exclude_teams"`
	OnlyDivisions []string `json:"only_divisions"`

	// Status filters
	IncludeStatuses []models.GameStatus `json:"include_statuses"`
	ExcludeStatuses []models.GameStatus `json:"exclude_statuses"`

	// Time filters
	DateRange    *DateRange `json:"date_range"`
	OnlyToday    bool       `json:"only_today"`
	OnlyThisWeek bool       `json:"only_this_week"`

	// Game filters
	MinScore        int  `json:"min_score"`        // Minimum combined score
	OnlyCloseGames  bool `json:"only_close_games"` // Score difference <= 3
	ExcludeBlowouts bool `json:"exclude_blowouts"` // Score difference > 7
}

// DateRange represents a date range for filtering
type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// FilterResult contains filtered games and statistics
type FilterResult struct {
	Games         []models.Game `json:"games"`
	TotalFiltered int           `json:"total_filtered"`
	OriginalCount int           `json:"original_count"`
	FilterReasons []string      `json:"filter_reasons"`
}

// NewFilterManager creates a new filter manager
func NewFilterManager(engine *Engine, logger Logger) *FilterManager {
	return &FilterManager{
		engine: engine,
		logger: logger,
	}
}

// ApplyFilters applies filtering criteria to a list of games
func (fm *FilterManager) ApplyFilters(
	ctx context.Context,
	games []models.Game,
	criteria FilterCriteria,
) (*FilterResult, error) {

	fm.logger.Debug("Applying filters to %d games", len(games))

	result := &FilterResult{
		Games:         make([]models.Game, 0),
		OriginalCount: len(games),
		FilterReasons: make([]string, 0),
	}

	filteredCount := 0

	for _, game := range games {
		include, reason := fm.shouldIncludeGame(game, criteria)

		if include {
			result.Games = append(result.Games, game)
		} else {
			filteredCount++
			if reason != "" {
				result.FilterReasons = append(result.FilterReasons, reason)
			}
		}
	}

	result.TotalFiltered = filteredCount

	fm.logger.Info("Filter applied: %d games kept, %d filtered out",
		len(result.Games), result.TotalFiltered)

	return result, nil
}

// shouldIncludeGame determines if a game should be included based on criteria
func (fm *FilterManager) shouldIncludeGame(game models.Game, criteria FilterCriteria) (bool, string) {

	// Team filters
	if criteria.OnlyFavorites {
		teamMatch := fm.engine.getTeamMatch(&game)
		if teamMatch == NoMatch {
			return false, "not_favorite_team"
		}
	}

	// Exclude specific teams
	for _, excludeTeam := range criteria.ExcludeTeams {
		if fm.matchesTeam(game.HomeTeam, excludeTeam) || fm.matchesTeam(game.AwayTeam, excludeTeam) {
			return false, "excluded_team"
		}
	}

	// Only specific divisions
	if len(criteria.OnlyDivisions) > 0 {
		homeInDivision := fm.isTeamInDivisions(game.HomeTeam, criteria.OnlyDivisions)
		awayInDivision := fm.isTeamInDivisions(game.AwayTeam, criteria.OnlyDivisions)

		if !homeInDivision && !awayInDivision {
			return false, "division_filter"
		}
	}

	// Status filters
	if len(criteria.IncludeStatuses) > 0 {
		found := false
		for _, status := range criteria.IncludeStatuses {
			if game.Status == status {
				found = true
				break
			}
		}
		if !found {
			return false, "status_not_included"
		}
	}

	if len(criteria.ExcludeStatuses) > 0 {
		for _, status := range criteria.ExcludeStatuses {
			if game.Status == status {
				return false, "status_excluded"
			}
		}
	}

	// Time filters
	if criteria.OnlyToday {
		today := time.Now().Truncate(24 * time.Hour)
		gameDate := game.StartTime.Truncate(24 * time.Hour)
		if !gameDate.Equal(today) {
			return false, "not_today"
		}
	}

	if criteria.OnlyThisWeek {
		now := time.Now()
		weekStart := now.AddDate(0, 0, -int(now.Weekday()))
		weekEnd := weekStart.AddDate(0, 0, 7)

		if game.StartTime.Before(weekStart) || game.StartTime.After(weekEnd) {
			return false, "not_this_week"
		}
	}

	if criteria.DateRange != nil {
		if game.StartTime.Before(criteria.DateRange.Start) ||
			game.StartTime.After(criteria.DateRange.End) {
			return false, "outside_date_range"
		}
	}

	// Game-specific filters
	totalScore := game.Score.Home + game.Score.Away
	if criteria.MinScore > 0 && totalScore < criteria.MinScore {
		return false, "score_too_low"
	}

	scoreDiff := abs(game.Score.Home - game.Score.Away)

	if criteria.OnlyCloseGames && scoreDiff > 3 {
		return false, "not_close_game"
	}

	if criteria.ExcludeBlowouts && scoreDiff > 7 {
		return false, "blowout_excluded"
	}

	return true, ""
}

// matchesTeam checks if a team matches a name/abbreviation
func (fm *FilterManager) matchesTeam(team models.Team, identifier string) bool {
	return strings.EqualFold(team.Name, identifier) ||
		strings.EqualFold(team.Abbreviation, identifier)
}

// isTeamInDivisions checks if a team is in any of the specified divisions
func (fm *FilterManager) isTeamInDivisions(team models.Team, divisions []string) bool {
	for _, division := range divisions {
		if strings.EqualFold(team.Division, division) {
			return true
		}
	}
	return false
}

// abs returns absolute value of an integer
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// CreateFavoriteTeamsFilter creates a filter for favorite teams only
func (fm *FilterManager) CreateFavoriteTeamsFilter() FilterCriteria {
	return FilterCriteria{
		OnlyFavorites: true,
		OnlyToday:     true,
	}
}

// CreateLiveGamesFilter creates a filter for live games only
func (fm *FilterManager) CreateLiveGamesFilter() FilterCriteria {
	return FilterCriteria{
		IncludeStatuses: []models.GameStatus{models.StatusLive},
		OnlyToday:       true,
	}
}

// CreateTodayGamesFilter creates a filter for today's games
func (fm *FilterManager) CreateTodayGamesFilter() FilterCriteria {
	return FilterCriteria{
		OnlyToday: true,
		ExcludeStatuses: []models.GameStatus{
			models.StatusPostponed,
			models.StatusCancelled,
		},
	}
}

// CreateCloseGamesFilter creates a filter for close/exciting games
func (fm *FilterManager) CreateCloseGamesFilter() FilterCriteria {
	return FilterCriteria{
		OnlyCloseGames: true,
		IncludeStatuses: []models.GameStatus{
			models.StatusLive,
			models.StatusFinal,
		},
		MinScore: 5, // At least some scoring
	}
}

// CreateDivisionFilter creates a filter for specific divisions
func (fm *FilterManager) CreateDivisionFilter(divisions []string) FilterCriteria {
	return FilterCriteria{
		OnlyDivisions: divisions,
		OnlyToday:     true,
	}
}

// GetFilterStats returns statistics about current filtering configuration
func (fm *FilterManager) GetFilterStats(games []models.Game) map[string]interface{} {
	stats := map[string]interface{}{
		"total_games": len(games),
	}

	// Count by status
	statusCounts := make(map[models.GameStatus]int)
	for _, game := range games {
		statusCounts[game.Status]++
	}
	stats["by_status"] = statusCounts

	// Count favorites
	favoriteCount := 0
	for _, game := range games {
		if match := fm.engine.getTeamMatch(&game); match != NoMatch {
			favoriteCount++
		}
	}
	stats["favorite_games"] = favoriteCount

	// Count live games
	liveCount := 0
	for _, game := range games {
		if game.Status == models.StatusLive {
			liveCount++
		}
	}
	stats["live_games"] = liveCount

	return stats
}

// DefaultFilterCriteria returns default filtering settings
func DefaultFilterCriteria() FilterCriteria {
	return FilterCriteria{
		OnlyFavorites:   false,
		ExcludeTeams:    []string{},
		OnlyDivisions:   []string{},
		IncludeStatuses: []models.GameStatus{},
		ExcludeStatuses: []models.GameStatus{
			models.StatusPostponed,
			models.StatusCancelled,
		},
		DateRange:       nil,
		OnlyToday:       true,
		OnlyThisWeek:    false,
		MinScore:        0,
		OnlyCloseGames:  false,
		ExcludeBlowouts: false,
	}
}
