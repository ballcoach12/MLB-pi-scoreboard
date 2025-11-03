package renderers

import (
	"context"
	"fmt"
	"image/color"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// FinalRenderer handles the transition and display of games as they move to final status
type FinalRenderer struct {
	display          display.Display
	config           FinalRenderConfig
	logger           Logger
	postgameRenderer *PostgameRenderer
	isActive         bool
	mutex            sync.RWMutex
	stopChan         chan struct{}
	gameTransitions  map[string]*GameTransition // Track games transitioning to final
	transitionsMutex sync.RWMutex
}

// FinalRenderConfig holds configuration for final game rendering
type FinalRenderConfig struct {
	TransitionDuration time.Duration `json:"transition_duration"` // How long to show transition animation
	ShowTransition     bool          `json:"show_transition"`     // Whether to show transition animation
	TransitionText     string        `json:"transition_text"`     // Text to show during transition
	FlashCount         int           `json:"flash_count"`         // Number of flashes during transition
	FlashSpeed         time.Duration `json:"flash_speed"`         // Speed of flashing
	AutoPostgame       bool          `json:"auto_postgame"`       // Automatically show postgame after transition
	PostgameDelay      time.Duration `json:"postgame_delay"`      // Delay before showing postgame
	FontSize           int           `json:"font_size"`           // Font size for transition text
	BackgroundColor    color.Color   `json:"background_color"`    // Background color
	TransitionColor    color.Color   `json:"transition_color"`    // Transition text color
	FlashColor         color.Color   `json:"flash_color"`         // Color for flashing effect
	WinnerColor        color.Color   `json:"winner_color"`        // Winner highlight color
	FinalScoreColor    color.Color   `json:"final_score_color"`   // Final score color
}

// GameTransition tracks a game's transition to final status
type GameTransition struct {
	Game            models.Game     `json:"game"`
	TransitionStart time.Time       `json:"transition_start"`
	Phase           TransitionPhase `json:"phase"`
	FlashState      bool            `json:"flash_state"`
	LastFlash       time.Time       `json:"last_flash"`
	FlashCount      int             `json:"flash_count"`
}

// TransitionPhase represents the phase of the final transition
type TransitionPhase int

const (
	PhaseTransitionStart TransitionPhase = iota
	PhaseFlashing
	PhaseTransitionEnd
	PhaseComplete
)

// DefaultFinalRenderConfig returns default configuration for final rendering
func DefaultFinalRenderConfig() FinalRenderConfig {
	return FinalRenderConfig{
		TransitionDuration: 5 * time.Second,                // 5 second transition
		ShowTransition:     true,                           // Show transition animation
		TransitionText:     "FINAL",                        // Default transition text
		FlashCount:         6,                              // Flash 6 times
		FlashSpeed:         300 * time.Millisecond,         // Flash every 300ms
		AutoPostgame:       true,                           // Auto-show postgame
		PostgameDelay:      2 * time.Second,                // 2 second delay
		FontSize:           12,                             // Large font for transition
		BackgroundColor:    color.RGBA{0, 0, 0, 255},       // Black background
		TransitionColor:    color.RGBA{255, 255, 0, 255},   // Yellow for "FINAL"
		FlashColor:         color.RGBA{255, 0, 0, 255},     // Red for flashing
		WinnerColor:        color.RGBA{0, 255, 0, 255},     // Green for winner
		FinalScoreColor:    color.RGBA{255, 255, 255, 255}, // White for final score
	}
}

// NewFinalRenderer creates a new final game renderer
func NewFinalRenderer(display display.Display, postgameRenderer *PostgameRenderer, config FinalRenderConfig, logger Logger) *FinalRenderer {
	return &FinalRenderer{
		display:          display,
		postgameRenderer: postgameRenderer,
		config:           config,
		logger:           logger,
		stopChan:         make(chan struct{}),
		gameTransitions:  make(map[string]*GameTransition),
	}
}

// Start begins the final game rendering
func (fr *FinalRenderer) Start(ctx context.Context) error {
	fr.mutex.Lock()
	defer fr.mutex.Unlock()

	if fr.isActive {
		return fmt.Errorf("final renderer already active")
	}

	fr.isActive = true
	fr.logger.Info("Starting final renderer")

	// Start the transition monitoring goroutine
	go fr.transitionLoop(ctx)

	return nil
}

// Stop halts the final game rendering
func (fr *FinalRenderer) Stop() error {
	fr.mutex.Lock()
	defer fr.mutex.Unlock()

	if !fr.isActive {
		return nil
	}

	fr.logger.Info("Stopping final renderer")
	fr.isActive = false

	close(fr.stopChan)
	return nil
}

// OnGameFinal is called when a game transitions to final status
func (fr *FinalRenderer) OnGameFinal(game models.Game) {
	fr.transitionsMutex.Lock()
	defer fr.transitionsMutex.Unlock()

	// Check if we're already tracking this game
	if _, exists := fr.gameTransitions[game.ID]; exists {
		return
	}

	fr.logger.Info("Game transitioned to final: %s @ %s (%d-%d)",
		game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation,
		game.Score.Away, game.Score.Home)

	// Create new transition
	transition := &GameTransition{
		Game:            game,
		TransitionStart: time.Now(),
		Phase:           PhaseTransitionStart,
		FlashState:      false,
		LastFlash:       time.Now(),
		FlashCount:      0,
	}

	fr.gameTransitions[game.ID] = transition

	// If configured to show transitions, start the transition display
	if fr.config.ShowTransition {
		go fr.handleGameTransition(transition)
	}
}

// RemoveTransition removes a completed transition
func (fr *FinalRenderer) RemoveTransition(gameID string) {
	fr.transitionsMutex.Lock()
	defer fr.transitionsMutex.Unlock()

	delete(fr.gameTransitions, gameID)
}

// GetActiveTransitions returns the currently active transitions
func (fr *FinalRenderer) GetActiveTransitions() map[string]*GameTransition {
	fr.transitionsMutex.RLock()
	defer fr.transitionsMutex.RUnlock()

	// Return a copy to avoid race conditions
	transitions := make(map[string]*GameTransition)
	for k, v := range fr.gameTransitions {
		transitions[k] = v
	}
	return transitions
}

// transitionLoop monitors and manages game transitions
func (fr *FinalRenderer) transitionLoop(ctx context.Context) {
	defer fr.logger.Info("Final renderer transition loop stopped")

	ticker := time.NewTicker(100 * time.Millisecond) // 10 FPS for smooth animation
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-fr.stopChan:
			return
		case <-ticker.C:
			fr.updateTransitions()
		}
	}
}

// updateTransitions updates all active game transitions
func (fr *FinalRenderer) updateTransitions() {
	fr.transitionsMutex.Lock()
	defer fr.transitionsMutex.Unlock()

	now := time.Now()
	for gameID, transition := range fr.gameTransitions {
		updated := fr.updateTransition(transition, now)

		if updated && transition.Phase == PhaseComplete {
			// Transition is complete, remove it
			delete(fr.gameTransitions, gameID)

			// If auto-postgame is enabled, trigger postgame display
			if fr.config.AutoPostgame && fr.postgameRenderer != nil {
				time.AfterFunc(fr.config.PostgameDelay, func() {
					fr.postgameRenderer.UpdateGames([]models.Game{transition.Game})
				})
			}
		}
	}
}

// updateTransition updates a single game transition
func (fr *FinalRenderer) updateTransition(transition *GameTransition, now time.Time) bool {
	elapsed := now.Sub(transition.TransitionStart)

	switch transition.Phase {
	case PhaseTransitionStart:
		// Initial phase - display "FINAL" announcement
		fr.renderTransitionStart(transition)

		// Move to flashing phase after a brief moment
		if elapsed > 500*time.Millisecond {
			transition.Phase = PhaseFlashing
			transition.LastFlash = now
		}

	case PhaseFlashing:
		// Flashing phase - alternate colors to draw attention
		if now.Sub(transition.LastFlash) >= fr.config.FlashSpeed {
			transition.FlashState = !transition.FlashState
			transition.LastFlash = now

			if transition.FlashState {
				transition.FlashCount++
			}

			fr.renderTransitionFlash(transition)

			// Move to end phase after enough flashes
			if transition.FlashCount >= fr.config.FlashCount {
				transition.Phase = PhaseTransitionEnd
			}
		}

	case PhaseTransitionEnd:
		// End phase - show final score
		fr.renderTransitionEnd(transition)

		// Complete the transition after total duration
		if elapsed >= fr.config.TransitionDuration {
			transition.Phase = PhaseComplete
			return true
		}

	case PhaseComplete:
		// Transition is complete
		return true
	}

	return false
}

// renderTransitionStart renders the initial "FINAL" announcement
func (fr *FinalRenderer) renderTransitionStart(transition *GameTransition) error {
	canvas := fr.display.GetCanvas()
	bounds := canvas.Bounds()

	canvas.Clear()

	// Large "FINAL" text
	font := fr.getFont()
	finalText := fr.config.TransitionText

	// Center the text
	textWidth := len(finalText) * 8 // Approximate character width
	textX := (bounds.Max.X - textWidth) / 2
	textY := bounds.Max.Y / 2

	if err := canvas.DrawText(finalText, textX, textY, fr.config.TransitionColor, font); err != nil {
		return fmt.Errorf("failed to draw transition text: %v", err)
	}

	return fr.display.Show()
}

// renderTransitionFlash renders the flashing transition effect
func (fr *FinalRenderer) renderTransitionFlash(transition *GameTransition) error {
	canvas := fr.display.GetCanvas()
	bounds := canvas.Bounds()

	canvas.Clear()

	font := fr.getFont()
	game := transition.Game

	// Flash between final text and score
	if transition.FlashState {
		// Show "FINAL" in flash color
		finalText := fr.config.TransitionText
		textWidth := len(finalText) * 8
		textX := (bounds.Max.X - textWidth) / 2
		textY := bounds.Max.Y/2 - 4

		if err := canvas.DrawText(finalText, textX, textY, fr.config.FlashColor, font); err != nil {
			return fmt.Errorf("failed to draw flash text: %v", err)
		}

		// Show score below
		scoreText := fmt.Sprintf("%s %d - %d %s",
			game.AwayTeam.Abbreviation, game.Score.Away,
			game.Score.Home, game.HomeTeam.Abbreviation)

		scoreWidth := len(scoreText) * 6
		scoreX := (bounds.Max.X - scoreWidth) / 2
		scoreY := bounds.Max.Y/2 + 6

		if err := canvas.DrawText(scoreText, scoreX, scoreY, fr.config.FinalScoreColor, font); err != nil {
			return fmt.Errorf("failed to draw flash score: %v", err)
		}
	} else {
		// Show winner highlighted
		winner := game.HomeTeam.Abbreviation
		winScore := game.Score.Home
		loseScore := game.Score.Away

		if game.Score.Away > game.Score.Home {
			winner = game.AwayTeam.Abbreviation
			winScore = game.Score.Away
			loseScore = game.Score.Home
		}

		winText := fmt.Sprintf("%s WINS %d-%d", winner, winScore, loseScore)
		textWidth := len(winText) * 6
		textX := (bounds.Max.X - textWidth) / 2
		textY := bounds.Max.Y / 2

		if err := canvas.DrawText(winText, textX, textY, fr.config.WinnerColor, font); err != nil {
			return fmt.Errorf("failed to draw winner text: %v", err)
		}
	}

	return fr.display.Show()
}

// renderTransitionEnd renders the final transition display
func (fr *FinalRenderer) renderTransitionEnd(transition *GameTransition) error {
	canvas := fr.display.GetCanvas()
	bounds := canvas.Bounds()

	canvas.Clear()

	font := fr.getFont()
	game := transition.Game

	// Game header
	gameText := fmt.Sprintf("%s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	headerY := 8
	if err := canvas.DrawText(gameText, 2, headerY, fr.config.TransitionColor, font); err != nil {
		return fmt.Errorf("failed to draw game header: %v", err)
	}

	// Final score with winner highlighted
	scoreY := bounds.Max.Y/2 + 2
	awayColor := fr.config.FinalScoreColor
	homeColor := fr.config.FinalScoreColor

	if game.Score.Away > game.Score.Home {
		awayColor = fr.config.WinnerColor
	} else if game.Score.Home > game.Score.Away {
		homeColor = fr.config.WinnerColor
	}

	// Away team score
	awayText := fmt.Sprintf("%s: %d", game.AwayTeam.Abbreviation, game.Score.Away)
	if err := canvas.DrawText(awayText, 2, scoreY, awayColor, font); err != nil {
		return fmt.Errorf("failed to draw away score: %v", err)
	}

	// Home team score
	homeText := fmt.Sprintf("%s: %d", game.HomeTeam.Abbreviation, game.Score.Home)
	homeY := scoreY + 8
	if err := canvas.DrawText(homeText, 2, homeY, homeColor, font); err != nil {
		return fmt.Errorf("failed to draw home score: %v", err)
	}

	// "FINAL" indicator
	finalY := bounds.Max.Y - 8
	if err := canvas.DrawText("FINAL", 2, finalY, fr.config.TransitionColor, font); err != nil {
		return fmt.Errorf("failed to draw final indicator: %v", err)
	}

	return fr.display.Show()
}

// handleGameTransition manages the complete transition for a single game
func (fr *FinalRenderer) handleGameTransition(transition *GameTransition) {
	fr.logger.Debug("Starting transition display for game %s", transition.Game.ID)

	// The actual transition rendering is handled by the main loop
	// This function could be used for additional transition logic if needed

	// Wait for the transition to complete
	for {
		fr.transitionsMutex.RLock()
		t, exists := fr.gameTransitions[transition.Game.ID]
		fr.transitionsMutex.RUnlock()

		if !exists || t.Phase == PhaseComplete {
			break
		}

		time.Sleep(100 * time.Millisecond)
	}

	fr.logger.Debug("Transition display completed for game %s", transition.Game.ID)
}

// getFont returns the font to use for text rendering
func (fr *FinalRenderer) getFont() display.Font {
	// Return nil to use default font - actual implementation would load font based on config.FontSize
	return nil
}

// IsActive returns whether the renderer is currently active
func (fr *FinalRenderer) IsActive() bool {
	fr.mutex.RLock()
	defer fr.mutex.RUnlock()
	return fr.isActive
}

// GetConfig returns the current renderer configuration
func (fr *FinalRenderer) GetConfig() FinalRenderConfig {
	return fr.config
}

// UpdateConfig updates the renderer configuration
func (fr *FinalRenderer) UpdateConfig(config FinalRenderConfig) {
	fr.config = config
	fr.logger.Info("Final renderer configuration updated")
}

// HasActiveTransitions returns true if there are any active transitions
func (fr *FinalRenderer) HasActiveTransitions() bool {
	fr.transitionsMutex.RLock()
	defer fr.transitionsMutex.RUnlock()
	return len(fr.gameTransitions) > 0
}

// GetTransitionCount returns the number of active transitions
func (fr *FinalRenderer) GetTransitionCount() int {
	fr.transitionsMutex.RLock()
	defer fr.transitionsMutex.RUnlock()
	return len(fr.gameTransitions)
}
