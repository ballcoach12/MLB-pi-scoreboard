package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/display/renderers"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/renderer"
	"mlb-led-scoreboard/internal/renderer/pregame"
	"mlb-led-scoreboard/internal/renderer/standings"
	"mlb-led-scoreboard/internal/service/data"
	"mlb-led-scoreboard/internal/service/preferences"
	"mlb-led-scoreboard/internal/services/events"
)

// Service implements the SchedulerService interface for managing display rotation
type Service struct {
	// Core services
	dataService      *data.Service
	displayService   *display.Service
	prefEngine       *preferences.Engine
	countdownService *events.CountdownService
	logger           Logger

	// Renderers
	gameRenderer      *renderer.GameRenderer
	pregameService    *pregame.Service
	standingsService  *standings.Service
	countdownRenderer *renderers.CountdownRenderer
	postgameRenderer  *renderers.PostgameRenderer
	finalRenderer     *renderers.FinalRenderer

	// Configuration
	config SchedulerConfig

	// State management
	ctx         context.Context
	cancel      context.CancelFunc
	mutex       sync.RWMutex
	isRunning   bool
	isPaused    bool
	currentMode DisplayMode

	// Content management
	games          []models.Game
	divisions      []models.Division
	currentIndex   int
	rotationState  *RotationState
	updateHandlers []UpdateHandler

	// Timing control
	rotationTicker *time.Ticker
	updateTicker   *time.Ticker

	// Advanced coordination components
	rotationManager   *ContentRotationManager
	timingCoordinator *TimingCoordinator
}

// SchedulerConfig defines configuration for the scheduler service
type SchedulerConfig struct {
	// Rotation settings
	Rotation RotationConfig `json:"rotation"`

	// Display modes and priorities
	Display DisplayConfig `json:"display"`

	// Update intervals for different data types
	Updates UpdateConfig `json:"updates"`

	// Content priorities and timing
	Content ContentConfig `json:"content"`
}

// RotationConfig defines rotation behavior
type RotationConfig struct {
	DefaultMode              DisplayMode   `json:"default_mode"`               // Default display mode
	GameDisplayDuration      time.Duration `json:"game_display_duration"`      // Time per live game
	PregameDisplayDuration   time.Duration `json:"pregame_display_duration"`   // Time per pregame
	StandingsDisplayDuration time.Duration `json:"standings_display_duration"` // Time for standings
	CountdownDisplayDuration time.Duration `json:"countdown_display_duration"` // Time per countdown
	TransitionDelay          time.Duration `json:"transition_delay"`           // Pause between content
	CyclePause               time.Duration `json:"cycle_pause"`                // Pause between full cycles
	MaxCycles                int           `json:"max_cycles"`                 // Max rotation cycles (-1 = unlimited)
	PreferredMultiplier      float64       `json:"preferred_multiplier"`       // Display time multiplier for favorites
}

// DisplayConfig defines display mode behavior
type DisplayConfig struct {
	PrimaryMode    DisplayMode   `json:"primary_mode"`    // Primary display mode
	FallbackMode   DisplayMode   `json:"fallback_mode"`   // Mode when no primary content
	EmptyFallback  DisplayMode   `json:"empty_fallback"`  // Mode when no content at all
	AutoSwitch     bool          `json:"auto_switch"`     // Auto-switch based on content availability
	SwitchInterval time.Duration `json:"switch_interval"` // How often to check for mode switches
}

// UpdateConfig defines update intervals for different data types
type UpdateConfig struct {
	LiveGameInterval    time.Duration `json:"live_game_interval"`    // Live game updates
	PregameInterval     time.Duration `json:"pregame_interval"`      // Pregame info updates
	StandingsInterval   time.Duration `json:"standings_interval"`    // Division standings updates
	NewsInterval        time.Duration `json:"news_interval"`         // News updates
	WeatherInterval     time.Duration `json:"weather_interval"`      // Weather updates
	CountdownInterval   time.Duration `json:"countdown_interval"`    // Countdown updates
	ConfigCheckInterval time.Duration `json:"config_check_interval"` // Configuration reload check
}

// ContentConfig defines content priority and selection
type ContentConfig struct {
	ShowLiveGames    bool `json:"show_live_games"`    // Include live games
	ShowPregames     bool `json:"show_pregames"`      // Include pregame info
	ShowStandings    bool `json:"show_standings"`     // Include standings
	ShowNews         bool `json:"show_news"`          // Include news (future)
	ShowWeather      bool `json:"show_weather"`       // Include weather (future)
	ShowCountdown    bool `json:"show_countdown"`     // Include event countdowns
	FavoriteOnlyMode bool `json:"favorite_only_mode"` // Show only favorite team content
	MinimumContent   int  `json:"minimum_content"`    // Minimum content items to display
}

// DisplayMode represents different display modes
type DisplayMode int

const (
	ModeAuto          DisplayMode = iota // Automatically select content
	ModeGamesOnly                        // Only live games
	ModePregameOnly                      // Only pregame information
	ModeStandingsOnly                    // Only division standings
	ModeNewsOnly                         // Only news (future)
	ModeWeatherOnly                      // Only weather (future)
	ModeCountdownOnly                    // Only event countdowns
	ModeMixed                            // Mixed content rotation
	ModeFavoritesOnly                    // Only favorite team content
)

// RotationState tracks current rotation status
type RotationState struct {
	CurrentContent   ContentItem  `json:"current_content"`
	TotalItems       int          `json:"total_items"`
	CurrentIndex     int          `json:"current_index"`
	CycleCount       int          `json:"cycle_count"`
	LastUpdate       time.Time    `json:"last_update"`
	NextUpdate       time.Time    `json:"next_update"`
	Mode             DisplayMode  `json:"mode"`
	ContentBreakdown ContentStats `json:"content_breakdown"`
}

// ContentItem represents a single content item in rotation
type ContentItem struct {
	Type       ContentType   `json:"type"`
	Data       interface{}   `json:"data"`
	Priority   int           `json:"priority"`
	Duration   time.Duration `json:"duration"`
	IsFavorite bool          `json:"is_favorite"`
	LastShown  time.Time     `json:"last_shown"`
}

// ContentType defines types of content
type ContentType int

const (
	ContentGame ContentType = iota
	ContentPregame
	ContentStandings
	ContentEvent
	ContentPostgame
	ContentFinal
	ContentNews
	ContentWeather
)

// ContentStats tracks content distribution
type ContentStats struct {
	LiveGames int `json:"live_games"`
	Pregames  int `json:"pregames"`
	Standings int `json:"standings"`
	News      int `json:"news"`
	Weather   int `json:"weather"`
	Countdown int `json:"countdown"`
}

// Logger interface for scheduler service
type Logger interface {
	Debug(format string, args ...interface{})
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

// UpdateHandler interface for handling data updates
type UpdateHandler interface {
	HandleUpdate(ctx context.Context, updateType string, data interface{}) error
}

// RotationPrefs defines rotation preferences (from API contract)
type RotationPrefs struct {
	Mode                DisplayMode   `json:"mode"`
	DisplayDuration     time.Duration `json:"display_duration"`
	UpdateInterval      time.Duration `json:"update_interval"`
	FavoriteTeamsOnly   bool          `json:"favorite_teams_only"`
	PreferredMultiplier float64       `json:"preferred_multiplier"`
}

// DefaultSchedulerConfig returns default scheduler configuration
func DefaultSchedulerConfig() SchedulerConfig {
	return SchedulerConfig{
		Rotation: RotationConfig{
			DefaultMode:              ModeAuto,
			GameDisplayDuration:      15 * time.Second,
			PregameDisplayDuration:   10 * time.Second,
			StandingsDisplayDuration: 20 * time.Second,
			CountdownDisplayDuration: 8 * time.Second,
			TransitionDelay:          1 * time.Second,
			CyclePause:               5 * time.Second,
			MaxCycles:                -1, // Unlimited
			PreferredMultiplier:      2.0,
		},
		Display: DisplayConfig{
			PrimaryMode:    ModeAuto,
			FallbackMode:   ModeStandingsOnly,
			EmptyFallback:  ModeStandingsOnly,
			AutoSwitch:     true,
			SwitchInterval: 30 * time.Second,
		},
		Updates: UpdateConfig{
			LiveGameInterval:    10 * time.Second,
			PregameInterval:     2 * time.Minute,
			StandingsInterval:   5 * time.Minute,
			NewsInterval:        10 * time.Minute,
			WeatherInterval:     15 * time.Minute,
			CountdownInterval:   1 * time.Minute,
			ConfigCheckInterval: 1 * time.Minute,
		},
		Content: ContentConfig{
			ShowLiveGames:    true,
			ShowPregames:     true,
			ShowStandings:    true,
			ShowNews:         false, // Future feature
			ShowWeather:      false, // Future feature
			ShowCountdown:    true,  // Event countdowns enabled
			FavoriteOnlyMode: false,
			MinimumContent:   1,
		},
	}
}

// NewService creates a new scheduler service
func NewService(
	dataService *data.Service,
	displayService *display.Service,
	prefEngine *preferences.Engine,
	config SchedulerConfig,
	logger Logger,
) (*Service, error) {

	if dataService == nil {
		return nil, fmt.Errorf("data service is required")
	}
	if displayService == nil {
		return nil, fmt.Errorf("display service is required")
	}
	if prefEngine == nil {
		return nil, fmt.Errorf("preference engine is required")
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Initialize renderers
	gameRenderer := renderer.NewGameRenderer(
		displayService.GetDisplay(),
		renderer.DefaultGameRendererConfig(),
		logger,
	)

	pregameService := pregame.NewService(
		displayService.GetDisplay(),
		pregame.DefaultServiceConfig(),
		logger,
		prefEngine,
	)

	standingsService := standings.NewService(
		displayService.GetDisplay(),
		standings.DefaultServiceConfig(),
		logger,
		prefEngine,
	)

	// Initialize postgame renderers
	postgameRenderer := renderers.NewPostgameRenderer(
		displayService.GetDisplay(),
		renderers.DefaultPostgameRenderConfig(),
		logger,
	)

	finalRenderer := renderers.NewFinalRenderer(
		displayService.GetDisplay(),
		postgameRenderer,
		renderers.DefaultFinalRenderConfig(),
		logger,
	)

	service := &Service{
		dataService:      dataService,
		displayService:   displayService,
		prefEngine:       prefEngine,
		logger:           logger,
		gameRenderer:     gameRenderer,
		pregameService:   pregameService,
		standingsService: standingsService,
		postgameRenderer: postgameRenderer,
		finalRenderer:    finalRenderer,
		config:           config,
		ctx:              ctx,
		cancel:           cancel,
		currentMode:      config.Display.PrimaryMode,
		games:            make([]models.Game, 0),
		divisions:        make([]models.Division, 0),
		updateHandlers:   make([]UpdateHandler, 0),
		rotationState: &RotationState{
			Mode:             config.Display.PrimaryMode,
			LastUpdate:       time.Now(),
			ContentBreakdown: ContentStats{},
		},
	}

	// Initialize advanced coordination components
	service.rotationManager = NewContentRotationManager(service, config.Rotation)
	service.timingCoordinator = NewTimingCoordinator(service, config.Updates)

	return service, nil
}

// Start begins the scheduler service with specified rotation preferences
func (s *Service) Start(ctx context.Context, config RotationPrefs) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.isRunning {
		return fmt.Errorf("scheduler service already running")
	}

	s.logger.Info("Starting scheduler service with mode: %d", config.Mode)

	// Apply rotation preferences
	s.applyRotationPrefs(config)

	// Start component services
	if err := s.pregameService.Start(); err != nil {
		return fmt.Errorf("failed to start pregame service: %w", err)
	}

	if err := s.standingsService.Start(); err != nil {
		return fmt.Errorf("failed to start standings service: %w", err)
	}

	// Initialize rotation state
	s.rotationState.Mode = config.Mode
	s.rotationState.LastUpdate = time.Now()
	s.currentMode = config.Mode

	// Start rotation timer
	s.startRotationTimer()

	// Start update coordination
	s.startUpdateCoordination()

	// Start advanced coordination components
	if err := s.timingCoordinator.Start(ctx); err != nil {
		return fmt.Errorf("failed to start timing coordinator: %w", err)
	}

	if err := s.rotationManager.BuildRotationQueue(ctx); err != nil {
		return fmt.Errorf("failed to build initial rotation queue: %w", err)
	}

	s.isRunning = true
	s.logger.Info("Scheduler service started successfully")

	return nil
}

// Stop gracefully shuts down the scheduler service
func (s *Service) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.isRunning {
		return nil
	}

	s.logger.Info("Stopping scheduler service")

	// Stop timers
	s.stopTimers()

	// Stop advanced coordination components
	if err := s.timingCoordinator.Stop(); err != nil {
		s.logger.Warn("Failed to stop timing coordinator: %v", err)
	}

	// Stop component services
	if err := s.pregameService.Stop(); err != nil {
		s.logger.Warn("Failed to stop pregame service: %v", err)
	}

	if err := s.standingsService.Stop(); err != nil {
		s.logger.Warn("Failed to stop standings service: %v", err)
	}

	// Cancel context
	s.cancel()

	s.isRunning = false
	s.logger.Info("Scheduler service stopped")

	return nil
}

// Pause temporarily pauses the rotation
func (s *Service) Pause() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.isRunning {
		return fmt.Errorf("scheduler service not running")
	}

	if s.isPaused {
		return fmt.Errorf("scheduler service already paused")
	}

	s.stopTimers()
	s.isPaused = true
	s.logger.Info("Scheduler service paused")

	return nil
}

// Resume resumes the rotation after pause
func (s *Service) Resume() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.isRunning {
		return fmt.Errorf("scheduler service not running")
	}

	if !s.isPaused {
		return fmt.Errorf("scheduler service not paused")
	}

	s.startRotationTimer()
	s.isPaused = false
	s.logger.Info("Scheduler service resumed")

	return nil
}

// SetGames updates the list of games for display
func (s *Service) SetGames(games []models.Game) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.games = make([]models.Game, len(games))
	copy(s.games, games)

	s.logger.Debug("Updated game list: %d games", len(games))

	// Update component services with new games
	s.updateComponentServices()

	// Rebuild rotation content
	s.rebuildRotationContent()

	// Update rotation manager with new games
	if s.rotationManager != nil {
		ctx := context.WithValue(s.ctx, "update_source", "games")
		s.rotationManager.UpdateContent(ctx)
	}

	return nil
}

// SetDivisions updates the list of divisions for standings display
func (s *Service) SetDivisions(divisions []models.Division) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.divisions = make([]models.Division, len(divisions))
	copy(s.divisions, divisions)

	s.logger.Debug("Updated division list: %d divisions", len(divisions))

	// Update standings service
	if s.standingsService != nil {
		s.standingsService.UpdateStandings(divisions)
	}

	// Rebuild rotation content
	s.rebuildRotationContent()

	// Update rotation manager with new divisions
	if s.rotationManager != nil {
		ctx := context.WithValue(s.ctx, "update_source", "divisions")
		s.rotationManager.UpdateContent(ctx)
	}

	return nil
}

// GetCurrentGame returns the currently displayed game (if any)
func (s *Service) GetCurrentGame() *models.Game {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if s.rotationState.CurrentContent.Type == ContentGame {
		if game, ok := s.rotationState.CurrentContent.Data.(models.Game); ok {
			return &game
		}
	}

	return nil
}

// NextGame advances to the next game in rotation
func (s *Service) NextGame() *models.Game {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.advanceRotation()

	if s.rotationState.CurrentContent.Type == ContentGame {
		if game, ok := s.rotationState.CurrentContent.Data.(models.Game); ok {
			return &game
		}
	}

	return nil
}

// PreviousGame goes back to the previous game in rotation
func (s *Service) PreviousGame() *models.Game {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.reverseRotation()

	if s.rotationState.CurrentContent.Type == ContentGame {
		if game, ok := s.rotationState.CurrentContent.Data.(models.Game); ok {
			return &game
		}
	}

	return nil
}

// RegisterUpdateHandler registers a handler for data updates
func (s *Service) RegisterUpdateHandler(handler UpdateHandler) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.updateHandlers = append(s.updateHandlers, handler)
	s.logger.Debug("Registered update handler")

	return nil
}

// SetUpdateInterval configures update interval for specific data type
func (s *Service) SetUpdateInterval(dataType string, interval time.Duration) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	switch dataType {
	case "live_games":
		s.config.Updates.LiveGameInterval = interval
	case "pregame":
		s.config.Updates.PregameInterval = interval
	case "standings":
		s.config.Updates.StandingsInterval = interval
	case "news":
		s.config.Updates.NewsInterval = interval
	case "weather":
		s.config.Updates.WeatherInterval = interval
	default:
		return fmt.Errorf("unknown data type: %s", dataType)
	}

	s.logger.Debug("Updated %s interval to %v", dataType, interval)
	return nil
}

// TriggerUpdate manually triggers an update for specific data type
func (s *Service) TriggerUpdate(dataType string) error {
	s.logger.Debug("Triggering manual update for: %s", dataType)

	// Notify all update handlers
	for _, handler := range s.updateHandlers {
		go func(h UpdateHandler) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			if err := h.HandleUpdate(ctx, dataType, nil); err != nil {
				s.logger.Warn("Update handler failed for %s: %v", dataType, err)
			}
		}(handler)
	}

	return nil
}

// GetStatus returns current scheduler status
func (s *Service) GetStatus() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	status := map[string]interface{}{
		"service_running": s.isRunning,
		"is_paused":       s.isPaused,
		"current_mode":    s.currentMode,
		"rotation_state":  s.rotationState,
		"content_stats": map[string]interface{}{
			"total_games":     len(s.games),
			"total_divisions": len(s.divisions),
			"total_content":   s.rotationState.TotalItems,
		},
	}

	// Add rotation manager status
	if s.rotationManager != nil {
		status["rotation_manager"] = map[string]interface{}{
			"queue_length":  s.rotationManager.GetQueueLength(),
			"current_index": s.rotationManager.GetCurrentIndex(),
			"content_stats": s.rotationManager.GetRotationStats(),
			"content_fresh": s.rotationManager.IsContentFresh(5 * time.Minute),
		}
	}

	// Add timing coordinator status
	if s.timingCoordinator != nil {
		status["timing_coordinator"] = s.timingCoordinator.GetUpdateStatus()
		status["update_schedule"] = s.timingCoordinator.GetUpdateSchedule()
	}

	return status
}

// Helper methods

// applyRotationPrefs applies rotation preferences to configuration
func (s *Service) applyRotationPrefs(prefs RotationPrefs) {
	s.currentMode = prefs.Mode

	if prefs.DisplayDuration > 0 {
		s.config.Rotation.GameDisplayDuration = prefs.DisplayDuration
	}
	if prefs.UpdateInterval > 0 {
		s.config.Updates.LiveGameInterval = prefs.UpdateInterval
	}
	if prefs.PreferredMultiplier > 0 {
		s.config.Rotation.PreferredMultiplier = prefs.PreferredMultiplier
	}

	s.config.Content.FavoriteOnlyMode = prefs.FavoriteTeamsOnly
}

// startRotationTimer begins the rotation timer
func (s *Service) startRotationTimer() {
	interval := s.config.Rotation.GameDisplayDuration
	s.rotationTicker = time.NewTicker(interval)

	go func() {
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-s.rotationTicker.C:
				if !s.isPaused {
					s.handleRotationTick()
				}
			}
		}
	}()
}

// startUpdateCoordination begins update coordination
func (s *Service) startUpdateCoordination() {
	s.updateTicker = time.NewTicker(s.config.Updates.LiveGameInterval)

	go func() {
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-s.updateTicker.C:
				if !s.isPaused {
					s.coordinateUpdates()
				}
			}
		}
	}()
}

// stopTimers stops all active timers
func (s *Service) stopTimers() {
	if s.rotationTicker != nil {
		s.rotationTicker.Stop()
		s.rotationTicker = nil
	}
	if s.updateTicker != nil {
		s.updateTicker.Stop()
		s.updateTicker = nil
	}
}

// handleRotationTick handles rotation timer events
func (s *Service) handleRotationTick() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.advanceRotation()
	s.displayCurrentContent()
}

// coordinateUpdates coordinates data updates across services
func (s *Service) coordinateUpdates() {
	// Trigger update handlers for periodic data refresh
	s.TriggerUpdate("live_games")
}

// updateComponentServices updates individual renderer services
func (s *Service) updateComponentServices() {
	// Update pregame service with games
	if s.pregameService != nil {
		s.pregameService.UpdateGames(s.games)
	}
}

// rebuildRotationContent rebuilds the rotation content list
func (s *Service) rebuildRotationContent() {
	// This will be implemented to build a prioritized list of content
	// based on current games, standings, preferences, etc.
	s.rotationState.TotalItems = len(s.games) + len(s.divisions)
	s.rotationState.ContentBreakdown = ContentStats{
		LiveGames: len(s.games),
		Standings: len(s.divisions),
	}
	s.rotationState.LastUpdate = time.Now()

	s.logger.Debug("Rebuilt rotation content: %d total items", s.rotationState.TotalItems)
}

// advanceRotation advances to the next content item
func (s *Service) advanceRotation() {
	if s.rotationState.TotalItems == 0 {
		return
	}

	s.currentIndex = (s.currentIndex + 1) % s.rotationState.TotalItems
	s.rotationState.CurrentIndex = s.currentIndex
	s.rotationState.LastUpdate = time.Now()

	s.logger.Debug("Advanced rotation to index %d/%d", s.currentIndex, s.rotationState.TotalItems)
}

// reverseRotation goes back to the previous content item
func (s *Service) reverseRotation() {
	if s.rotationState.TotalItems == 0 {
		return
	}

	s.currentIndex = (s.currentIndex - 1 + s.rotationState.TotalItems) % s.rotationState.TotalItems
	s.rotationState.CurrentIndex = s.currentIndex
	s.rotationState.LastUpdate = time.Now()

	s.logger.Debug("Reversed rotation to index %d/%d", s.currentIndex, s.rotationState.TotalItems)
}

// displayCurrentContent renders the current content item
func (s *Service) displayCurrentContent() {
	// Determine what content to display based on current mode and rotation state
	// This will coordinate between game renderer, pregame service, standings service, etc.

	switch s.currentMode {
	case ModeGamesOnly:
		s.displayGames()
	case ModePregameOnly:
		s.displayPregames()
	case ModeStandingsOnly:
		s.displayStandings()
	case ModeAuto, ModeMixed:
		s.displayMixedContent()
	case ModeFavoritesOnly:
		s.displayFavoritesOnly()
	}
}

// displayGames displays live games only
func (s *Service) displayGames() {
	if len(s.games) == 0 {
		s.logger.Debug("No games available for display")
		return
	}

	gameIndex := s.currentIndex % len(s.games)
	game := s.games[gameIndex]

	// Convert models.Game to renderer.Game
	rendererGame := &renderer.Game{
		ID:        0, // Will hash game ID string if needed
		Status:    string(game.Status),
		StartTime: &game.StartTime,
		HomeTeam: renderer.Team{
			ID:           game.HomeTeam.ID,
			Name:         game.HomeTeam.Name,
			Abbreviation: game.HomeTeam.Abbreviation,
		},
		AwayTeam: renderer.Team{
			ID:           game.AwayTeam.ID,
			Name:         game.AwayTeam.Name,
			Abbreviation: game.AwayTeam.Abbreviation,
		},
		HomeScore: game.Score.Home,
		AwayScore: game.Score.Away,
		Inning:    game.Inning,
		TopBottom: game.InningHalf,
		Balls:     game.AtBat.Count.Balls,
		Strikes:   game.AtBat.Count.Strikes,
		Outs:      game.AtBat.Outs,
	}

	ctx := context.WithValue(s.ctx, "game_id", game.ID)
	if err := s.gameRenderer.RenderGame(ctx, rendererGame); err != nil {
		s.logger.Warn("Failed to render game %s @ %s: %v",
			game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation, err)
	}
}

// displayPregames displays pregame information only
func (s *Service) displayPregames() {
	// Let the pregame service handle its own rotation
	if err := s.pregameService.DisplayPregames(); err != nil {
		s.logger.Warn("Failed to display pregames: %v", err)
	}
}

// displayStandings displays division standings only
func (s *Service) displayStandings() {
	// Let the standings service handle its own rotation
	if err := s.standingsService.DisplayStandings(); err != nil {
		s.logger.Warn("Failed to display standings: %v", err)
	}
}

// displayMixedContent displays mixed content based on availability and priorities
func (s *Service) displayMixedContent() {
	// Intelligent content selection based on time, preferences, and availability
	// This is where the scheduler adds the most value - coordinating between different content types

	// Separate games by status
	liveGames := s.filterGamesByStatus(s.games, models.StatusLive)
	finalGames := s.filterGamesByStatus(s.games, models.StatusFinal)
	hasDivisions := len(s.divisions) > 0

	if len(liveGames) > 0 {
		// Prefer live games when available
		s.displayLiveGames(liveGames)
	} else if len(finalGames) > 0 {
		// Show postgame information for final games
		s.displayPostgameGames(finalGames)
	} else if hasDivisions {
		// Fall back to standings
		s.displayStandings()
	} else {
		s.logger.Debug("No content available for mixed display")
	}
}

// displayFavoritesOnly displays only favorite team content
func (s *Service) displayFavoritesOnly() {
	// Filter content to favorite teams only
	favoriteGames := s.filterFavoriteGames(s.games)

	if len(favoriteGames) > 0 {
		gameIndex := s.currentIndex % len(favoriteGames)
		game := favoriteGames[gameIndex]

		// Convert models.Game to renderer.Game
		rendererGame := &renderer.Game{
			ID:        0, // Will hash game ID string if needed
			Status:    string(game.Status),
			StartTime: &game.StartTime,
			HomeTeam: renderer.Team{
				ID:           game.HomeTeam.ID,
				Name:         game.HomeTeam.Name,
				Abbreviation: game.HomeTeam.Abbreviation,
			},
			AwayTeam: renderer.Team{
				ID:           game.AwayTeam.ID,
				Name:         game.AwayTeam.Name,
				Abbreviation: game.AwayTeam.Abbreviation,
			},
			HomeScore: game.Score.Home,
			AwayScore: game.Score.Away,
			Inning:    game.Inning,
			TopBottom: game.InningHalf,
			Balls:     game.AtBat.Count.Balls,
			Strikes:   game.AtBat.Count.Strikes,
			Outs:      game.AtBat.Outs,
		}

		ctx := context.WithValue(s.ctx, "game_id", game.ID)
		if err := s.gameRenderer.RenderGame(ctx, rendererGame); err != nil {
			s.logger.Warn("Failed to render favorite game: %v", err)
		}
	} else {
		// Fall back to standings if no favorite games
		s.displayStandings()
	}
}

// filterFavoriteGames filters games to include only favorite teams
func (s *Service) filterFavoriteGames(games []models.Game) []models.Game {
	if s.prefEngine == nil {
		return games
	}

	var favoriteGames []models.Game
	config := s.prefEngine.GetConfig()

	for _, game := range games {
		for _, team := range config.FavoriteTeams {
			if game.HomeTeam.Abbreviation == team || game.HomeTeam.Name == team ||
				game.AwayTeam.Abbreviation == team || game.AwayTeam.Name == team {
				favoriteGames = append(favoriteGames, game)
				break
			}
		}
	}

	return favoriteGames
}

// filterGamesByStatus filters games by their status
func (s *Service) filterGamesByStatus(games []models.Game, status models.GameStatus) []models.Game {
	var filtered []models.Game
	for _, game := range games {
		if game.Status == status {
			filtered = append(filtered, game)
		}
	}
	return filtered
}

// displayLiveGames displays live games using the game renderer
func (s *Service) displayLiveGames(games []models.Game) {
	if len(games) == 0 {
		return
	}

	gameIndex := s.currentIndex % len(games)
	game := games[gameIndex]

	// Convert models.Game to renderer.Game for the game renderer
	rendererGame := &renderer.Game{
		ID:        0, // Will hash game ID string if needed
		Status:    string(game.Status),
		StartTime: &game.StartTime,
		HomeTeam: renderer.Team{
			Name:         game.HomeTeam.Name,
			Abbreviation: game.HomeTeam.Abbreviation,
		},
		AwayTeam: renderer.Team{
			Name:         game.AwayTeam.Name,
			Abbreviation: game.AwayTeam.Abbreviation,
		},
		HomeScore: game.Score.Home,
		AwayScore: game.Score.Away,
		Inning:    game.Inning,
		TopBottom: game.InningHalf,
		Balls:     game.AtBat.Count.Balls,
		Strikes:   game.AtBat.Count.Strikes,
		Outs:      game.AtBat.Outs,
	}

	ctx := context.Background()
	err := s.gameRenderer.RenderGame(ctx, rendererGame)
	if err != nil {
		s.logger.Error("Error rendering live game: %v", err)
	}
}

// displayPostgameGames displays final games using the postgame renderer
func (s *Service) displayPostgameGames(games []models.Game) {
	if len(games) == 0 {
		return
	}

	// Filter to only final games
	finalGames := make([]models.Game, 0)
	for _, game := range games {
		if game.Status == models.StatusFinal {
			finalGames = append(finalGames, game)
		}
	}

	// Update the postgame renderer with final games
	s.postgameRenderer.UpdateGames(finalGames)
}
