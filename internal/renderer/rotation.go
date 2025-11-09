package renderer

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/api/mlb"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/preferences"
)

// RotationManager manages the rotation between multiple games
type RotationManager struct {
	renderer         *GameRenderer
	games            []*Game
	currentIndex     int
	isRunning        bool
	stopChan         chan struct{}
	mutex            sync.RWMutex
	config           RotationConfig
	logger           Logger
	preferenceEngine *preferences.Engine          // New: preference-based game prioritization
	priorityManager  *preferences.PriorityManager // New: rotation strategy management
}

// RotationConfig configures the rotation behavior
type RotationConfig struct {
	// Timing
	LiveGameDuration  time.Duration `json:"live_game_duration"`  // Time to show live games
	PreGameDuration   time.Duration `json:"pregame_duration"`    // Time to show pregame info
	FinalGameDuration time.Duration `json:"final_game_duration"` // Time to show final scores

	// Preferences
	PrioritizeLiveGames bool `json:"prioritize_live_games"` // Show live games more often
	PrioritizeFavorites bool `json:"prioritize_favorites"`  // Show favorite teams more often
	OnlyShowLiveGames   bool `json:"only_show_live_games"`  // Only show games in progress
	OnlyShowToday       bool `json:"only_show_today"`       // Only show today's games

	// Favorite teams (team IDs or abbreviations)
	FavoriteTeams []string `json:"favorite_teams"`
}

// NewRotationManager creates a new rotation manager
func NewRotationManager(
	renderer *GameRenderer,
	config RotationConfig,
	logger Logger,
	preferenceEngine *preferences.Engine,
	priorityManager *preferences.PriorityManager,
) *RotationManager {
	return &RotationManager{
		renderer:         renderer,
		games:            make([]*Game, 0),
		currentIndex:     0,
		isRunning:        false,
		stopChan:         make(chan struct{}),
		config:           config,
		logger:           logger,
		preferenceEngine: preferenceEngine,
		priorityManager:  priorityManager,
	}
}

// UpdateGames updates the list of games to rotate through
func (rm *RotationManager) UpdateGames(gameDataList []*mlb.GameData) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	// Convert GameData to Game objects and use preference-based prioritization
	games := make([]*Game, 0, len(gameDataList))

	for _, gameData := range gameDataList {
		if game := NewGameFromGameData(gameData); game != nil {
			// Apply basic filters first
			if rm.shouldIncludeGame(game) {
				games = append(games, game)
			}
		}
	}

	// Use preference engine to enhance prioritization if available
	if rm.preferenceEngine != nil {
		games = rm.prioritizeGamesWithPreferences(games)
	} else {
		// Fallback to existing prioritization
		games = rm.prioritizeGames(games)
	}

	rm.games = games

	// Reset index if it's out of bounds
	if rm.currentIndex >= len(rm.games) {
		rm.currentIndex = 0
	}

	rm.logger.Info("Updated game rotation: %d games (with preferences)", len(games))
	return nil
}

// UpdateRendererGames updates the list of renderer games directly
func (rm *RotationManager) UpdateRendererGames(games []*Game) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	// Filter games
	filteredGames := make([]*Game, 0, len(games))
	for _, game := range games {
		if rm.shouldIncludeGame(game) {
			filteredGames = append(filteredGames, game)
		}
	}

	// Sort games by priority
	filteredGames = rm.prioritizeGames(filteredGames)

	rm.games = filteredGames

	// Reset index if it's out of bounds
	if rm.currentIndex >= len(rm.games) {
		rm.currentIndex = 0
	}

	rm.logger.Info("Updated game rotation: %d games", len(filteredGames))
	return nil
}

// Start begins the rotation loop
func (rm *RotationManager) Start(ctx context.Context) error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if rm.isRunning {
		return fmt.Errorf("rotation manager is already running")
	}

	rm.isRunning = true
	rm.logger.Info("Starting game rotation manager")

	go rm.rotationLoop(ctx)
	return nil
}

// Stop stops the rotation loop
func (rm *RotationManager) Stop() error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if !rm.isRunning {
		return nil
	}

	rm.isRunning = false
	close(rm.stopChan)
	rm.logger.Info("Stopped game rotation manager")
	return nil
}

// rotationLoop is the main rotation logic
func (rm *RotationManager) rotationLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Second) // Check every second
	defer ticker.Stop()

	var lastRotation time.Time

	for {
		select {
		case <-ctx.Done():
			rm.logger.Info("Rotation loop stopped due to context cancellation")
			return
		case <-rm.stopChan:
			rm.logger.Info("Rotation loop stopped")
			return
		case <-ticker.C:
			// Check if it's time to rotate
			if rm.shouldRotate(lastRotation) {
				if err := rm.rotateToNext(); err != nil {
					rm.logger.Error("Failed to rotate to next game: %v", err)
				} else {
					lastRotation = time.Now()
				}
			}

			// Render current game
			if err := rm.renderCurrentGame(ctx); err != nil {
				rm.logger.Error("Failed to render current game: %v", err)
			}
		}
	}
}

// shouldRotate determines if it's time to rotate to the next game
func (rm *RotationManager) shouldRotate(lastRotation time.Time) bool {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	if len(rm.games) <= 1 {
		return false // No rotation needed
	}

	if lastRotation.IsZero() {
		return true // First rotation
	}

	currentGame := rm.getCurrentGame()
	if currentGame == nil {
		return true
	}

	// Determine rotation interval based on game status
	var interval time.Duration
	switch currentGame.Status {
	case "Live", "In Progress":
		interval = rm.config.LiveGameDuration
	case "Final", "Game Over":
		interval = rm.config.FinalGameDuration
	default:
		interval = rm.config.PreGameDuration
	}

	return time.Since(lastRotation) >= interval
}

// rotateToNext moves to the next game in the rotation
func (rm *RotationManager) rotateToNext() error {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if len(rm.games) == 0 {
		return fmt.Errorf("no games to rotate")
	}

	rm.currentIndex = (rm.currentIndex + 1) % len(rm.games)

	currentGame := rm.games[rm.currentIndex]
	rm.logger.Debug("Rotated to game: %s @ %s (%s)",
		currentGame.AwayTeam.Abbreviation,
		currentGame.HomeTeam.Abbreviation,
		currentGame.Status)

	return nil
}

// renderCurrentGame renders the current game
func (rm *RotationManager) renderCurrentGame(ctx context.Context) error {
	rm.mutex.RLock()
	currentGame := rm.getCurrentGame()
	rm.mutex.RUnlock()

	rm.logger.Info("!!! renderCurrentGame called - game is nil: %v !!!", currentGame == nil)

	if currentGame == nil {
		// No games to show, maybe show a message
		return rm.renderNoGamesMessage()
	}

	return rm.renderer.RenderGame(ctx, currentGame)
}

// getCurrentGame returns the current game (without locking)
func (rm *RotationManager) getCurrentGame() *Game {
	if len(rm.games) == 0 || rm.currentIndex >= len(rm.games) {
		return nil
	}
	return rm.games[rm.currentIndex]
}

// renderNoGamesMessage displays a message when no games are available
func (rm *RotationManager) renderNoGamesMessage() error {
	canvas := rm.renderer.canvas
	display := rm.renderer.display

	canvas.Clear()

	// Show "NO GAMES" message
	width := display.Width()
	message := "NO GAMES"
	textWidth, _ := rm.renderer.font.MeasureString(message)
	x := (width - textWidth) / 2
	if x < 0 {
		x = 1
	}

	err := canvas.DrawText(message, x, 8, rm.renderer.config.Colors.Text, rm.renderer.font)
	if err != nil {
		return err
	}

	// Show current time
	timeStr := time.Now().Format("3:04 PM")
	timeWidth, _ := rm.renderer.smallFont.MeasureString(timeStr)
	x = (width - timeWidth) / 2
	if x < 0 {
		x = 1
	}

	err = canvas.DrawText(timeStr, x, 20, rm.renderer.config.Colors.Status, rm.renderer.smallFont)
	if err != nil {
		return err
	}

	return display.Show()
}

// shouldIncludeGame determines if a game should be included in rotation
func (rm *RotationManager) shouldIncludeGame(game *Game) bool {
	// Filter by status if configured
	if rm.config.OnlyShowLiveGames {
		switch game.Status {
		case "Live", "In Progress":
			// Include live games
		default:
			return false
		}
	}

	// Filter by date if configured
	if rm.config.OnlyShowToday && game.StartTime != nil {
		today := time.Now().Truncate(24 * time.Hour)
		gameDate := game.StartTime.Truncate(24 * time.Hour)
		if !gameDate.Equal(today) {
			return false
		}
	}

	return true
}

// prioritizeGames sorts games by priority
func (rm *RotationManager) prioritizeGames(games []*Game) []*Game {
	if !rm.config.PrioritizeLiveGames && !rm.config.PrioritizeFavorites {
		return games // No prioritization
	}

	// Simple priority: live games first, then favorites, then others
	var liveGames, favoriteGames, otherGames []*Game

	for _, game := range games {
		isLive := game.Status == "Live" || game.Status == "In Progress"
		isFavorite := rm.isFavoriteGame(game)

		if isLive && rm.config.PrioritizeLiveGames {
			liveGames = append(liveGames, game)
		} else if isFavorite && rm.config.PrioritizeFavorites {
			favoriteGames = append(favoriteGames, game)
		} else {
			otherGames = append(otherGames, game)
		}
	}

	// Combine in priority order
	result := make([]*Game, 0, len(games))
	result = append(result, liveGames...)
	result = append(result, favoriteGames...)
	result = append(result, otherGames...)

	return result
}

// isFavoriteGame checks if a game involves favorite teams
func (rm *RotationManager) isFavoriteGame(game *Game) bool {
	for _, favorite := range rm.config.FavoriteTeams {
		if game.HomeTeam.Abbreviation == favorite || game.HomeTeam.Name == favorite ||
			game.AwayTeam.Abbreviation == favorite || game.AwayTeam.Name == favorite {
			return true
		}
	}
	return false
}

// GetStatus returns the current rotation status
func (rm *RotationManager) GetStatus() map[string]interface{} {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	status := map[string]interface{}{
		"is_running":    rm.isRunning,
		"total_games":   len(rm.games),
		"current_index": rm.currentIndex,
	}

	if currentGame := rm.getCurrentGame(); currentGame != nil {
		status["current_game"] = map[string]interface{}{
			"away_team": currentGame.AwayTeam.Abbreviation,
			"home_team": currentGame.HomeTeam.Abbreviation,
			"status":    currentGame.Status,
		}
	}

	return status
}

// prioritizeGamesWithPreferences uses the preference engine to sort games
func (rm *RotationManager) prioritizeGamesWithPreferences(games []*Game) []*Game {
	if rm.preferenceEngine == nil {
		return rm.prioritizeGames(games) // Fallback to default
	}

	ctx := context.Background()

	// Convert renderer Games to models.Game
	modelGames := make([]models.Game, 0, len(games))
	gameMap := make(map[string]*Game) // To map back to renderer games

	for _, game := range games {
		modelGame := rm.convertToModelGame(game)
		modelGames = append(modelGames, modelGame)
		gameMap[fmt.Sprintf("%d", game.ID)] = game
	}

	// Get prioritized games using preference engine
	prioritizedGames, err := rm.preferenceEngine.PrioritizeGames(ctx, modelGames)
	if err != nil {
		rm.logger.Warn("Preference prioritization failed, using default: %v", err)
		return rm.prioritizeGames(games)
	}

	// Convert back to renderer Games maintaining order
	result := make([]*Game, 0, len(prioritizedGames))
	for _, priorityGame := range prioritizedGames {
		if rendererGame, exists := gameMap[priorityGame.Game.ID]; exists {
			result = append(result, rendererGame)
		}
	}

	// Add any missing games that weren't prioritized
	for _, game := range games {
		found := false
		for _, resultGame := range result {
			if resultGame.ID == game.ID {
				found = true
				break
			}
		}
		if !found {
			result = append(result, game)
		}
	}

	return result
}

// convertToModelGame converts renderer.Game to models.Game
func (rm *RotationManager) convertToModelGame(game *Game) models.Game {
	startTime := time.Now()
	if game.StartTime != nil {
		startTime = *game.StartTime
	}

	return models.Game{
		ID:     fmt.Sprintf("%d", game.ID),
		Date:   startTime,
		Status: models.GameStatus(game.Status),
		Inning: game.Inning,
		HomeTeam: models.Team{
			Name:         game.HomeTeam.Name,
			Abbreviation: game.HomeTeam.Abbreviation,
		},
		AwayTeam: models.Team{
			Name:         game.AwayTeam.Name,
			Abbreviation: game.AwayTeam.Abbreviation,
		},
		Score: models.Score{
			Home: game.HomeScore,
			Away: game.AwayScore,
		},
		StartTime:   startTime,
		LastUpdated: time.Now(),
	}
}

// DefaultRotationConfig returns default rotation configuration
func DefaultRotationConfig() RotationConfig {
	return RotationConfig{
		LiveGameDuration:    time.Second * 10, // Show live games for 10 seconds
		PreGameDuration:     time.Second * 8,  // Show pregame info for 8 seconds
		FinalGameDuration:   time.Second * 6,  // Show final scores for 6 seconds
		PrioritizeLiveGames: true,
		PrioritizeFavorites: true,
		OnlyShowLiveGames:   false,
		OnlyShowToday:       true,
		FavoriteTeams:       []string{},
	}
}
