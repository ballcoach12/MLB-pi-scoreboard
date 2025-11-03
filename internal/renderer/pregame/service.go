package pregame

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/preferences"
)

// Service handles pregame information display coordination
type Service struct {
	display  display.Display
	renderer *PregameRenderer
	config   ServiceConfig
	logger   Logger

	// Preference integration
	preferenceEngine *preferences.Engine

	// Service state
	ctx       context.Context
	cancel    context.CancelFunc
	mutex     sync.RWMutex
	isRunning bool

	// Game data
	games        []models.Game
	currentIndex int
}

// ServiceConfig configures the pregame service
type ServiceConfig struct {
	// Rotation settings
	Rotation RotationConfig `json:"rotation"`

	// Display modes
	Display DisplayModeConfig `json:"display"`

	// Game filtering
	Filter FilterConfig `json:"filter"`
}

// RotationConfig defines pregame game rotation behavior
type RotationConfig struct {
	GameDisplayDuration     time.Duration `json:"game_display_duration"`     // Time per pregame game
	PauseBetweenGames       time.Duration `json:"pause_between_games"`       // Transition pause
	ShowPreferredFirst      bool          `json:"show_preferred_first"`      // Priority ordering
	MaxRotationCycles       int           `json:"max_rotation_cycles"`       // Rotation limits (-1 = unlimited)
	AutoRefreshInterval     time.Duration `json:"auto_refresh_interval"`     // Data refresh timing
	PreferredGameMultiplier float64       `json:"preferred_game_multiplier"` // Display time multiplier for favorites
}

// DisplayModeConfig defines different display modes
type DisplayModeConfig struct {
	Mode            PregameDisplayMode `json:"mode"`              // Current display mode
	AutoReturnMode  PregameDisplayMode `json:"auto_return_mode"`  // Default mode to return to
	AutoReturnDelay time.Duration      `json:"auto_return_delay"` // Return delay
	TimeWindow      TimeWindowConfig   `json:"time_window"`       // Pregame time filtering
}

// TimeWindowConfig defines pregame time filtering
type TimeWindowConfig struct {
	HoursBefore int `json:"hours_before"` // How many hours before game start to show
	HoursAfter  int `json:"hours_after"`  // How many hours after start time to continue showing
}

// FilterConfig defines game filtering options
type FilterConfig struct {
	ShowOnlyFavorites bool     `json:"show_only_favorites"` // Only show favorite team games
	ShowDivisionGames bool     `json:"show_division_games"` // Include division games
	ExcludedTeams     []string `json:"excluded_teams"`      // Teams to exclude
	MinimumImportance int      `json:"minimum_importance"`  // Minimum game importance score
}

// PregameDisplayMode represents different display modes
type PregameDisplayMode int

const (
	ModeAllPregameGames PregameDisplayMode = iota // Show all pregame games
	ModePreferredOnly                             // Only preferred team games
	ModeTodayOnly                                 // Only today's pregames
	ModeTomorrowOnly                              // Only tomorrow's pregames
	ModeUpcomingWeek                              // Games in next 7 days
)

// PregameGameInfo contains enhanced game information for display
type PregameGameInfo struct {
	Game       models.Game
	Priority   int
	IsFavorite bool
	TimeToGame time.Duration
}

// DefaultServiceConfig returns default service configuration
func DefaultServiceConfig() ServiceConfig {
	return ServiceConfig{
		Rotation: RotationConfig{
			GameDisplayDuration:     10 * time.Second,
			PauseBetweenGames:       1 * time.Second,
			ShowPreferredFirst:      true,
			MaxRotationCycles:       -1, // Unlimited
			AutoRefreshInterval:     5 * time.Minute,
			PreferredGameMultiplier: 2.0,
		},
		Display: DisplayModeConfig{
			Mode:            ModeAllPregameGames,
			AutoReturnMode:  ModeAllPregameGames,
			AutoReturnDelay: 30 * time.Second,
			TimeWindow: TimeWindowConfig{
				HoursBefore: 4, // Show games up to 4 hours before start
				HoursAfter:  1, // Continue showing 1 hour after start for late arrivals
			},
		},
		Filter: FilterConfig{
			ShowOnlyFavorites: false,
			ShowDivisionGames: true,
			ExcludedTeams:     []string{},
			MinimumImportance: 0,
		},
	}
}

// NewService creates a new pregame service
func NewService(display display.Display, config ServiceConfig, logger Logger, engine *preferences.Engine) *Service {
	ctx, cancel := context.WithCancel(context.Background())

	// Create renderer with pregame-specific config
	rendererConfig := DefaultPregameConfig()
	rendererConfig.DisplayDuration = config.Rotation.GameDisplayDuration
	renderer := NewPregameRenderer(display, rendererConfig, logger, engine)

	return &Service{
		display:          display,
		renderer:         renderer,
		config:           config,
		logger:           logger,
		preferenceEngine: engine,
		ctx:              ctx,
		cancel:           cancel,
		games:            make([]models.Game, 0),
		currentIndex:     0,
	}
}

// Start begins the pregame service
func (s *Service) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.isRunning {
		return fmt.Errorf("pregame service already running")
	}

	s.isRunning = true
	s.logger.Info("Starting pregame service")

	return nil
}

// Stop gracefully shuts down the pregame service
func (s *Service) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.isRunning {
		return nil
	}

	s.cancel()
	s.isRunning = false
	s.logger.Info("Stopping pregame service")

	return nil
}

// UpdateGames updates the list of pregame games
func (s *Service) UpdateGames(games []models.Game) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Filter games to pregame status and within time window
	pregameGames := s.filterPregameGames(games)

	s.logger.Debug("Updating pregame games list with %d games", len(pregameGames))

	// Apply preference filtering
	if s.config.Filter.ShowOnlyFavorites && s.preferenceEngine != nil {
		pregameGames = s.filterFavoriteGames(pregameGames)
		s.logger.Debug("After favorite filtering: %d games", len(pregameGames))
	}

	// Sort games by preference and time
	sortedGames := s.sortGamesByPreference(pregameGames)

	s.games = sortedGames
	if len(s.games) > 0 && s.currentIndex >= len(s.games) {
		s.currentIndex = 0
	}

	s.logger.Info("Updated pregame games: %d games available", len(s.games))
}

// DisplayPregames displays all pregame games in rotation
func (s *Service) DisplayPregames() error {
	s.mutex.RLock()
	games := make([]models.Game, len(s.games))
	copy(games, s.games)
	s.mutex.RUnlock()

	if len(games) == 0 {
		s.logger.Warn("No pregame games available to display")
		return fmt.Errorf("no pregame games available")
	}

	s.logger.Info("Displaying pregame games rotation")

	cycleCount := 0
	maxCycles := s.config.Rotation.MaxRotationCycles

	for {
		select {
		case <-s.ctx.Done():
			return s.ctx.Err()
		default:
		}

		// Check if we've reached the maximum cycles
		if maxCycles > 0 && cycleCount >= maxCycles {
			s.logger.Info("Completed maximum rotation cycles: %d", cycleCount)
			return nil
		}

		// Display each game in the rotation
		for i, game := range games {
			select {
			case <-s.ctx.Done():
				return s.ctx.Err()
			default:
			}

			s.logger.Debug("Displaying pregame game %d/%d: %s @ %s",
				i+1, len(games), game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)

			// Update current index
			s.mutex.Lock()
			s.currentIndex = i
			s.mutex.Unlock()

			// Render the pregame game
			if err := s.renderer.RenderPregameGame(game); err != nil {
				s.logger.Warn("Failed to render pregame game %s @ %s: %v",
					game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation, err)
				continue
			}

			// Pause between games
			if i < len(games)-1 {
				time.Sleep(s.config.Rotation.PauseBetweenGames)
			}
		}

		cycleCount++
		s.logger.Debug("Completed pregame rotation cycle %d", cycleCount)
	}
}

// DisplayWithMode displays games using specified mode
func (s *Service) DisplayWithMode(games []models.Game, modeConfig DisplayModeConfig) error {
	s.logger.Info("Displaying pregame games with mode: %d", modeConfig.Mode)

	// Update games list temporarily
	s.mutex.Lock()
	originalGames := s.games
	s.games = s.filterGamesByMode(games, modeConfig.Mode)
	s.logger.Debug("Mode filtering resulted in %d games", len(s.games))
	s.mutex.Unlock()

	// Display the filtered games
	err := s.DisplayPregames()

	// Restore original games list
	s.mutex.Lock()
	s.games = originalGames
	s.mutex.Unlock()

	return err
}

// NextGame advances to the next pregame game
func (s *Service) NextGame() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if len(s.games) == 0 {
		return fmt.Errorf("no pregame games available")
	}

	s.currentIndex = (s.currentIndex + 1) % len(s.games)

	game := s.games[s.currentIndex]
	s.logger.Debug("Advancing to next pregame game: %s @ %s",
		game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)

	return s.renderer.RenderPregameGame(game)
}

// PreviousGame goes back to the previous pregame game
func (s *Service) PreviousGame() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if len(s.games) == 0 {
		return fmt.Errorf("no pregame games available")
	}

	s.currentIndex = (s.currentIndex - 1 + len(s.games)) % len(s.games)

	game := s.games[s.currentIndex]
	s.logger.Debug("Going back to previous pregame game: %s @ %s",
		game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)

	return s.renderer.RenderPregameGame(game)
}

// GetStatus returns current service status
func (s *Service) GetStatus() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	status := map[string]interface{}{
		"service_running": s.isRunning,
		"rotation_info": map[string]interface{}{
			"total_games":   len(s.games),
			"current_index": s.currentIndex,
			"is_running":    s.isRunning,
		},
	}

	if len(s.games) > 0 && s.currentIndex < len(s.games) {
		currentGame := s.games[s.currentIndex]
		status["rotation_info"].(map[string]interface{})["current_game"] = map[string]interface{}{
			"away_team":   currentGame.AwayTeam.Abbreviation,
			"home_team":   currentGame.HomeTeam.Abbreviation,
			"start_time":  currentGame.StartTime,
			"is_favorite": s.isFavoriteGame(currentGame),
		}
	}

	return status
}

// Helper methods

// filterPregameGames filters games to only pregame status within time window
func (s *Service) filterPregameGames(games []models.Game) []models.Game {
	var pregameGames []models.Game

	for _, game := range games {
		// Only include pregame status games
		if game.Status != models.StatusPreview {
			continue
		}

		// Check if within time window
		hoursUntilGame := time.Until(game.StartTime).Hours()

		// Game should be within the configured time window
		beforeWindow := float64(s.config.Display.TimeWindow.HoursBefore)
		afterWindow := float64(-s.config.Display.TimeWindow.HoursAfter) // Negative for past

		if hoursUntilGame <= beforeWindow && hoursUntilGame >= afterWindow {
			pregameGames = append(pregameGames, game)
		}
	}

	return pregameGames
}

// filterFavoriteGames filters games to only include favorite teams
func (s *Service) filterFavoriteGames(games []models.Game) []models.Game {
	if s.preferenceEngine == nil {
		return games
	}

	var favoriteGames []models.Game
	config := s.preferenceEngine.GetConfig()

	for _, game := range games {
		isFavorite := false

		// Check if either team is a favorite
		for _, team := range config.FavoriteTeams {
			if game.HomeTeam.Abbreviation == team || game.HomeTeam.Name == team ||
				game.AwayTeam.Abbreviation == team || game.AwayTeam.Name == team {
				isFavorite = true
				break
			}
		}

		if isFavorite {
			favoriteGames = append(favoriteGames, game)
		}
	}

	return favoriteGames
}

// sortGamesByPreference sorts games by preference and start time
func (s *Service) sortGamesByPreference(games []models.Game) []models.Game {
	gameInfos := make([]PregameGameInfo, 0, len(games))

	for _, game := range games {
		info := PregameGameInfo{
			Game:       game,
			Priority:   s.calculateGamePriority(game),
			IsFavorite: s.isFavoriteGame(game),
			TimeToGame: time.Until(game.StartTime),
		}
		gameInfos = append(gameInfos, info)
	}

	// Sort by priority (descending), then by start time (ascending)
	sort.Slice(gameInfos, func(i, j int) bool {
		if gameInfos[i].Priority != gameInfos[j].Priority {
			return gameInfos[i].Priority > gameInfos[j].Priority
		}
		return gameInfos[i].Game.StartTime.Before(gameInfos[j].Game.StartTime)
	})

	// Extract sorted games
	sortedGames := make([]models.Game, len(gameInfos))
	for i, info := range gameInfos {
		sortedGames[i] = info.Game
	}

	return sortedGames
}

// calculateGamePriority calculates priority score for a game
func (s *Service) calculateGamePriority(game models.Game) int {
	priority := 50 // Base priority

	// Add points for favorite teams
	if s.isFavoriteGame(game) {
		priority += 30
	}

	// Add points for sooner games (within 2 hours gets bonus)
	timeUntilGame := time.Until(game.StartTime).Hours()
	if timeUntilGame <= 2 && timeUntilGame >= 0 {
		priority += 20
	}

	// Add points for prime time games (evening games)
	gameHour := game.StartTime.Hour()
	if gameHour >= 19 && gameHour <= 22 { // 7 PM to 10 PM
		priority += 10
	}

	return priority
}

// filterGamesByMode filters games based on display mode
func (s *Service) filterGamesByMode(games []models.Game, mode PregameDisplayMode) []models.Game {
	now := time.Now()

	switch mode {
	case ModePreferredOnly:
		return s.filterFavoriteGames(s.filterPregameGames(games))

	case ModeTodayOnly:
		var todayGames []models.Game
		for _, game := range s.filterPregameGames(games) {
			if isSameDay(game.StartTime, now) {
				todayGames = append(todayGames, game)
			}
		}
		return todayGames

	case ModeTomorrowOnly:
		tomorrow := now.AddDate(0, 0, 1)
		var tomorrowGames []models.Game
		for _, game := range s.filterPregameGames(games) {
			if isSameDay(game.StartTime, tomorrow) {
				tomorrowGames = append(tomorrowGames, game)
			}
		}
		return tomorrowGames

	case ModeUpcomingWeek:
		weekFromNow := now.AddDate(0, 0, 7)
		var weekGames []models.Game
		for _, game := range s.filterPregameGames(games) {
			if game.StartTime.Before(weekFromNow) {
				weekGames = append(weekGames, game)
			}
		}
		return weekGames

	default: // ModeAllPregameGames
		return s.filterPregameGames(games)
	}
}

// isFavoriteGame checks if game involves favorite teams
func (s *Service) isFavoriteGame(game models.Game) bool {
	if s.preferenceEngine == nil {
		return false
	}

	config := s.preferenceEngine.GetConfig()
	for _, team := range config.FavoriteTeams {
		if game.HomeTeam.Abbreviation == team || game.HomeTeam.Name == team ||
			game.AwayTeam.Abbreviation == team || game.AwayTeam.Name == team {
			return true
		}
	}

	return false
}
