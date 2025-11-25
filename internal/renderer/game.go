package renderer

import (
	"context"
	"fmt"
	"image/color"
	"strings"
	"time"

	"mlb-led-scoreboard/internal/api/mlb"
	"mlb-led-scoreboard/internal/display"
)

// GameRenderer handles rendering MLB games to the LED matrix
type GameRenderer struct {
	display   display.Display
	canvas    display.Canvas
	font      display.Font
	smallFont display.Font
	config    GameRendererConfig
	logger    Logger
}

// GameRendererConfig configures the game renderer
type GameRendererConfig struct {
	// Display timing
	ScrollSpeed  int           `json:"scroll_speed"`  // Pixels per second for scrolling text
	UpdateRate   time.Duration `json:"update_rate"`   // How often to refresh display
	RotationRate time.Duration `json:"rotation_rate"` // How often to switch between games

	// Display preferences
	ShowLogo       bool   `json:"show_logo"`        // Show team logos (when available)
	ShowInnings    bool   `json:"show_innings"`     // Show inning information
	ScrollLongText bool   `json:"scroll_long_text"` // Scroll text that doesn't fit
	Use12HourTime  bool   `json:"use_12h_time"`     // Use 12-hour time format
	DisplayMode    string `json:"display_mode"`     // "compact" or "detailed"

	// Colors
	Colors ColorConfig `json:"colors"`
}

// ColorConfig defines display colors
type ColorConfig struct {
	Background color.RGBA `json:"background"`
	Text       color.RGBA `json:"text"`
	Score      color.RGBA `json:"score"`
	Status     color.RGBA `json:"status"`
	Highlight  color.RGBA `json:"highlight"`
	Error      color.RGBA `json:"error"`
}

// Logger interface for the renderer
type Logger interface {
	Debug(format string, args ...interface{})
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

// Game represents a game for rendering (adapter for mlb.GameData)
type Game struct {
	// Basic info
	ID        int
	Status    string
	StartTime *time.Time

	// Teams
	HomeTeam  Team
	AwayTeam  Team
	HomeScore int
	AwayScore int

	// Game state
	Inning    int
	TopBottom string // "Top" or "Bottom"
	Balls     int
	Strikes   int
	Outs      int

	// Base runners
	RunnerOnFirst  bool
	RunnerOnSecond bool
	RunnerOnThird  bool

	// Additional info
	WinningPitcher string
	Venue          string
}

// Team represents team information for rendering
type Team struct {
	ID           int
	Name         string
	Abbreviation string
}

// NewGameFromGameData creates a Game from mlb.GameData
func NewGameFromGameData(gameData *mlb.GameData) *Game {
	if gameData == nil {
		return nil
	}

	game := &Game{
		ID:        gameData.GamePK,
		Status:    gameData.Status.DetailedState,
		HomeScore: gameData.Teams.Home.Score,
		AwayScore: gameData.Teams.Away.Score,
		HomeTeam: Team{
			ID:           gameData.Teams.Home.Team.ID,
			Name:         gameData.Teams.Home.Team.Name,
			Abbreviation: gameData.Teams.Home.Team.Abbreviation,
		},
		AwayTeam: Team{
			ID:           gameData.Teams.Away.Team.ID,
			Name:         gameData.Teams.Away.Team.Name,
			Abbreviation: gameData.Teams.Away.Team.Abbreviation,
		},
	}

	// Parse game date if available
	if gameData.GameDate != "" {
		if parsedTime, err := time.Parse(time.RFC3339, gameData.GameDate); err == nil {
			game.StartTime = &parsedTime
		}
	}

	// Set venue if available
	if gameData.Venue.Name != "" {
		game.Venue = gameData.Venue.Name
	}

	return game
}

// NewGameRenderer creates a new game renderer
func NewGameRenderer(disp display.Display, config GameRendererConfig, logger Logger) *GameRenderer {
	return &GameRenderer{
		display:   disp,
		canvas:    disp.GetCanvas(),
		font:      display.DefaultFont(),
		smallFont: display.SmallFont(),
		config:    config,
		logger:    logger,
	}
}

// RenderGame renders a single game to the display
func (r *GameRenderer) RenderGame(ctx context.Context, game *Game) error {
	if game == nil {
		return fmt.Errorf("cannot render nil game")
	}

	r.logger.Info("!!! RenderGame called for game: %s @ %s (%s) !!!", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation, game.Status)

	// Clear the canvas
	r.canvas.Clear()

	// Choose rendering method based on game status
	switch game.Status {
	case "Preview", "Pre-Game", "Warmup":
		r.logger.Info("!!! Rendering as PreGame !!!")
		return r.renderPreGame(game)
	case "Live", "In Progress":
		r.logger.Info("!!! Rendering as Live !!!")
		// Choose between compact and detailed mode for live games
		if r.config.DisplayMode == "detailed" {
			return r.renderLiveGameDetailed(game)
		}
		return r.renderLiveGameCompact(game)
	case "Final", "Game Over":
		r.logger.Info("!!! Rendering as Final !!!")
		return r.renderFinalGame(game)
	case "Postponed", "Cancelled", "Suspended":
		return r.renderGameStatus(game)
	default:
		r.logger.Info("!!! Rendering as Unknown status: %s !!!", game.Status)
		return r.renderUnknownStatus(game)
	}
}

// renderPreGame renders a game that hasn't started yet
func (r *GameRenderer) renderPreGame(game *Game) error {
	width := r.display.Width()

	// Top line: Team matchup
	awayAbbrev := r.getTeamAbbreviation(game.AwayTeam.Name)
	homeAbbrev := r.getTeamAbbreviation(game.HomeTeam.Name)

	matchupText := fmt.Sprintf("%s @ %s", awayAbbrev, homeAbbrev)
	textWidth, _ := r.font.MeasureString(matchupText)

	// Center if it fits, otherwise left-align
	x := (width - textWidth) / 2
	if x < 1 || textWidth > width-2 {
		x = 1
	}

	err := r.canvas.DrawText(matchupText, x, 2, r.config.Colors.Text, r.font)
	if err != nil {
		return fmt.Errorf("failed to draw matchup text: %w", err)
	}

	// Middle line: Game time
	if game.StartTime != nil {
		timeText := r.formatGameTime(*game.StartTime)
		timeWidth, _ := r.font.MeasureString(timeText)
		x = (width - timeWidth) / 2
		if x < 1 || timeWidth > width-2 {
			x = 1
		}

		err = r.canvas.DrawText(timeText, x, 12, r.config.Colors.Status, r.font)
		if err != nil {
			return fmt.Errorf("failed to draw time text: %w", err)
		}
	}

	// Bottom line: Status
	statusText := strings.ToUpper(game.Status)
	statusWidth, _ := r.smallFont.MeasureString(statusText)
	x = (width - statusWidth) / 2
	if x < 1 || statusWidth > width-2 {
		x = 1
	}

	err = r.canvas.DrawText(statusText, x, 22, r.config.Colors.Status, r.smallFont)
	if err != nil {
		return fmt.Errorf("failed to draw status text: %w", err)
	}

	return r.display.Show()
}

// renderLiveGameCompact renders a live game in compact mode (3 lines)
func (r *GameRenderer) renderLiveGameCompact(game *Game) error {
	width := r.display.Width()

	// Top line: Team abbreviations and scores with minimal spacing
	awayAbbrev := r.getTeamAbbreviation(game.AwayTeam.Name)
	homeAbbrev := r.getTeamAbbreviation(game.HomeTeam.Name)

	// Use small font for everything to save space
	selectedFont := r.smallFont

	// Build the score components
	scoreMiddle := fmt.Sprintf("%d-%d", game.AwayScore, game.HomeScore)

	// Measure each component
	awayWidth, _ := selectedFont.MeasureString(awayAbbrev)
	scoreWidth, _ := selectedFont.MeasureString(scoreMiddle)
	homeWidth, _ := selectedFont.MeasureString(homeAbbrev)

	// Use 4 pixel gap between components
	gap := 4
	totalWidth := awayWidth + gap + scoreWidth + gap + homeWidth

	// Start position - center if it fits, otherwise left-align
	startX := 1
	if totalWidth <= width-2 {
		startX = (width - totalWidth) / 2
		if startX < 1 {
			startX = 1
		}
	}

	// Draw each component with minimal gaps
	currentX := startX

	err := r.canvas.DrawText(awayAbbrev, currentX, 2, r.config.Colors.Score, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw away team: %w", err)
	}
	currentX += awayWidth + gap

	err = r.canvas.DrawText(scoreMiddle, currentX, 2, r.config.Colors.Score, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw score: %w", err)
	}
	currentX += scoreWidth + gap

	err = r.canvas.DrawText(homeAbbrev, currentX, 2, r.config.Colors.Score, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw home team: %w", err)
	}

	// Middle line: Inning information with triangle indicator
	if r.config.ShowInnings && game.Inning > 0 {
		// Draw triangle (up for top, down for bottom)
		triangleX := (width / 2) - 8 // Position to left of inning number
		triangleY := 11

		if game.TopBottom == "Top" {
			r.drawTriangleUp(triangleX, triangleY, r.config.Colors.Highlight)
		} else {
			r.drawTriangleDown(triangleX, triangleY, r.config.Colors.Highlight)
		}

		// Draw inning number
		inningText := fmt.Sprintf("%d", game.Inning)
		inningX := (width / 2) + 2 // Position to right of triangle

		err = r.canvas.DrawText(inningText, inningX, 12, r.config.Colors.Highlight, r.smallFont)
		if err != nil {
			return fmt.Errorf("failed to draw inning text: %w", err)
		}
	}

	// Bottom line: Ball-Strike count on left, outs (squares) in middle, base runners on right
	// Ball-Strike count
	if game.Balls >= 0 && game.Strikes >= 0 {
		countText := fmt.Sprintf("%d-%d", game.Balls, game.Strikes)
		err = r.canvas.DrawText(countText, 1, 22, r.config.Colors.Status, r.smallFont)
		if err != nil {
			return fmt.Errorf("failed to draw count: %w", err)
		}
	}

	// Out squares in the middle
	if game.Outs >= 0 {
		// Position outs in the middle-left area
		outsX := 20
		outsY := 22
		r.drawOuts(game.Outs, outsX, outsY)
	}

	// Draw base runners on the right side of the bottom line
	basesStartX := width - 20
	basesStartY := 18
	r.drawBaseRunners(game, basesStartX, basesStartY)

	return r.display.Show()
}

// renderLiveGameDetailed renders a live game in detailed scoreboard mode
func (r *GameRenderer) renderLiveGameDetailed(game *Game) error {
	width := r.display.Width()

	// Full scoreboard mode layout for live games:
	// Top section: Column headers (RUNS, HITS, ERR)
	// Middle section: Away team row, Home team row
	// Bottom section: Game state (inning, count, outs) and base diamonds

	// Use small font for everything to fit more information
	selectedFont := r.smallFont

	// Team abbreviations
	awayAbbrev := r.getTeamAbbreviation(game.AwayTeam.Name)
	homeAbbrev := r.getTeamAbbreviation(game.HomeTeam.Name)

	// --- TOP SECTION: Column headers ---
	headerY := 2

	// Draw "RUNS" header
	err := r.canvas.DrawText("RUNS", 26, headerY, r.config.Colors.Highlight, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw RUNS header: %w", err)
	}

	// Draw "HITS" header
	err = r.canvas.DrawText("HITS", 43, headerY, r.config.Colors.Highlight, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw HITS header: %w", err)
	}

	// Draw "ERR" header
	err = r.canvas.DrawText("ERR", 54, headerY, r.config.Colors.Highlight, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw ERR header: %w", err)
	}

	// --- MIDDLE SECTION: Team rows ---
	awayRowY := 10
	homeRowY := 17

	// Away team row
	err = r.canvas.DrawText(awayAbbrev, 2, awayRowY, r.config.Colors.Text, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw away team: %w", err)
	}

	// Away runs
	awayRunsText := fmt.Sprintf("%d", game.AwayScore)
	err = r.canvas.DrawText(awayRunsText, 30, awayRowY, r.config.Colors.Score, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw away runs: %w", err)
	}

	// Away hits (mock data - would come from game data)
	err = r.canvas.DrawText("0", 47, awayRowY, r.config.Colors.Text, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw away hits: %w", err)
	}

	// Away errors (mock data)
	err = r.canvas.DrawText("0", 58, awayRowY, r.config.Colors.Text, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw away errors: %w", err)
	}

	// Home team row
	err = r.canvas.DrawText(homeAbbrev, 2, homeRowY, r.config.Colors.Text, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw home team: %w", err)
	}

	// Home runs
	homeRunsText := fmt.Sprintf("%d", game.HomeScore)
	err = r.canvas.DrawText(homeRunsText, 30, homeRowY, r.config.Colors.Score, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw home runs: %w", err)
	}

	// Home hits (mock data)
	err = r.canvas.DrawText("1", 47, homeRowY, r.config.Colors.Text, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw home hits: %w", err)
	}

	// Home errors (mock data)
	err = r.canvas.DrawText("1", 58, homeRowY, r.config.Colors.Text, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw home errors: %w", err)
	}

	// --- BOTTOM SECTION: Game state info ---
	bottomY := 26

	// At bat indicator (triangle pointing to batting team)
	atBatY := awayRowY - 2 // Default to away batting
	if game.TopBottom == "Bottom" {
		atBatY = homeRowY - 2
	}
	// Draw simple triangle (pointing right): >
	err = r.canvas.DrawText(">", 1, atBatY, r.config.Colors.Highlight, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw at-bat indicator: %w", err)
	}

	// Inning information with triangle
	triangleX := 2
	triangleY := bottomY - 1

	if game.TopBottom == "Top" {
		r.drawTriangleUp(triangleX, triangleY, r.config.Colors.Status)
	} else {
		r.drawTriangleDown(triangleX, triangleY, r.config.Colors.Status)
	}

	inningText := fmt.Sprintf("%d", game.Inning)
	err = r.canvas.DrawText(inningText, 8, bottomY, r.config.Colors.Status, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw inning: %w", err)
	}

	// Ball-Strike count
	countText := fmt.Sprintf("B%d S%d", game.Balls, game.Strikes)
	err = r.canvas.DrawText(countText, 12, bottomY, r.config.Colors.Status, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw count: %w", err)
	}

	// Out squares
	if game.Outs >= 0 {
		outsX := 30
		outsY := bottomY
		r.drawOuts(game.Outs, outsX, outsY)
	}

	// Draw base runners (diamonds on the right side)
	basesStartX := width - 20
	basesStartY := 18
	r.drawBaseRunners(game, basesStartX, basesStartY)

	return r.display.Show()
}

// renderFinalGame renders a completed game
func (r *GameRenderer) renderFinalGame(game *Game) error {
	width := r.display.Width()

	// Top line: Team names and score (same format as live games)
	awayAbbrev := r.getTeamAbbreviation(game.AwayTeam.Name)
	homeAbbrev := r.getTeamAbbreviation(game.HomeTeam.Name)

	// Use small font for everything to save space
	selectedFont := r.smallFont

	// Build the score components (no "F" on first line)
	scoreMiddle := fmt.Sprintf("%d-%d", game.AwayScore, game.HomeScore)

	// Measure each component
	awayWidth, _ := selectedFont.MeasureString(awayAbbrev)
	scoreWidth, _ := selectedFont.MeasureString(scoreMiddle)
	homeWidth, _ := selectedFont.MeasureString(homeAbbrev)

	// Use 4 pixel gap between components (same as live games now)
	gap := 4
	totalWidth := awayWidth + gap + scoreWidth + gap + homeWidth

	// Start position - center if it fits, otherwise left-align
	startX := 1
	if totalWidth <= width-2 {
		startX = (width - totalWidth) / 2
		if startX < 1 {
			startX = 1
		}
	}

	// Draw each component with minimal gaps
	currentX := startX

	err := r.canvas.DrawText(awayAbbrev, currentX, 2, r.config.Colors.Score, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw away team: %w", err)
	}
	currentX += awayWidth + gap

	err = r.canvas.DrawText(scoreMiddle, currentX, 2, r.config.Colors.Score, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw score: %w", err)
	}
	currentX += scoreWidth + gap

	err = r.canvas.DrawText(homeAbbrev, currentX, 2, r.config.Colors.Score, selectedFont)
	if err != nil {
		return fmt.Errorf("failed to draw home team: %w", err)
	}

	// Second line: "FINAL" status
	finalText := "FINAL"
	finalWidth, _ := r.smallFont.MeasureString(finalText)
	finalX := (width - finalWidth) / 2
	if finalX < 0 {
		finalX = 1
	}

	err = r.canvas.DrawText(finalText, finalX, 12, r.config.Colors.Highlight, r.smallFont)
	if err != nil {
		return fmt.Errorf("failed to draw final status: %w", err)
	}

	// Third line: nothing

	return r.display.Show()
}

// renderGameStatus renders games with special status (postponed, etc.)
func (r *GameRenderer) renderGameStatus(game *Game) error {
	width := r.display.Width()

	// Top line: Team matchup
	awayAbbrev := r.getTeamAbbreviation(game.AwayTeam.Name)
	homeAbbrev := r.getTeamAbbreviation(game.HomeTeam.Name)

	matchupText := fmt.Sprintf("%s @ %s", awayAbbrev, homeAbbrev)
	textWidth, _ := r.font.MeasureString(matchupText)
	x := (width - textWidth) / 2
	if x < 0 {
		x = 1
	}

	err := r.canvas.DrawText(matchupText, x, 2, r.config.Colors.Text, r.font)
	if err != nil {
		return fmt.Errorf("failed to draw matchup: %w", err)
	}

	// Bottom line: Status in red
	statusText := strings.ToUpper(game.Status)
	statusWidth, _ := r.font.MeasureString(statusText)
	x = (width - statusWidth) / 2
	if x < 0 {
		x = 1
	}

	err = r.canvas.DrawText(statusText, x, 16, r.config.Colors.Error, r.font)
	if err != nil {
		return fmt.Errorf("failed to draw status: %w", err)
	}

	return r.display.Show()
}

// renderUnknownStatus renders games with unknown status
func (r *GameRenderer) renderUnknownStatus(game *Game) error {
	width := r.display.Width()

	// Show team names and unknown status
	awayAbbrev := r.getTeamAbbreviation(game.AwayTeam.Name)
	homeAbbrev := r.getTeamAbbreviation(game.HomeTeam.Name)

	matchupText := fmt.Sprintf("%s @ %s", awayAbbrev, homeAbbrev)
	textWidth, _ := r.font.MeasureString(matchupText)
	x := (width - textWidth) / 2
	if x < 0 {
		x = 1
	}

	err := r.canvas.DrawText(matchupText, x, 2, r.config.Colors.Text, r.font)
	if err != nil {
		return fmt.Errorf("failed to draw matchup: %w", err)
	}

	// Show raw status
	statusText := strings.ToUpper(game.Status)
	if len(statusText) > 10 {
		statusText = statusText[:10] // Truncate long status
	}

	statusWidth, _ := r.smallFont.MeasureString(statusText)
	x = (width - statusWidth) / 2
	if x < 0 {
		x = 1
	}

	err = r.canvas.DrawText(statusText, x, 16, r.config.Colors.Status, r.smallFont)
	if err != nil {
		return fmt.Errorf("failed to draw status: %w", err)
	}

	return r.display.Show()
}

// Helper functions

// getTeamAbbreviation converts team names to 3-letter abbreviations
func (r *GameRenderer) getTeamAbbreviation(teamName string) string {
	// Common MLB team abbreviations
	abbreviations := map[string]string{
		"New York Yankees":      "NYY",
		"Boston Red Sox":        "BOS",
		"Toronto Blue Jays":     "TOR",
		"Tampa Bay Rays":        "TB",
		"Baltimore Orioles":     "BAL",
		"Houston Astros":        "HOU",
		"Los Angeles Angels":    "LAA",
		"Oakland Athletics":     "OAK",
		"Seattle Mariners":      "SEA",
		"Texas Rangers":         "TEX",
		"Minnesota Twins":       "MIN",
		"Kansas City Royals":    "KC",
		"Cleveland Guardians":   "CLE",
		"Detroit Tigers":        "DET",
		"Chicago White Sox":     "CWS",
		"Los Angeles Dodgers":   "LAD",
		"San Diego Padres":      "SD",
		"San Francisco Giants":  "SF",
		"Colorado Rockies":      "COL",
		"Arizona Diamondbacks":  "AZ",
		"Atlanta Braves":        "ATL",
		"New York Mets":         "NYM",
		"Philadelphia Phillies": "PHI",
		"Miami Marlins":         "MIA",
		"Washington Nationals":  "WSH",
		"Chicago Cubs":          "CHC",
		"Milwaukee Brewers":     "MIL",
		"St. Louis Cardinals":   "STL",
		"Pittsburgh Pirates":    "PIT",
		"Cincinnati Reds":       "CIN",
	}

	if abbrev, exists := abbreviations[teamName]; exists {
		return abbrev
	}

	// Fallback: create abbreviation from first 3 letters
	if len(teamName) >= 3 {
		return strings.ToUpper(teamName[:3])
	}

	return strings.ToUpper(teamName)
}

// shortenName shortens player names for display
func (r *GameRenderer) shortenName(fullName string) string {
	parts := strings.Split(fullName, " ")
	if len(parts) >= 2 {
		// Return "F. LastName" format
		return fmt.Sprintf("%s. %s", strings.ToUpper(parts[0][:1]), parts[len(parts)-1])
	}
	return fullName
}

// formatGameTime formats game start time for display
func (r *GameRenderer) formatGameTime(startTime time.Time) string {
	if r.config.Use12HourTime {
		return startTime.Format("3:04 PM")
	}
	return startTime.Format("15:04")
}

// drawOutSquare draws a single out indicator square (3x3 pixels)
func (r *GameRenderer) drawOutSquare(x, y int, filled bool, outColor color.RGBA) {
	// 3x3 filled or outlined square
	if filled {
		// Filled square (out recorded)
		for dy := 0; dy < 3; dy++ {
			for dx := 0; dx < 3; dx++ {
				r.canvas.Set(x+dx, y+dy, outColor)
			}
		}
	} else {
		// Outlined square (out not yet recorded)
		// Top and bottom edges
		for dx := 0; dx < 3; dx++ {
			r.canvas.Set(x+dx, y, outColor)   // Top
			r.canvas.Set(x+dx, y+2, outColor) // Bottom
		}
		// Left and right edges
		r.canvas.Set(x, y+1, outColor)   // Left
		r.canvas.Set(x+2, y+1, outColor) // Right
	}
}

// drawOuts draws the out indicators (3 squares)
func (r *GameRenderer) drawOuts(outs int, startX, startY int) {
	outColor := r.config.Colors.Highlight

	// Draw 3 squares with 2 pixel spacing
	for i := 0; i < 3; i++ {
		x := startX + (i * 5) // 3 pixels for square + 2 pixels spacing
		filled := i < outs
		r.drawOutSquare(x, startY, filled, outColor)
	}
}

// drawTriangleUp draws an upward-pointing triangle
func (r *GameRenderer) drawTriangleUp(x, y int, c color.RGBA) {
	// 5x5 triangle pointing up
	//   .X.
	//  .XXX.
	//  XXXXX
	r.canvas.Set(x+2, y, c) // Top point

	r.canvas.Set(x+1, y+1, c) // Second row
	r.canvas.Set(x+2, y+1, c)
	r.canvas.Set(x+3, y+1, c)

	r.canvas.Set(x, y+2, c) // Third row (widest)
	r.canvas.Set(x+1, y+2, c)
	r.canvas.Set(x+2, y+2, c)
	r.canvas.Set(x+3, y+2, c)
	r.canvas.Set(x+4, y+2, c)
}

// drawTriangleDown draws a downward-pointing triangle
func (r *GameRenderer) drawTriangleDown(x, y int, c color.RGBA) {
	// 5x5 triangle pointing down
	//  XXXXX
	//  .XXX.
	//   .X.
	r.canvas.Set(x, y, c) // Top row (widest)
	r.canvas.Set(x+1, y, c)
	r.canvas.Set(x+2, y, c)
	r.canvas.Set(x+3, y, c)
	r.canvas.Set(x+4, y, c)

	r.canvas.Set(x+1, y+1, c) // Second row
	r.canvas.Set(x+2, y+1, c)
	r.canvas.Set(x+3, y+1, c)

	r.canvas.Set(x+2, y+2, c) // Bottom point
}

// drawBaseDiamond draws a single base diamond (6x6 pixels)
// filled determines if the diamond is filled (runner on base) or just outlined
func (r *GameRenderer) drawBaseDiamond(x, y int, filled bool, baseColor color.RGBA) {
	// Diamond shape pattern (6x6):
	//    .XX.
	//   XX.XX
	//   XX.XX
	//   XXXXXX  (if filled)
	//   XX.XX
	//    .XX.

	if filled {
		// Filled diamond - larger version
		r.canvas.Set(x+2, y, baseColor) // Top row
		r.canvas.Set(x+3, y, baseColor)

		r.canvas.Set(x+1, y+1, baseColor) // Second row
		r.canvas.Set(x+2, y+1, baseColor)
		r.canvas.Set(x+3, y+1, baseColor)
		r.canvas.Set(x+4, y+1, baseColor)

		r.canvas.Set(x, y+2, baseColor) // Third row
		r.canvas.Set(x+1, y+2, baseColor)
		r.canvas.Set(x+2, y+2, baseColor)
		r.canvas.Set(x+3, y+2, baseColor)
		r.canvas.Set(x+4, y+2, baseColor)
		r.canvas.Set(x+5, y+2, baseColor)

		r.canvas.Set(x, y+3, baseColor) // Fourth row
		r.canvas.Set(x+1, y+3, baseColor)
		r.canvas.Set(x+2, y+3, baseColor)
		r.canvas.Set(x+3, y+3, baseColor)
		r.canvas.Set(x+4, y+3, baseColor)
		r.canvas.Set(x+5, y+3, baseColor)

		r.canvas.Set(x+1, y+4, baseColor) // Fifth row
		r.canvas.Set(x+2, y+4, baseColor)
		r.canvas.Set(x+3, y+4, baseColor)
		r.canvas.Set(x+4, y+4, baseColor)

		r.canvas.Set(x+2, y+5, baseColor) // Bottom row
		r.canvas.Set(x+3, y+5, baseColor)
	} else {
		// Outline only - larger version
		r.canvas.Set(x+2, y, baseColor) // Top row
		r.canvas.Set(x+3, y, baseColor)

		r.canvas.Set(x+1, y+1, baseColor) // Second row
		r.canvas.Set(x+4, y+1, baseColor)

		r.canvas.Set(x, y+2, baseColor) // Third row (widest)
		r.canvas.Set(x+5, y+2, baseColor)

		r.canvas.Set(x, y+3, baseColor) // Fourth row (widest)
		r.canvas.Set(x+5, y+3, baseColor)

		r.canvas.Set(x+1, y+4, baseColor) // Fifth row
		r.canvas.Set(x+4, y+4, baseColor)

		r.canvas.Set(x+2, y+5, baseColor) // Bottom row
		r.canvas.Set(x+3, y+5, baseColor)
	}
}

// drawBaseRunners draws the base diamond indicators
func (r *GameRenderer) drawBaseRunners(game *Game, startX, startY int) {
	baseColor := r.config.Colors.Status // Yellow for bases

	// Diamond arrangement (like baseball diamond):
	// Classic baseball diamond layout (not connected):
	//      2B
	//  3B     1B

	// Each diamond is 6x6, arranged in formation

	// Second base (top, center)
	secondX := startX + 7
	secondY := startY
	r.drawBaseDiamond(secondX, secondY, game.RunnerOnSecond, baseColor)

	// First base (bottom right)
	firstX := startX + 13
	firstY := startY + 6
	r.drawBaseDiamond(firstX, firstY, game.RunnerOnFirst, baseColor)

	// Third base (bottom left)
	thirdX := startX + 1
	thirdY := startY + 6
	r.drawBaseDiamond(thirdX, thirdY, game.RunnerOnThird, baseColor)
}

// DefaultGameRendererConfig returns default configuration
func DefaultGameRendererConfig() GameRendererConfig {
	return GameRendererConfig{
		ScrollSpeed:    2,
		UpdateRate:     time.Second * 10,
		RotationRate:   time.Second * 15,
		ShowLogo:       false, // Logos not implemented yet
		ShowInnings:    true,
		ScrollLongText: true,
		Use12HourTime:  true,
		DisplayMode:    "compact", // Default to compact mode
		Colors: ColorConfig{
			Background: color.RGBA{0, 0, 0, 255},       // Black
			Text:       color.RGBA{255, 255, 255, 255}, // White
			Score:      color.RGBA{0, 255, 0, 255},     // Green
			Status:     color.RGBA{255, 255, 0, 255},   // Yellow
			Highlight:  color.RGBA{0, 150, 255, 255},   // Light Blue
			Error:      color.RGBA{255, 0, 0, 255},     // Red
		},
	}
}
