package renderers

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// PostgameRenderer handles the display of completed MLB games with final scores and statistics
type PostgameRenderer struct {
	display      display.Display
	config       PostgameRenderConfig
	logger       Logger
	isActive     bool
	mutex        sync.RWMutex
	stopChan     chan struct{}
	updateChan   chan []models.Game
	currentGames []models.Game
	currentIndex int
	displayStart time.Time
	elementIndex int // For rotating between different postgame elements
	elementStart time.Time
}

// PostgameRenderConfig holds configuration for postgame rendering
type PostgameRenderConfig struct {
	DisplayDuration    time.Duration `json:"display_duration"`     // How long each game displays
	ElementDuration    time.Duration `json:"element_duration"`     // How long each element (score, pitcher, etc.) displays
	MaxGames           int           `json:"max_games"`            // Maximum completed games to rotate through
	ShowWinningPitcher bool          `json:"show_winning_pitcher"` // Display winning pitcher info
	ShowLosingPitcher  bool          `json:"show_losing_pitcher"`  // Display losing pitcher info
	ShowSavePitcher    bool          `json:"show_save_pitcher"`    // Display save pitcher info
	ShowHomeRuns       bool          `json:"show_home_runs"`       // Display home run information
	ShowGameStats      bool          `json:"show_game_stats"`      // Display game statistics
	ShowAttendance     bool          `json:"show_attendance"`      // Display attendance figures
	ShowDuration       bool          `json:"show_duration"`        // Display game duration
	CompactMode        bool          `json:"compact_mode"`         // Use compact display format
	ScrollSpeed        int           `json:"scroll_speed"`         // Pixels per second for scrolling text
	FontSize           int           `json:"font_size"`            // Font size for text
	MaxAge             time.Duration `json:"max_age"`              // Maximum age of games to display
	BackgroundColor    color.Color   `json:"background_color"`     // Background color
	ScoreColor         color.Color   `json:"score_color"`          // Final score color
	WinnerColor        color.Color   `json:"winner_color"`         // Winning team color
	LoserColor         color.Color   `json:"loser_color"`          // Losing team color
	PitcherColor       color.Color   `json:"pitcher_color"`        // Pitcher info color
	StatsColor         color.Color   `json:"stats_color"`          // Statistics color
	HeaderColor        color.Color   `json:"header_color"`         // Header/label color
}

// PostgameElement represents different elements that can be displayed for a postgame
type PostgameElement int

const (
	ElementFinalScore PostgameElement = iota
	ElementWinningPitcher
	ElementLosingPitcher
	ElementSavePitcher
	ElementHomeRuns
	ElementGameStats
	ElementAttendance
	ElementDuration
)

// DefaultPostgameRenderConfig returns default configuration for postgame rendering
func DefaultPostgameRenderConfig() PostgameRenderConfig {
	return PostgameRenderConfig{
		DisplayDuration:    20 * time.Second, // 20 seconds per game
		ElementDuration:    4 * time.Second,  // 4 seconds per element
		MaxGames:           10,               // Show up to 10 completed games
		ShowWinningPitcher: true,
		ShowLosingPitcher:  true,
		ShowSavePitcher:    true,
		ShowHomeRuns:       true,
		ShowGameStats:      true,
		ShowAttendance:     false, // Skip attendance to save space
		ShowDuration:       false, // Skip duration to save space
		CompactMode:        false,
		ScrollSpeed:        30,                             // 30 pixels per second
		FontSize:           8,                              // 8px font
		MaxAge:             24 * time.Hour,                 // Show games from last 24 hours
		BackgroundColor:    color.RGBA{0, 0, 0, 255},       // Black background
		ScoreColor:         color.RGBA{255, 255, 255, 255}, // White for scores
		WinnerColor:        color.RGBA{0, 255, 0, 255},     // Green for winner
		LoserColor:         color.RGBA{192, 192, 192, 255}, // Gray for loser
		PitcherColor:       color.RGBA{255, 255, 0, 255},   // Yellow for pitchers
		StatsColor:         color.RGBA{0, 192, 255, 255},   // Light blue for stats
		HeaderColor:        color.RGBA{255, 255, 255, 255}, // White for headers
	}
}

// NewPostgameRenderer creates a new postgame display renderer
func NewPostgameRenderer(display display.Display, config PostgameRenderConfig, logger Logger) *PostgameRenderer {
	return &PostgameRenderer{
		display:      display,
		config:       config,
		logger:       logger,
		stopChan:     make(chan struct{}),
		updateChan:   make(chan []models.Game, 10),
		currentGames: make([]models.Game, 0),
		currentIndex: 0,
		elementIndex: 0,
	}
}

// Start begins the postgame display rendering
func (pr *PostgameRenderer) Start(ctx context.Context) error {
	pr.mutex.Lock()
	defer pr.mutex.Unlock()

	if pr.isActive {
		return fmt.Errorf("postgame renderer already active")
	}

	pr.isActive = true
	pr.logger.Info("Starting postgame renderer")

	// Start the rendering goroutine
	go pr.renderLoop(ctx)

	return nil
}

// Stop halts the postgame display rendering
func (pr *PostgameRenderer) Stop() error {
	pr.mutex.Lock()
	defer pr.mutex.Unlock()

	if !pr.isActive {
		return nil
	}

	pr.logger.Info("Stopping postgame renderer")
	pr.isActive = false

	close(pr.stopChan)
	return nil
}

// UpdateGames updates the completed games to be displayed
func (pr *PostgameRenderer) UpdateGames(games []models.Game) {
	// Filter to only show completed games within the max age
	var completedGames []models.Game
	now := time.Now()

	for _, game := range games {
		if game.Status == models.StatusFinal {
			// Check if game is within the max age limit
			if now.Sub(game.LastUpdated) <= pr.config.MaxAge {
				completedGames = append(completedGames, game)
			}
		}
	}

	// Limit to max games
	if len(completedGames) > pr.config.MaxGames {
		completedGames = completedGames[:pr.config.MaxGames]
	}

	pr.logger.Debug("Updating postgame renderer with %d completed games (filtered from %d total)",
		len(completedGames), len(games))

	select {
	case pr.updateChan <- completedGames:
	default:
		pr.logger.Warn("Postgame update channel full, dropping update")
	}
}

// renderLoop is the main rendering loop that handles postgame display
func (pr *PostgameRenderer) renderLoop(ctx context.Context) {
	defer pr.logger.Info("Postgame renderer loop stopped")

	ticker := time.NewTicker(50 * time.Millisecond) // 20 FPS update rate
	defer ticker.Stop()

	pr.displayStart = time.Now()
	pr.elementStart = time.Now()

	for {
		select {
		case <-ctx.Done():
			return
		case <-pr.stopChan:
			return
		case games := <-pr.updateChan:
			pr.currentGames = games
			pr.currentIndex = 0
			pr.elementIndex = 0
			pr.displayStart = time.Now()
			pr.elementStart = time.Now()
			pr.logger.Debug("Postgame renderer received %d games", len(games))

		case <-ticker.C:
			if len(pr.currentGames) == 0 {
				// No completed games to display, show placeholder
				pr.renderNoGames()
				continue
			}

			// Check if it's time to rotate to next element
			if time.Since(pr.elementStart) > pr.config.ElementDuration {
				pr.elementIndex++

				// If we've shown all elements for this game, move to next game
				if pr.elementIndex >= pr.getElementCount() {
					pr.elementIndex = 0
					pr.currentIndex = (pr.currentIndex + 1) % len(pr.currentGames)
					pr.displayStart = time.Now()
					pr.logger.Debug("Rotating to postgame %d of %d", pr.currentIndex+1, len(pr.currentGames))
				}

				pr.elementStart = time.Now()
			}

			// Render current postgame element
			if err := pr.renderPostgameElement(pr.currentGames[pr.currentIndex], PostgameElement(pr.elementIndex)); err != nil {
				pr.logger.Error("Failed to render postgame element: %v", err)
			}
		}
	}
}

// renderPostgameElement renders a specific element of a completed game
func (pr *PostgameRenderer) renderPostgameElement(game models.Game, element PostgameElement) error {
	canvas := pr.display.GetCanvas()
	canvas.Clear()

	if pr.config.CompactMode {
		return pr.renderCompactPostgame(canvas, game, element)
	} else {
		return pr.renderFullPostgame(canvas, game, element)
	}
}

// renderFullPostgame renders a postgame element in full detail mode
func (pr *PostgameRenderer) renderFullPostgame(canvas display.Canvas, game models.Game, element PostgameElement) error {
	bounds := canvas.Bounds()
	font := pr.getFont()

	switch element {
	case ElementFinalScore:
		return pr.renderFinalScore(canvas, game, font, bounds)
	case ElementWinningPitcher:
		if pr.config.ShowWinningPitcher && game.Postgame != nil && game.Postgame.WinningPitcher != nil {
			return pr.renderPitcherInfo(canvas, "W", *game.Postgame.WinningPitcher, game, font, bounds)
		}
	case ElementLosingPitcher:
		if pr.config.ShowLosingPitcher && game.Postgame != nil && game.Postgame.LosingPitcher != nil {
			return pr.renderPitcherInfo(canvas, "L", *game.Postgame.LosingPitcher, game, font, bounds)
		}
	case ElementSavePitcher:
		if pr.config.ShowSavePitcher && game.Postgame != nil && game.Postgame.SavePitcher != nil {
			return pr.renderPitcherInfo(canvas, "S", *game.Postgame.SavePitcher, game, font, bounds)
		}
	case ElementHomeRuns:
		if pr.config.ShowHomeRuns && game.Postgame != nil && len(game.Postgame.HomeRuns) > 0 {
			return pr.renderHomeRuns(canvas, game, font, bounds)
		}
	case ElementGameStats:
		if pr.config.ShowGameStats && game.Postgame != nil {
			return pr.renderGameStats(canvas, game, font, bounds)
		}
	case ElementAttendance:
		if pr.config.ShowAttendance && game.Postgame != nil && game.Postgame.Attendance > 0 {
			return pr.renderAttendance(canvas, game, font, bounds)
		}
	case ElementDuration:
		if pr.config.ShowDuration && game.Postgame != nil && game.Postgame.Duration > 0 {
			return pr.renderDuration(canvas, game, font, bounds)
		}
	}

	// If we get here, skip this element
	return pr.display.Show()
}

// renderFinalScore renders the final score of the game
func (pr *PostgameRenderer) renderFinalScore(canvas display.Canvas, game models.Game, font display.Font, bounds image.Rectangle) error {
	// Game header
	gameHeader := fmt.Sprintf("%s @ %s - Final", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	if err := canvas.DrawText(gameHeader, 2, 10, pr.config.HeaderColor, font); err != nil {
		return fmt.Errorf("failed to draw game header: %v", err)
	}

	// Final score
	scoreText := fmt.Sprintf("%d - %d", game.Score.Away, game.Score.Home)

	centerY := bounds.Max.Y/2 + 2
	if err := canvas.DrawText(scoreText, 2, centerY, pr.config.ScoreColor, font); err != nil {
		return fmt.Errorf("failed to draw score: %v", err)
	}

	// Extra innings indicator
	if game.Postgame != nil && game.Postgame.FinalScore.ExtraInnings {
		extraText := fmt.Sprintf("(%d innings)", game.Postgame.FinalScore.InningsTotal)
		if err := canvas.DrawText(extraText, 2, bounds.Max.Y-8, pr.config.StatsColor, font); err != nil {
			pr.logger.Warn("Failed to draw extra innings text: %v", err)
		}
	}

	return pr.display.Show()
}

// renderPitcherInfo renders pitcher information (W/L/S)
func (pr *PostgameRenderer) renderPitcherInfo(canvas display.Canvas, decision string, pitcher models.Player, game models.Game, font display.Font, bounds image.Rectangle) error {
	// Header
	decisionName := map[string]string{"W": "Win", "L": "Loss", "S": "Save"}[decision]
	header := fmt.Sprintf("%s @ %s - %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation, decisionName)
	if err := canvas.DrawText(header, 2, 10, pr.config.HeaderColor, font); err != nil {
		return fmt.Errorf("failed to draw header: %v", err)
	}

	// Pitcher name and decision
	pitcherText := fmt.Sprintf("%s (%s)", pitcher.Name, decision)
	centerY := bounds.Max.Y/2 + 2
	if err := canvas.DrawText(pitcherText, 2, centerY, pr.config.PitcherColor, font); err != nil {
		return fmt.Errorf("failed to draw pitcher info: %v", err)
	}

	// ERA if available
	if pitcher.ERA > 0 {
		eraText := fmt.Sprintf("ERA: %.2f", pitcher.ERA)
		if err := canvas.DrawText(eraText, 2, bounds.Max.Y-8, pr.config.StatsColor, font); err != nil {
			pr.logger.Warn("Failed to draw ERA: %v", err)
		}
	}

	return pr.display.Show()
}

// renderHomeRuns renders home run information
func (pr *PostgameRenderer) renderHomeRuns(canvas display.Canvas, game models.Game, font display.Font, bounds image.Rectangle) error {
	// Header
	header := fmt.Sprintf("%s @ %s - Home Runs", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	if err := canvas.DrawText(header, 2, 8, pr.config.HeaderColor, font); err != nil {
		return fmt.Errorf("failed to draw header: %v", err)
	}

	// Show first few home runs
	hrCount := len(game.Postgame.HomeRuns)
	displayCount := hrCount
	if hrCount > 3 {
		displayCount = 3 // Limit display to first 3 HRs
	}

	y := 18
	for i := 0; i < displayCount; i++ {
		hr := game.Postgame.HomeRuns[i]
		hrText := fmt.Sprintf("%s (%s)", hr.Player.Name, hr.Team)
		if hr.RBI > 1 {
			hrText = fmt.Sprintf("%s %d-run", hrText, hr.RBI)
		}

		if err := canvas.DrawText(hrText, 2, y, pr.config.StatsColor, font); err != nil {
			pr.logger.Warn("Failed to draw home run %d: %v", i, err)
		}
		y += 8
	}

	// Show total if more than displayed
	if hrCount > displayCount {
		totalText := fmt.Sprintf("...and %d more", hrCount-displayCount)
		if err := canvas.DrawText(totalText, 2, y, pr.config.StatsColor, font); err != nil {
			pr.logger.Warn("Failed to draw HR total: %v", err)
		}
	}

	return pr.display.Show()
}

// renderGameStats renders game statistics
func (pr *PostgameRenderer) renderGameStats(canvas display.Canvas, game models.Game, font display.Font, bounds image.Rectangle) error {
	// Header
	header := fmt.Sprintf("%s @ %s - Stats", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	if err := canvas.DrawText(header, 2, 10, pr.config.HeaderColor, font); err != nil {
		return fmt.Errorf("failed to draw header: %v", err)
	}

	// Hits
	hitsText := fmt.Sprintf("H: %d-%d", game.Score.Hits.Away, game.Score.Hits.Home)
	if err := canvas.DrawText(hitsText, 2, bounds.Max.Y/2-2, pr.config.StatsColor, font); err != nil {
		return fmt.Errorf("failed to draw hits: %v", err)
	}

	// Errors
	errorsText := fmt.Sprintf("E: %d-%d", game.Score.Errors.Away, game.Score.Errors.Home)
	if err := canvas.DrawText(errorsText, 2, bounds.Max.Y/2+6, pr.config.StatsColor, font); err != nil {
		return fmt.Errorf("failed to draw errors: %v", err)
	}

	return pr.display.Show()
}

// renderAttendance renders attendance information
func (pr *PostgameRenderer) renderAttendance(canvas display.Canvas, game models.Game, font display.Font, bounds image.Rectangle) error {
	header := fmt.Sprintf("%s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	if err := canvas.DrawText(header, 2, 10, pr.config.HeaderColor, font); err != nil {
		return fmt.Errorf("failed to draw header: %v", err)
	}

	attText := fmt.Sprintf("Attendance: %d", game.Postgame.Attendance)
	if err := canvas.DrawText(attText, 2, bounds.Max.Y/2+2, pr.config.StatsColor, font); err != nil {
		return fmt.Errorf("failed to draw attendance: %v", err)
	}

	return pr.display.Show()
}

// renderDuration renders game duration
func (pr *PostgameRenderer) renderDuration(canvas display.Canvas, game models.Game, font display.Font, bounds image.Rectangle) error {
	header := fmt.Sprintf("%s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	if err := canvas.DrawText(header, 2, 10, pr.config.HeaderColor, font); err != nil {
		return fmt.Errorf("failed to draw header: %v", err)
	}

	hours := int(game.Postgame.Duration.Hours())
	minutes := int(game.Postgame.Duration.Minutes()) % 60
	durationText := fmt.Sprintf("Duration: %d:%02d", hours, minutes)

	if err := canvas.DrawText(durationText, 2, bounds.Max.Y/2+2, pr.config.StatsColor, font); err != nil {
		return fmt.Errorf("failed to draw duration: %v", err)
	}

	return pr.display.Show()
}

// renderCompactPostgame renders a postgame element in compact mode
func (pr *PostgameRenderer) renderCompactPostgame(canvas display.Canvas, game models.Game, element PostgameElement) error {
	bounds := canvas.Bounds()
	font := pr.getFont()

	var displayText string
	var textColor color.Color = pr.config.ScoreColor

	switch element {
	case ElementFinalScore:
		winner := game.HomeTeam.Abbreviation
		loser := game.AwayTeam.Abbreviation
		winScore := game.Score.Home
		loseScore := game.Score.Away

		if game.Score.Away > game.Score.Home {
			winner = game.AwayTeam.Abbreviation
			loser = game.HomeTeam.Abbreviation
			winScore = game.Score.Away
			loseScore = game.Score.Home
		}

		displayText = fmt.Sprintf("%s beat %s %d-%d", winner, loser, winScore, loseScore)
		textColor = pr.config.WinnerColor

	case ElementWinningPitcher:
		if game.Postgame != nil && game.Postgame.WinningPitcher != nil {
			displayText = fmt.Sprintf("W: %s", game.Postgame.WinningPitcher.Name)
			textColor = pr.config.PitcherColor
		}

	case ElementLosingPitcher:
		if game.Postgame != nil && game.Postgame.LosingPitcher != nil {
			displayText = fmt.Sprintf("L: %s", game.Postgame.LosingPitcher.Name)
			textColor = pr.config.PitcherColor
		}

	case ElementSavePitcher:
		if game.Postgame != nil && game.Postgame.SavePitcher != nil {
			displayText = fmt.Sprintf("S: %s", game.Postgame.SavePitcher.Name)
			textColor = pr.config.PitcherColor
		}

	case ElementHomeRuns:
		if game.Postgame != nil && len(game.Postgame.HomeRuns) > 0 {
			hrCount := len(game.Postgame.HomeRuns)
			if hrCount == 1 {
				hr := game.Postgame.HomeRuns[0]
				displayText = fmt.Sprintf("HR: %s (%s)", hr.Player.Name, hr.Team)
			} else {
				displayText = fmt.Sprintf("%d Home Runs", hrCount)
			}
			textColor = pr.config.StatsColor
		}

	default:
		displayText = fmt.Sprintf("%s @ %s Final", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	}

	if displayText == "" {
		return pr.display.Show() // Skip empty elements
	}

	// Truncate if too long for display
	maxLen := bounds.Max.X / 6 // Approximate character width
	if len(displayText) > maxLen {
		displayText = displayText[:maxLen-3] + "..."
	}

	textY := bounds.Max.Y / 2
	if err := canvas.DrawText(displayText, 2, textY, textColor, font); err != nil {
		return fmt.Errorf("failed to draw compact postgame: %v", err)
	}

	return pr.display.Show()
}

// renderNoGames displays a message when no completed games are available
func (pr *PostgameRenderer) renderNoGames() error {
	canvas := pr.display.GetCanvas()
	bounds := canvas.Bounds()

	canvas.Clear()

	noGamesText := "No completed games"
	textX := (bounds.Max.X - len(noGamesText)*6) / 2 // Center horizontally (approximate)
	textY := bounds.Max.Y / 2                        // Center vertically

	font := pr.getFont()

	if err := canvas.DrawText(noGamesText, textX, textY, pr.config.ScoreColor, font); err != nil {
		return fmt.Errorf("failed to draw no games text: %v", err)
	}

	return pr.display.Show()
}

// getElementCount returns the number of elements to display for each game
func (pr *PostgameRenderer) getElementCount() int {
	count := 1 // Always show final score

	if pr.config.ShowWinningPitcher {
		count++
	}
	if pr.config.ShowLosingPitcher {
		count++
	}
	if pr.config.ShowSavePitcher {
		count++
	}
	if pr.config.ShowHomeRuns {
		count++
	}
	if pr.config.ShowGameStats {
		count++
	}
	if pr.config.ShowAttendance {
		count++
	}
	if pr.config.ShowDuration {
		count++
	}

	return count
}

// getFont returns the font to use for text rendering
func (pr *PostgameRenderer) getFont() display.Font {
	// Return nil to use default font - actual implementation would load font based on config.FontSize
	return nil
}

// IsActive returns whether the renderer is currently active
func (pr *PostgameRenderer) IsActive() bool {
	pr.mutex.RLock()
	defer pr.mutex.RUnlock()
	return pr.isActive
}

// GetConfig returns the current renderer configuration
func (pr *PostgameRenderer) GetConfig() PostgameRenderConfig {
	return pr.config
}

// UpdateConfig updates the renderer configuration
func (pr *PostgameRenderer) UpdateConfig(config PostgameRenderConfig) {
	pr.config = config
	pr.logger.Info("Postgame renderer configuration updated")
}

// GetCurrentGame returns the currently displayed game
func (pr *PostgameRenderer) GetCurrentGame() *models.Game {
	pr.mutex.RLock()
	defer pr.mutex.RUnlock()

	if len(pr.currentGames) == 0 || pr.currentIndex >= len(pr.currentGames) {
		return nil
	}

	return &pr.currentGames[pr.currentIndex]
}

// SetCurrentIndex manually sets the current game index
func (pr *PostgameRenderer) SetCurrentIndex(index int) {
	pr.mutex.Lock()
	defer pr.mutex.Unlock()

	if len(pr.currentGames) > 0 && index >= 0 && index < len(pr.currentGames) {
		pr.currentIndex = index
		pr.elementIndex = 0
		pr.displayStart = time.Now() // Reset display timer
		pr.elementStart = time.Now() // Reset element timer
		pr.logger.Debug("Manually set postgame index to %d", index)
	}
}
