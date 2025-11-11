package renderers

import (
	"fmt"
	"image"
	"image/color"
	"strconv"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// ScoreRenderer handles specialized score display functionality
type ScoreRenderer struct {
	config ScoreRenderConfig
	logger Logger
}

// ScoreRenderConfig holds configuration for score rendering
type ScoreRenderConfig struct {
	ShowInningByInning bool `json:"show_inning_by_inning"` // Show line score
	ShowHits           bool `json:"show_hits"`             // Display hit totals
	ShowErrors         bool `json:"show_errors"`           // Display error totals
	CompactMode        bool `json:"compact_mode"`          // Use compact layout
	AnimateChanges     bool `json:"animate_changes"`       // Animate score updates
	HighlightDuration  int  `json:"highlight_duration"`    // How long to highlight changes (ms)

	// Colors
	BackgroundColor color.Color `json:"background_color"`
	HomeTeamColor   color.Color `json:"home_team_color"`
	AwayTeamColor   color.Color `json:"away_team_color"`
	ScoreColor      color.Color `json:"score_color"`
	TotalScoreColor color.Color `json:"total_score_color"`
	HeaderColor     color.Color `json:"header_color"`
	HighlightColor  color.Color `json:"highlight_color"`
}

// DefaultScoreRenderConfig returns default configuration
func DefaultScoreRenderConfig() ScoreRenderConfig {
	return ScoreRenderConfig{
		ShowInningByInning: true,
		ShowHits:           true,
		ShowErrors:         true,
		CompactMode:        false,
		AnimateChanges:     false,
		HighlightDuration:  2000, // 2 seconds

		BackgroundColor: color.RGBA{0, 0, 0, 255},       // Black
		HomeTeamColor:   color.RGBA{255, 255, 255, 255}, // White
		AwayTeamColor:   color.RGBA{200, 200, 200, 255}, // Light Gray
		ScoreColor:      color.RGBA{255, 255, 0, 255},   // Yellow
		TotalScoreColor: color.RGBA{0, 255, 0, 255},     // Green
		HeaderColor:     color.RGBA{0, 200, 255, 255},   // Light Blue
		HighlightColor:  color.RGBA{255, 0, 0, 255},     // Red
	}
}

// NewScoreRenderer creates a new score renderer
func NewScoreRenderer(config ScoreRenderConfig, logger Logger) *ScoreRenderer {
	return &ScoreRenderer{
		config: config,
		logger: logger,
	}
}

// RenderScore renders the complete score display for a game
func (sr *ScoreRenderer) RenderScore(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font) error {
	if game == nil {
		return fmt.Errorf("game is nil")
	}

	canvas.Clear()

	if sr.config.CompactMode || bounds.Max.Y <= 32 {
		return sr.renderCompactScore(canvas, bounds, game, font)
	}

	return sr.renderFullScore(canvas, bounds, game, font)
}

// renderFullScore renders a complete scoreboard with inning-by-inning breakdown
func (sr *ScoreRenderer) renderFullScore(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font) error {
	startY := 2
	currentY := startY

	// Header row with inning numbers
	if sr.config.ShowInningByInning && len(game.Score.Inning) > 0 {
		currentY = sr.renderInningHeader(canvas, bounds, game, font, currentY)
		currentY += 10
	}

	// Away team score line
	currentY = sr.renderTeamScoreLine(canvas, bounds, game, font, currentY, true) // true = away team
	currentY += 8

	// Home team score line
	currentY = sr.renderTeamScoreLine(canvas, bounds, game, font, currentY, false) // false = home team
	currentY += 12

	// Totals (Runs, Hits, Errors)
	if sr.config.ShowHits || sr.config.ShowErrors {
		sr.renderTotals(canvas, bounds, game, font, currentY)
	}

	return nil
}

// renderCompactScore renders a compact score display
func (sr *ScoreRenderer) renderCompactScore(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font) error {
	// Simple two-line display
	awayLine := fmt.Sprintf("%s: %d", game.AwayTeam.Abbreviation, game.Score.Away)
	homeLine := fmt.Sprintf("%s: %d", game.HomeTeam.Abbreviation, game.Score.Home)

	canvas.DrawText(awayLine, 2, 8, sr.config.AwayTeamColor, font)
	canvas.DrawText(homeLine, 2, 24, sr.config.HomeTeamColor, font)

	// Show R-H-E totals if space allows
	if bounds.Max.X >= 64 && (sr.config.ShowHits || sr.config.ShowErrors) {
		awayRHE := fmt.Sprintf("%d-%d-%d", game.Score.Away, game.Score.Hits.Away, game.Score.Errors.Away)
		homeRHE := fmt.Sprintf("%d-%d-%d", game.Score.Home, game.Score.Hits.Home, game.Score.Errors.Home)

		rheX := bounds.Max.X - 20
		canvas.DrawText(awayRHE, rheX, 8, sr.config.ScoreColor, font)
		canvas.DrawText(homeRHE, rheX, 24, sr.config.ScoreColor, font)
	}

	return nil
}

// renderInningHeader renders the header row with inning numbers
func (sr *ScoreRenderer) renderInningHeader(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font, y int) int {
	x := 16 // Start after team abbreviation space
	maxInnings := len(game.Score.Inning)

	// Limit innings shown based on display width
	maxInningsToShow := (bounds.Max.X - x - 30) / 8 // Approximate character width
	if maxInningsToShow > maxInnings {
		maxInningsToShow = maxInnings
	}
	if maxInningsToShow > 12 { // Reasonable limit
		maxInningsToShow = 12
	}

	for i := 0; i < maxInningsToShow; i++ {
		inningNum := strconv.Itoa(i + 1)
		canvas.DrawText(inningNum, x, y, sr.config.HeaderColor, font)
		x += 8
	}

	// Add "R H E" header at the end
	if sr.config.ShowHits || sr.config.ShowErrors {
		rheX := x + 4
		canvas.DrawText("R", rheX, y, sr.config.HeaderColor, font)
		canvas.DrawText("H", rheX+10, y, sr.config.HeaderColor, font)
		canvas.DrawText("E", rheX+20, y, sr.config.HeaderColor, font)
	}

	return y
}

// renderTeamScoreLine renders a team's score line with inning-by-inning breakdown
func (sr *ScoreRenderer) renderTeamScoreLine(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font, y int, isAway bool) int {
	var team models.Team
	var teamColor color.Color

	if isAway {
		team = game.AwayTeam
		teamColor = sr.config.AwayTeamColor
	} else {
		team = game.HomeTeam
		teamColor = sr.config.HomeTeamColor
	}

	// Team abbreviation
	canvas.DrawText(team.Abbreviation, 2, y, teamColor, font)

	if !sr.config.ShowInningByInning {
		// Just show final score
		totalScore := game.Score.Away
		if !isAway {
			totalScore = game.Score.Home
		}
		scoreText := strconv.Itoa(totalScore)
		canvas.DrawText(scoreText, 20, y, sr.config.TotalScoreColor, font)
		return y
	}

	// Inning-by-inning scores
	x := 16
	maxInnings := len(game.Score.Inning)
	maxInningsToShow := (bounds.Max.X - x - 30) / 8

	if maxInningsToShow > maxInnings {
		maxInningsToShow = maxInnings
	}
	if maxInningsToShow > 12 {
		maxInningsToShow = 12
	}

	for i := 0; i < maxInningsToShow; i++ {
		if i < len(game.Score.Inning) {
			inningScore := game.Score.Inning[i].Away
			if !isAway {
				inningScore = game.Score.Inning[i].Home
			}

			scoreText := strconv.Itoa(inningScore)
			if inningScore == 0 {
				scoreText = "-" // Show dash for zero
			}

			canvas.DrawText(scoreText, x, y, sr.config.ScoreColor, font)
		}
		x += 8
	}

	// Total runs, hits, errors
	if sr.config.ShowHits || sr.config.ShowErrors {
		rheX := x + 4

		// Runs (total score)
		totalScore := game.Score.Away
		hits := game.Score.Hits.Away
		errors := game.Score.Errors.Away

		if !isAway {
			totalScore = game.Score.Home
			hits = game.Score.Hits.Home
			errors = game.Score.Errors.Home
		}

		canvas.DrawText(strconv.Itoa(totalScore), rheX, y, sr.config.TotalScoreColor, font)

		if sr.config.ShowHits {
			canvas.DrawText(strconv.Itoa(hits), rheX+10, y, sr.config.ScoreColor, font)
		}

		if sr.config.ShowErrors {
			canvas.DrawText(strconv.Itoa(errors), rheX+20, y, sr.config.ScoreColor, font)
		}
	}

	return y
}

// renderTotals renders the totals section
func (sr *ScoreRenderer) renderTotals(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font, y int) {
	if !sr.config.ShowHits && !sr.config.ShowErrors {
		return
	}

	// Draw separator line
	canvas.DrawLine(2, y-2, bounds.Max.X-2, y-2, sr.config.HeaderColor)

	// Summary line
	summaryText := fmt.Sprintf("FINAL: %s %d, %s %d",
		game.AwayTeam.Abbreviation, game.Score.Away,
		game.HomeTeam.Abbreviation, game.Score.Home)

	textX := (bounds.Max.X - len(summaryText)*6) / 2
	canvas.DrawText(summaryText, textX, y+4, sr.config.TotalScoreColor, font)
}

// RenderScoreUpdate renders a score update with highlighting
func (sr *ScoreRenderer) RenderScoreUpdate(canvas display.Canvas, bounds image.Rectangle, oldGame, newGame *models.Game, font display.Font) error {
	if oldGame == nil || newGame == nil {
		return sr.RenderScore(canvas, bounds, newGame, font)
	}

	// Check for score changes
	awayChanged := oldGame.Score.Away != newGame.Score.Away
	homeChanged := oldGame.Score.Home != newGame.Score.Home

	if !awayChanged && !homeChanged {
		return sr.RenderScore(canvas, bounds, newGame, font)
	}

	// Render with highlights for changes
	canvas.Clear()

	// Use highlight colors for changed scores
	awayColor := sr.config.AwayTeamColor
	homeColor := sr.config.HomeTeamColor

	if awayChanged {
		awayColor = sr.config.HighlightColor
	}
	if homeChanged {
		homeColor = sr.config.HighlightColor
	}

	// Simple highlighted score display
	awayLine := fmt.Sprintf("%s: %d", newGame.AwayTeam.Abbreviation, newGame.Score.Away)
	homeLine := fmt.Sprintf("%s: %d", newGame.HomeTeam.Abbreviation, newGame.Score.Home)

	canvas.DrawText(awayLine, 2, 10, awayColor, font)
	canvas.DrawText(homeLine, 2, 22, homeColor, font)

	// Show what changed
	changeY := bounds.Max.Y - 8
	if awayChanged && homeChanged {
		canvas.DrawText("RUNS SCORED!", 2, changeY, sr.config.HighlightColor, font)
	} else if awayChanged {
		canvas.DrawText(fmt.Sprintf("%s SCORES!", newGame.AwayTeam.Abbreviation), 2, changeY, sr.config.HighlightColor, font)
	} else if homeChanged {
		canvas.DrawText(fmt.Sprintf("%s SCORES!", newGame.HomeTeam.Abbreviation), 2, changeY, sr.config.HighlightColor, font)
	}

	return nil
}

// GetScoreText returns formatted score text for display
func (sr *ScoreRenderer) GetScoreText(game *models.Game, includeInning bool) string {
	if game == nil {
		return "No game"
	}

	scoreText := fmt.Sprintf("%s %d - %s %d",
		game.AwayTeam.Abbreviation, game.Score.Away,
		game.HomeTeam.Abbreviation, game.Score.Home)

	if includeInning && game.Status == models.StatusLive {
		inningText := sr.formatInningDisplay(game.Inning, game.InningHalf)
		scoreText += fmt.Sprintf(" (%s)", inningText)
	}

	return scoreText
}

// formatInningDisplay formats inning for display
func (sr *ScoreRenderer) formatInningDisplay(inning int, half string) string {
	if half == "" {
		return fmt.Sprintf("Inning %d", inning)
	}

	halfSymbol := "▲" // Top of inning (triangle up)
	if half == "bottom" || half == "Bottom" {
		halfSymbol = "▼" // Bottom of inning (triangle down)
	}

	return fmt.Sprintf("%s %d", halfSymbol, inning)
}

// CalculateScoreboardHeight returns the height needed for full scoreboard
func (sr *ScoreRenderer) CalculateScoreboardHeight(game *models.Game, includeHeader bool) int {
	height := 0

	if includeHeader && sr.config.ShowInningByInning {
		height += 10 // Header row
	}

	height += 16 // Two team rows (8px each)

	if sr.config.ShowHits || sr.config.ShowErrors {
		height += 16 // Totals section
	}

	return height
}

// GetConfig returns the current configuration
func (sr *ScoreRenderer) GetConfig() ScoreRenderConfig {
	return sr.config
}

// UpdateConfig updates the renderer configuration
func (sr *ScoreRenderer) UpdateConfig(config ScoreRenderConfig) {
	sr.config = config
	sr.logger.Info("Score renderer configuration updated")
}
