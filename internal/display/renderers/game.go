package renderers

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// LiveGameRenderer handles the display of live MLB game information
type LiveGameRenderer struct {
	display     display.Display
	config      LiveGameRenderConfig
	logger      Logger
	isActive    bool
	mutex       sync.RWMutex
	stopChan    chan struct{}
	updateChan  chan *models.Game
	currentGame *models.Game
	lastUpdate  time.Time
	blinkState  bool
	blinkTicker *time.Ticker
}

// LiveGameRenderConfig holds configuration for live game rendering
type LiveGameRenderConfig struct {
	UpdateInterval    time.Duration `json:"update_interval"`     // How often to refresh display
	BlinkInterval     time.Duration `json:"blink_interval"`      // How fast to blink indicators
	ShowAtBat         bool          `json:"show_at_bat"`         // Display current at-bat info
	ShowBases         bool          `json:"show_bases"`          // Display base runner status
	ShowCount         bool          `json:"show_count"`          // Display ball/strike count
	ShowInning        bool          `json:"show_inning"`         // Display current inning
	ShowPitchCount    bool          `json:"show_pitch_count"`    // Display pitch count
	CompactMode       bool          `json:"compact_mode"`        // Use compact layout for small displays
	AnimateUpdates    bool          `json:"animate_updates"`     // Animate score changes
	HighlightChanges  bool          `json:"highlight_changes"`   // Highlight recent changes
	ChangeHighlightMs int           `json:"change_highlight_ms"` // How long to highlight changes

	// Colors
	BackgroundColor   color.Color `json:"background_color"`
	HomeTeamColor     color.Color `json:"home_team_color"`
	AwayTeamColor     color.Color `json:"away_team_color"`
	ScoreColor        color.Color `json:"score_color"`
	InningColor       color.Color `json:"inning_color"`
	CountColor        color.Color `json:"count_color"`
	BaseColor         color.Color `json:"base_color"`
	BaseOccupiedColor color.Color `json:"base_occupied_color"`
	AlertColor        color.Color `json:"alert_color"`
	HighlightColor    color.Color `json:"highlight_color"`
}

// DefaultLiveGameRenderConfig returns default configuration
func DefaultLiveGameRenderConfig() LiveGameRenderConfig {
	return LiveGameRenderConfig{
		UpdateInterval:    1 * time.Second,        // Refresh every second
		BlinkInterval:     500 * time.Millisecond, // Blink twice per second
		ShowAtBat:         true,
		ShowBases:         true,
		ShowCount:         true,
		ShowInning:        true,
		ShowPitchCount:    false, // Might be too much info for small display
		CompactMode:       true,  // Default to compact for LED matrix
		AnimateUpdates:    false, // Keep simple for LED matrix
		HighlightChanges:  true,
		ChangeHighlightMs: 3000, // Highlight for 3 seconds

		BackgroundColor:   color.RGBA{0, 0, 0, 255},       // Black
		HomeTeamColor:     color.RGBA{255, 255, 255, 255}, // White
		AwayTeamColor:     color.RGBA{200, 200, 200, 255}, // Light Gray
		ScoreColor:        color.RGBA{255, 255, 0, 255},   // Yellow
		InningColor:       color.RGBA{0, 255, 0, 255},     // Green
		CountColor:        color.RGBA{255, 165, 0, 255},   // Orange
		BaseColor:         color.RGBA{100, 100, 100, 255}, // Dark Gray
		BaseOccupiedColor: color.RGBA{255, 255, 255, 255}, // White
		AlertColor:        color.RGBA{255, 0, 0, 255},     // Red
		HighlightColor:    color.RGBA{0, 255, 255, 255},   // Cyan
	}
}

// NewLiveGameRenderer creates a new live game renderer
func NewLiveGameRenderer(display display.Display, config LiveGameRenderConfig, logger Logger) *LiveGameRenderer {
	return &LiveGameRenderer{
		display:     display,
		config:      config,
		logger:      logger,
		stopChan:    make(chan struct{}),
		updateChan:  make(chan *models.Game, 5), // Buffer for game updates
		blinkTicker: time.NewTicker(config.BlinkInterval),
	}
}

// Start begins the live game rendering
func (lgr *LiveGameRenderer) Start(ctx context.Context) error {
	lgr.mutex.Lock()
	defer lgr.mutex.Unlock()

	if lgr.isActive {
		return fmt.Errorf("live game renderer already active")
	}

	lgr.isActive = true
	lgr.logger.Info("Starting live game renderer")

	// Start the rendering goroutine
	go lgr.renderLoop(ctx)

	return nil
}

// Stop halts the live game rendering
func (lgr *LiveGameRenderer) Stop() error {
	lgr.mutex.Lock()
	defer lgr.mutex.Unlock()

	if !lgr.isActive {
		return nil
	}

	lgr.logger.Info("Stopping live game renderer")
	lgr.isActive = false

	lgr.blinkTicker.Stop()
	close(lgr.stopChan)
	return nil
}

// UpdateGame updates the game being displayed
func (lgr *LiveGameRenderer) UpdateGame(game *models.Game) {
	if game == nil {
		return
	}

	lgr.logger.Debug("Updating live game renderer: %s @ %s (%s)",
		game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation, game.Status)

	select {
	case lgr.updateChan <- game:
	default:
		lgr.logger.Warn("Game update channel full, dropping update")
	}
}

// renderLoop is the main rendering loop
func (lgr *LiveGameRenderer) renderLoop(ctx context.Context) {
	defer lgr.logger.Info("Live game renderer loop stopped")

	ticker := time.NewTicker(lgr.config.UpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-lgr.stopChan:
			return
		case game := <-lgr.updateChan:
			lgr.mutex.Lock()
			lgr.currentGame = game
			lgr.lastUpdate = time.Now()
			lgr.mutex.Unlock()

		case <-ticker.C:
			if err := lgr.renderCurrentGame(); err != nil {
				lgr.logger.Error("Failed to render game: %v", err)
			}

		case <-lgr.blinkTicker.C:
			lgr.blinkState = !lgr.blinkState
		}
	}
}

// renderCurrentGame renders the current game state
func (lgr *LiveGameRenderer) renderCurrentGame() error {
	lgr.mutex.RLock()
	game := lgr.currentGame
	lgr.mutex.RUnlock()

	if game == nil {
		return lgr.renderNoGame()
	}

	canvas := lgr.display.GetCanvas()
	bounds := canvas.Bounds()

	// Clear canvas
	canvas.Clear()

	switch game.Status {
	case models.StatusLive:
		return lgr.renderLiveGame(canvas, bounds, game)
	case models.StatusPreview:
		return lgr.renderPreviewGame(canvas, bounds, game)
	case models.StatusFinal:
		return lgr.renderFinalGame(canvas, bounds, game)
	default:
		return lgr.renderGenericGame(canvas, bounds, game)
	}
}

// renderLiveGame renders a live game with full details
func (lgr *LiveGameRenderer) renderLiveGame(canvas display.Canvas, bounds image.Rectangle, game *models.Game) error {
	font := lgr.getFont()

	if lgr.config.CompactMode && bounds.Max.Y <= 32 {
		return lgr.renderCompactLiveGame(canvas, bounds, game, font)
	}

	// Standard layout for larger displays
	y := 2

	// Team abbreviations and scores (top line)
	awayText := fmt.Sprintf("%s %2d", game.AwayTeam.Abbreviation, game.Score.Away)
	homeText := fmt.Sprintf("%s %2d", game.HomeTeam.Abbreviation, game.Score.Home)

	canvas.DrawText(awayText, 2, y, lgr.config.AwayTeamColor, font)
	canvas.DrawText(homeText, 2, y+10, lgr.config.HomeTeamColor, font)

	// Inning display (right side)
	if lgr.config.ShowInning {
		inningText := lgr.formatInning(game.Inning, game.InningHalf)
		inningX := bounds.Max.X - len(inningText)*6 - 2
		canvas.DrawText(inningText, inningX, y, lgr.config.InningColor, font)
	}

	// At-bat information (middle section)
	if lgr.config.ShowAtBat && bounds.Max.Y >= 24 {
		y += 20
		lgr.renderAtBatInfo(canvas, bounds, game, font, y)
	}

	return lgr.display.Show()
}

// renderCompactLiveGame renders a live game in compact mode for small displays
func (lgr *LiveGameRenderer) renderCompactLiveGame(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font) error {
	// Top line: Away team and score
	awayLine := fmt.Sprintf("%s %d", game.AwayTeam.Abbreviation, game.Score.Away)
	canvas.DrawText(awayLine, 2, 8, lgr.config.AwayTeamColor, font)

	// Show inning on right side of top line
	if lgr.config.ShowInning {
		inningText := lgr.formatInning(game.Inning, game.InningHalf)
		inningX := bounds.Max.X - len(inningText)*6 - 2
		canvas.DrawText(inningText, inningX, 8, lgr.config.InningColor, font)
	}

	// Bottom line: Home team and score
	homeLine := fmt.Sprintf("%s %d", game.HomeTeam.Abbreviation, game.Score.Home)
	canvas.DrawText(homeLine, 2, 24, lgr.config.HomeTeamColor, font)

	// Show count and bases if space allows
	if lgr.config.ShowCount && bounds.Max.X >= 64 {
		countText := fmt.Sprintf("%d-%d", game.AtBat.Count.Balls, game.AtBat.Count.Strikes)
		countX := bounds.Max.X - len(countText)*6 - 2
		canvas.DrawText(countText, countX, 24, lgr.config.CountColor, font)
	}

	// Show bases as simple indicators
	if lgr.config.ShowBases {
		lgr.renderCompactBases(canvas, bounds, game.AtBat.Bases)
	}

	return lgr.display.Show()
}

// renderAtBatInfo renders current at-bat information
func (lgr *LiveGameRenderer) renderAtBatInfo(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font, startY int) {
	y := startY

	// Batter name
	batterText := fmt.Sprintf("BAT: %s", lgr.formatPlayerName(game.AtBat.Batter.Name))
	canvas.DrawText(batterText, 2, y, lgr.config.HomeTeamColor, font)

	// Count
	if lgr.config.ShowCount {
		countText := fmt.Sprintf("%d-%d (%d outs)",
			game.AtBat.Count.Balls,
			game.AtBat.Count.Strikes,
			game.AtBat.Outs)
		countX := bounds.Max.X - len(countText)*6 - 2
		canvas.DrawText(countText, countX, y, lgr.config.CountColor, font)
	}

	// Bases (if enabled and space allows)
	if lgr.config.ShowBases && bounds.Max.Y >= 32 {
		lgr.renderBases(canvas, bounds, game.AtBat.Bases, y+8)
	}
}

// renderBases renders base runner status
func (lgr *LiveGameRenderer) renderBases(canvas display.Canvas, bounds image.Rectangle, bases models.Bases, y int) {
	// Diamond layout: 2nd base at top, 1st and 3rd at bottom
	centerX := bounds.Max.X / 2

	// Second base
	secondColor := lgr.config.BaseColor
	if bases.Second {
		secondColor = lgr.config.BaseOccupiedColor
	}
	canvas.FillRect(centerX-1, y, 3, 3, secondColor)

	// First base
	firstColor := lgr.config.BaseColor
	if bases.First {
		firstColor = lgr.config.BaseOccupiedColor
	}
	canvas.FillRect(centerX+8, y+6, 3, 3, firstColor)

	// Third base
	thirdColor := lgr.config.BaseColor
	if bases.Third {
		thirdColor = lgr.config.BaseOccupiedColor
	}
	canvas.FillRect(centerX-8, y+6, 3, 3, thirdColor)

	// Home plate (always empty during at-bat)
	canvas.FillRect(centerX-1, y+12, 3, 3, lgr.config.BaseColor)
}

// renderCompactBases renders bases in compact mode using single pixels
func (lgr *LiveGameRenderer) renderCompactBases(canvas display.Canvas, bounds image.Rectangle, bases models.Bases) {
	// Simple 3-pixel indicator at bottom right
	baseX := bounds.Max.X - 8
	baseY := 30

	// Three dots representing the bases
	canvas.Set(baseX, baseY, lgr.getBaseColor(bases.First))      // 1st
	canvas.Set(baseX+2, baseY-2, lgr.getBaseColor(bases.Second)) // 2nd
	canvas.Set(baseX+4, baseY, lgr.getBaseColor(bases.Third))    // 3rd
}

// getBaseColor returns color for base status
func (lgr *LiveGameRenderer) getBaseColor(occupied bool) color.Color {
	if occupied {
		return lgr.config.BaseOccupiedColor
	}
	return lgr.config.BaseColor
}

// renderPreviewGame renders a game that hasn't started yet
func (lgr *LiveGameRenderer) renderPreviewGame(canvas display.Canvas, bounds image.Rectangle, game *models.Game) error {
	font := lgr.getFont()

	// Show matchup
	matchupText := fmt.Sprintf("%s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	textX := (bounds.Max.X - len(matchupText)*6) / 2
	canvas.DrawText(matchupText, textX, 10, lgr.config.HomeTeamColor, font)

	// Show start time
	startTimeText := game.StartTime.Format("3:04 PM")
	timeX := (bounds.Max.X - len(startTimeText)*6) / 2
	canvas.DrawText(startTimeText, timeX, 22, lgr.config.InningColor, font)

	return lgr.display.Show()
}

// renderFinalGame renders a completed game
func (lgr *LiveGameRenderer) renderFinalGame(canvas display.Canvas, bounds image.Rectangle, game *models.Game) error {
	font := lgr.getFont()

	// Show final scores
	awayText := fmt.Sprintf("%s %d", game.AwayTeam.Abbreviation, game.Score.Away)
	homeText := fmt.Sprintf("%s %d", game.HomeTeam.Abbreviation, game.Score.Home)

	canvas.DrawText(awayText, 2, 10, lgr.config.AwayTeamColor, font)
	canvas.DrawText(homeText, 2, 22, lgr.config.HomeTeamColor, font)

	// Show "FINAL" indicator
	finalText := "FINAL"
	finalX := bounds.Max.X - len(finalText)*6 - 2
	canvas.DrawText(finalText, finalX, 16, lgr.config.AlertColor, font)

	return lgr.display.Show()
}

// renderGenericGame renders other game states
func (lgr *LiveGameRenderer) renderGenericGame(canvas display.Canvas, bounds image.Rectangle, game *models.Game) error {
	font := lgr.getFont()

	// Show teams and status
	matchupText := fmt.Sprintf("%s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	statusText := string(game.Status)

	textX := (bounds.Max.X - len(matchupText)*6) / 2
	statusX := (bounds.Max.X - len(statusText)*6) / 2

	canvas.DrawText(matchupText, textX, 10, lgr.config.HomeTeamColor, font)
	canvas.DrawText(statusText, statusX, 22, lgr.config.AlertColor, font)

	return lgr.display.Show()
}

// renderNoGame displays message when no game is available
func (lgr *LiveGameRenderer) renderNoGame() error {
	canvas := lgr.display.GetCanvas()
	bounds := canvas.Bounds()

	canvas.Clear()

	noGameText := "No live game"
	textX := (bounds.Max.X - len(noGameText)*6) / 2
	textY := bounds.Max.Y / 2

	font := lgr.getFont()
	canvas.DrawText(noGameText, textX, textY, lgr.config.HomeTeamColor, font)

	return lgr.display.Show()
}

// formatInning formats inning display (e.g., "T7", "B9", "7")
func (lgr *LiveGameRenderer) formatInning(inning int, half string) string {
	if half == "" {
		return strconv.Itoa(inning)
	}

	prefix := "T"
	if strings.ToLower(half) == "bottom" {
		prefix = "B"
	}

	return fmt.Sprintf("%s%d", prefix, inning)
}

// formatPlayerName shortens player names for display
func (lgr *LiveGameRenderer) formatPlayerName(name string) string {
	parts := strings.Fields(name)
	if len(parts) >= 2 {
		// Use first initial and last name
		return fmt.Sprintf("%s. %s", string(parts[0][0]), parts[len(parts)-1])
	}
	return name
}

// getFont returns the font for text rendering
func (lgr *LiveGameRenderer) getFont() display.Font {
	// Return default font - actual implementation would use font from display package
	return nil
}

// IsActive returns whether the renderer is currently active
func (lgr *LiveGameRenderer) IsActive() bool {
	lgr.mutex.RLock()
	defer lgr.mutex.RUnlock()
	return lgr.isActive
}

// GetCurrentGame returns the current game being displayed
func (lgr *LiveGameRenderer) GetCurrentGame() *models.Game {
	lgr.mutex.RLock()
	defer lgr.mutex.RUnlock()
	return lgr.currentGame
}

// GetConfig returns the current renderer configuration
func (lgr *LiveGameRenderer) GetConfig() LiveGameRenderConfig {
	return lgr.config
}

// UpdateConfig updates the renderer configuration
func (lgr *LiveGameRenderer) UpdateConfig(config LiveGameRenderConfig) {
	lgr.config = config

	// Update blink ticker if interval changed
	lgr.blinkTicker.Stop()
	lgr.blinkTicker = time.NewTicker(config.BlinkInterval)

	lgr.logger.Info("Live game renderer configuration updated")
}
