package renderer

import (
	"context"
	"fmt"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/data"
)

// Service manages the complete rendering system
type Service struct {
	gameRenderer    *GameRenderer
	rotationManager *RotationManager
	dataService     *data.Service
	displayService  *display.Service
	config          ServiceConfig
	logger          Logger
	ctx             context.Context
	cancel          context.CancelFunc
	isRunning       bool
}

// ServiceConfig configures the rendering service
type ServiceConfig struct {
	GameRenderer GameRendererConfig `json:"game_renderer"`
	Rotation     RotationConfig     `json:"rotation"`
	UpdateRate   time.Duration      `json:"update_rate"` // How often to fetch new data
}

// NewService creates a new rendering service
func NewService(
	displayService *display.Service,
	dataService *data.Service,
	config ServiceConfig,
	logger Logger,
) (*Service, error) {

	if displayService == nil {
		return nil, fmt.Errorf("display service is required")
	}

	if dataService == nil {
		return nil, fmt.Errorf("data service is required")
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Create game renderer - pass the display SERVICE not the underlying display
	// This ensures the Service's Show() method (with frame handler) is called
	gameRenderer := NewGameRenderer(
		displayService, // Pass the service, not displayService.GetDisplay()
		config.GameRenderer,
		logger,
	)

	// Create rotation manager (preference components can be added later)
	rotationManager := NewRotationManager(
		gameRenderer,
		config.Rotation,
		logger,
		nil, // preference engine - will be integrated later
		nil, // priority manager - will be integrated later
	)

	return &Service{
		gameRenderer:    gameRenderer,
		rotationManager: rotationManager,
		dataService:     dataService,
		displayService:  displayService,
		config:          config,
		logger:          logger,
		ctx:             ctx,
		cancel:          cancel,
		isRunning:       false,
	}, nil
}

// Start starts the rendering service
func (s *Service) Start() error {
	if s.isRunning {
		return fmt.Errorf("rendering service is already running")
	}

	s.logger.Info("Starting rendering service...")

	// Start the rotation manager
	if err := s.rotationManager.Start(s.ctx); err != nil {
		return fmt.Errorf("failed to start rotation manager: %w", err)
	}

	// Start the data update loop
	go s.dataUpdateLoop()

	s.isRunning = true
	s.logger.Info("Rendering service started successfully")

	return nil
}

// Stop stops the rendering service
func (s *Service) Stop() error {
	if !s.isRunning {
		return nil
	}

	s.logger.Info("Stopping rendering service...")

	// Cancel context to stop all goroutines
	s.cancel()

	// Stop rotation manager
	if err := s.rotationManager.Stop(); err != nil {
		s.logger.Error("Error stopping rotation manager: %v", err)
	}

	s.isRunning = false
	s.logger.Info("Rendering service stopped")

	return nil
}

// dataUpdateLoop periodically fetches new game data
func (s *Service) dataUpdateLoop() {
	ticker := time.NewTicker(s.config.UpdateRate)
	defer ticker.Stop()

	// Initial data fetch
	s.updateGameData()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.updateGameData()
		}
	}
}

// updateGameData fetches new game data and updates rotation
func (s *Service) updateGameData() {
	s.logger.Debug("Updating game data...")

	// Get today's games
	modelsGames, err := s.dataService.GetTodaysGames(s.ctx)
	if err != nil {
		s.logger.Error("Failed to fetch today's games: %v", err)
		return
	}

	// Convert models.Game to renderer.Game
	games := make([]*Game, 0, len(modelsGames))
	for _, modelGame := range modelsGames {
		if game := s.convertModelGame(modelGame); game != nil {
			games = append(games, game)
		}
	}

	// Update rotation manager with converted games
	if err := s.rotationManager.UpdateRendererGames(games); err != nil {
		s.logger.Error("Failed to update rotation games: %v", err)
		return
	}

	s.logger.Debug("Game data updated successfully: %d games", len(games))
}

// RenderSingleGame renders a specific game (bypassing rotation)
func (s *Service) RenderSingleGame(gameData interface{}) error {
	// This could be used for testing or manual game selection
	// Implementation depends on specific requirements
	return fmt.Errorf("single game rendering not implemented yet")
}

// GetStatus returns the current service status
func (s *Service) GetStatus() map[string]interface{} {
	status := map[string]interface{}{
		"is_running": s.isRunning,
	}

	if s.rotationManager != nil {
		status["rotation"] = s.rotationManager.GetStatus()
	}

	return status
}

// IsRunning returns true if the service is running
func (s *Service) IsRunning() bool {
	return s.isRunning
}

// convertModelGame converts a models.Game to renderer.Game
func (s *Service) convertModelGame(modelGame models.Game) *Game {
	// Convert string ID to int (hash or use a default)
	gameID := 0
	// In a real implementation, you might parse the ID string or hash it

	game := &Game{
		ID:        gameID,
		Status:    string(modelGame.Status),
		StartTime: &modelGame.StartTime,
		HomeTeam: Team{
			ID:           modelGame.HomeTeam.ID,
			Name:         modelGame.HomeTeam.Name,
			Abbreviation: modelGame.HomeTeam.Abbreviation,
		},
		AwayTeam: Team{
			ID:           modelGame.AwayTeam.ID,
			Name:         modelGame.AwayTeam.Name,
			Abbreviation: modelGame.AwayTeam.Abbreviation,
		},
		HomeScore:      modelGame.Score.Home,
		AwayScore:      modelGame.Score.Away,
		Inning:         modelGame.Inning,
		TopBottom:      modelGame.InningHalf,
		Balls:          modelGame.AtBat.Count.Balls,
		Strikes:        modelGame.AtBat.Count.Strikes,
		Outs:           modelGame.AtBat.Outs,
		RunnerOnFirst:  modelGame.AtBat.Bases.First,
		RunnerOnSecond: modelGame.AtBat.Bases.Second,
		RunnerOnThird:  modelGame.AtBat.Bases.Third,
	}

	return game
}

// DefaultServiceConfig returns default service configuration
func DefaultServiceConfig() ServiceConfig {
	return ServiceConfig{
		GameRenderer: DefaultGameRendererConfig(),
		Rotation:     DefaultRotationConfig(),
		UpdateRate:   time.Minute * 2, // Update every 2 minutes
	}
}
