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
	ShowLogo       bool `json:"show_logo"`        // Show team logos (when available)
	ShowInnings    bool `json:"show_innings"`     // Show inning information
	ScrollLongText bool `json:"scroll_long_text"` // Scroll text that doesn't fit
	Use12HourTime  bool `json:"use_12h_time"`     // Use 12-hour time format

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

	// Clear the canvas
	r.canvas.Clear()

	// Choose rendering method based on game status
	switch game.Status {
	case "Preview", "Pre-Game", "Warmup":
		return r.renderPreGame(game)
	case "Live", "In Progress":
		return r.renderLiveGame(game)
	case "Final", "Game Over":
		return r.renderFinalGame(game)
	case "Postponed", "Cancelled", "Suspended":
		return r.renderGameStatus(game)
	default:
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

	// Center the matchup text
	x := (width - textWidth) / 2
	if x < 0 {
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
		if x < 0 {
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
	if x < 0 {
		x = 1
	}

	err = r.canvas.DrawText(statusText, x, 22, r.config.Colors.Status, r.smallFont)
	if err != nil {
		return fmt.Errorf("failed to draw status text: %w", err)
	}

	return r.display.Show()
}

// renderLiveGame renders a game currently in progress
func (r *GameRenderer) renderLiveGame(game *Game) error {
	width := r.display.Width()

	// Top line: Team abbreviations and scores
	awayAbbrev := r.getTeamAbbreviation(game.AwayTeam.Name)
	homeAbbrev := r.getTeamAbbreviation(game.HomeTeam.Name)

	// Format: "NYY 5  BOS 3"
	scoreText := fmt.Sprintf("%s %d  %s %d",
		awayAbbrev, game.AwayScore,
		homeAbbrev, game.HomeScore)

	textWidth, _ := r.font.MeasureString(scoreText)
	x := (width - textWidth) / 2
	if x < 0 {
		x = 1
	}

	err := r.canvas.DrawText(scoreText, x, 2, r.config.Colors.Score, r.font)
	if err != nil {
		return fmt.Errorf("failed to draw score text: %w", err)
	}

	// Middle line: Inning information
	if r.config.ShowInnings && game.Inning > 0 {
		var inningText string
		if game.TopBottom == "Top" {
			inningText = fmt.Sprintf("T%d", game.Inning)
		} else {
			inningText = fmt.Sprintf("B%d", game.Inning)
		}

		inningWidth, _ := r.font.MeasureString(inningText)
		x = (width - inningWidth) / 2
		if x < 0 {
			x = 1
		}

		err = r.canvas.DrawText(inningText, x, 12, r.config.Colors.Highlight, r.font)
		if err != nil {
			return fmt.Errorf("failed to draw inning text: %w", err)
		}
	}

	// Bottom line: Status or count information
	statusText := "LIVE"
	if game.Balls >= 0 && game.Strikes >= 0 && game.Outs >= 0 {
		statusText = fmt.Sprintf("%d-%d %dOUT", game.Balls, game.Strikes, game.Outs)
	}

	statusWidth, _ := r.smallFont.MeasureString(statusText)
	x = (width - statusWidth) / 2
	if x < 0 {
		x = 1
	}

	err = r.canvas.DrawText(statusText, x, 22, r.config.Colors.Status, r.smallFont)
	if err != nil {
		return fmt.Errorf("failed to draw status text: %w", err)
	}

	return r.display.Show()
}

// renderFinalGame renders a completed game
func (r *GameRenderer) renderFinalGame(game *Game) error {
	width := r.display.Width()

	// Top line: Final score with "F" indicator
	awayAbbrev := r.getTeamAbbreviation(game.AwayTeam.Name)
	homeAbbrev := r.getTeamAbbreviation(game.HomeTeam.Name)

	scoreText := fmt.Sprintf("F: %s %d  %s %d",
		awayAbbrev, game.AwayScore,
		homeAbbrev, game.HomeScore)

	textWidth, _ := r.font.MeasureString(scoreText)
	x := (width - textWidth) / 2
	if x < 0 {
		x = 1
	}

	err := r.canvas.DrawText(scoreText, x, 2, r.config.Colors.Score, r.font)
	if err != nil {
		return fmt.Errorf("failed to draw final score: %w", err)
	}

	// Middle line: Winning pitcher or game length
	var middleText string
	if game.WinningPitcher != "" {
		middleText = fmt.Sprintf("W: %s", r.shortenName(game.WinningPitcher))
	} else if game.Inning > 0 {
		if game.Inning == 9 {
			middleText = "9 INNINGS"
		} else {
			middleText = fmt.Sprintf("%d INNINGS", game.Inning)
		}
	}

	if middleText != "" {
		middleWidth, _ := r.smallFont.MeasureString(middleText)
		x = (width - middleWidth) / 2
		if x < 0 {
			x = 1
		}

		err = r.canvas.DrawText(middleText, x, 12, r.config.Colors.Text, r.smallFont)
		if err != nil {
			return fmt.Errorf("failed to draw middle text: %w", err)
		}
	}

	// Bottom line: Final status
	err = r.canvas.DrawText("FINAL", (width-30)/2, 22, r.config.Colors.Highlight, r.smallFont)
	if err != nil {
		return fmt.Errorf("failed to draw final status: %w", err)
	}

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
