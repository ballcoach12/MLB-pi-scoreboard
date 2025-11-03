package pregame

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/preferences"
)

// PregameRenderer handles rendering pregame information for scheduled games
type PregameRenderer struct {
	display   display.Display
	canvas    display.Canvas
	font      display.Font
	smallFont display.Font
	config    PregameConfig
	logger    Logger

	// Preference integration
	preferenceEngine *preferences.Engine
}

// PregameConfig configures the pregame renderer
type PregameConfig struct {
	// Display layout
	ShowStartTime bool `json:"show_start_time"` // Show game start time
	ShowPitchers  bool `json:"show_pitchers"`   // Show probable pitchers
	ShowRecords   bool `json:"show_records"`    // Show team records
	ShowWeather   bool `json:"show_weather"`    // Show weather conditions
	ShowBroadcast bool `json:"show_broadcast"`  // Show broadcast info
	ShowVenue     bool `json:"show_venue"`      // Show venue/location

	// Time formatting
	TimeFormat   string `json:"time_format"`   // Format for start time display
	DateFormat   string `json:"date_format"`   // Format for date display
	ShowTimezone bool   `json:"show_timezone"` // Include timezone in time display

	// Display timing
	DisplayDuration time.Duration `json:"display_duration"` // Base display duration per game
	ScrollSpeed     int           `json:"scroll_speed"`     // Scroll speed for long content
	TransitionDelay time.Duration `json:"transition_delay"` // Delay between games

	// Layout preferences
	CompactMode        bool `json:"compact_mode"`        // Condensed display mode
	HighlightFavorites bool `json:"highlight_favorites"` // Highlight favorite teams
	WeatherPriority    bool `json:"weather_priority"`    // Show weather prominently

	// Colors
	Colors PregameColors `json:"colors"`
}

// PregameColors defines color scheme for pregame display
type PregameColors struct {
	Background    color.Color `json:"background"`     // Background color
	Text          color.Color `json:"text"`           // Standard text color
	HeaderText    color.Color `json:"header_text"`    // Header text color
	HighlightText color.Color `json:"highlight_text"` // Favorite team text color
	TimeText      color.Color `json:"time_text"`      // Start time color
	WeatherText   color.Color `json:"weather_text"`   // Weather information color
	PitcherText   color.Color `json:"pitcher_text"`   // Pitcher name color
	RecordText    color.Color `json:"record_text"`    // Win-loss record color
	BroadcastText color.Color `json:"broadcast_text"` // Broadcast info color
	Accent        color.Color `json:"accent"`         // Accent/border color
}

// Logger interface for pregame renderer
type Logger interface {
	Debug(format string, args ...interface{})
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

// DefaultPregameConfig returns default configuration
func DefaultPregameConfig() PregameConfig {
	return PregameConfig{
		ShowStartTime:      true,
		ShowPitchers:       true,
		ShowRecords:        true,
		ShowWeather:        true,
		ShowBroadcast:      false,
		ShowVenue:          false,
		TimeFormat:         "3:04 PM",
		DateFormat:         "Jan 2",
		ShowTimezone:       false,
		DisplayDuration:    8 * time.Second,
		ScrollSpeed:        2,
		TransitionDelay:    500 * time.Millisecond,
		CompactMode:        false,
		HighlightFavorites: true,
		WeatherPriority:    false,
		Colors: PregameColors{
			Background:    color.RGBA{0, 0, 0, 255},       // Black
			Text:          color.RGBA{255, 255, 255, 255}, // White
			HeaderText:    color.RGBA{255, 255, 0, 255},   // Yellow
			HighlightText: color.RGBA{0, 255, 0, 255},     // Green
			TimeText:      color.RGBA{0, 255, 255, 255},   // Cyan
			WeatherText:   color.RGBA{255, 165, 0, 255},   // Orange
			PitcherText:   color.RGBA{200, 200, 255, 255}, // Light Blue
			RecordText:    color.RGBA{255, 255, 200, 255}, // Light Yellow
			BroadcastText: color.RGBA{200, 255, 200, 255}, // Light Green
			Accent:        color.RGBA{128, 128, 128, 255}, // Gray
		},
	}
}

// NewPregameRenderer creates a new pregame renderer
func NewPregameRenderer(disp display.Display, config PregameConfig, logger Logger, engine *preferences.Engine) *PregameRenderer {
	canvas := disp.GetCanvas()

	// Create basic fonts using the display package
	font := display.NewBitmapFont("default", 8)
	smallFont := display.NewBitmapFont("small", 6)

	return &PregameRenderer{
		display:          disp,
		canvas:           canvas,
		font:             font,
		smallFont:        smallFont,
		config:           config,
		logger:           logger,
		preferenceEngine: engine,
	}
}

// RenderPregameGame renders pregame information for a single game
func (r *PregameRenderer) RenderPregameGame(game models.Game) error {
	r.logger.Debug("Rendering pregame info for game: %s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)

	// Clear display
	if err := r.display.Clear(); err != nil {
		return fmt.Errorf("failed to clear display: %w", err)
	}

	// Check if this is a favorite game for highlighting
	isFavoriteGame := r.isFavoriteGame(game)

	// Calculate layout positions
	layout := r.calculateLayout(game)

	// Render components based on configuration
	if r.config.ShowStartTime {
		if err := r.renderStartTime(game, layout, isFavoriteGame); err != nil {
			r.logger.Warn("Failed to render start time: %v", err)
		}
	}

	if err := r.renderTeamMatchup(game, layout, isFavoriteGame); err != nil {
		r.logger.Warn("Failed to render team matchup: %v", err)
	}

	if r.config.ShowRecords {
		if err := r.renderTeamRecords(game, layout, isFavoriteGame); err != nil {
			r.logger.Warn("Failed to render team records: %v", err)
		}
	}

	if r.config.ShowPitchers && (game.AtBat.Pitcher.Name != "" || r.hasProbablePitchers(game)) {
		if err := r.renderPitchers(game, layout, isFavoriteGame); err != nil {
			r.logger.Warn("Failed to render pitchers: %v", err)
		}
	}

	if r.config.ShowWeather && game.Weather != nil {
		if err := r.renderWeather(game, layout, isFavoriteGame); err != nil {
			r.logger.Warn("Failed to render weather: %v", err)
		}
	}

	if r.config.ShowBroadcast && len(game.Broadcast) > 0 {
		if err := r.renderBroadcast(game, layout, isFavoriteGame); err != nil {
			r.logger.Warn("Failed to render broadcast info: %v", err)
		}
	}

	// Display the rendered content
	if err := r.display.Show(); err != nil {
		return fmt.Errorf("failed to show display: %w", err)
	}

	// Extended display duration for favorite teams
	displayDuration := r.config.DisplayDuration
	if isFavoriteGame && r.preferenceEngine != nil {
		multiplier := r.preferenceEngine.GetConfig().PreferredMultiplier
		displayDuration = time.Duration(float64(displayDuration) * multiplier)
		r.logger.Debug("Extended display duration for favorite team: %.1fs", displayDuration.Seconds())
	}

	// Hold display for configured duration
	time.Sleep(displayDuration)

	r.logger.Info("Completed rendering pregame info: %s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	return nil
}

// PregameLayout defines positions for different elements
type PregameLayout struct {
	TimeRow      int // Row for start time
	MatchupRow   int // Row for team names
	RecordRow    int // Row for team records
	PitcherRow   int // Row for pitcher information
	WeatherRow   int // Row for weather
	BroadcastRow int // Row for broadcast info
	LeftColumn   int // Left alignment column
	CenterColumn int // Center alignment column
	RightColumn  int // Right alignment column
	MaxWidth     int // Maximum display width
	MaxHeight    int // Maximum display height
}

// calculateLayout determines positioning for display elements
func (r *PregameRenderer) calculateLayout(game models.Game) PregameLayout {
	width := r.display.Width()
	height := r.display.Height()

	layout := PregameLayout{
		MaxWidth:     width,
		MaxHeight:    height,
		LeftColumn:   1,
		CenterColumn: width / 2,
		RightColumn:  width - 1,
	}

	// Calculate row positions based on what's being displayed
	currentRow := 1

	if r.config.ShowStartTime {
		layout.TimeRow = currentRow
		currentRow += 7 // Space for time display
	}

	layout.MatchupRow = currentRow
	currentRow += 8 // Space for team names

	if r.config.ShowRecords {
		layout.RecordRow = currentRow
		currentRow += 6 // Space for records
	}

	if r.config.ShowPitchers {
		layout.PitcherRow = currentRow
		currentRow += 6 // Space for pitcher info
	}

	if r.config.ShowWeather && currentRow < height-6 {
		layout.WeatherRow = currentRow
		currentRow += 6 // Space for weather
	}

	if r.config.ShowBroadcast && currentRow < height-5 {
		layout.BroadcastRow = currentRow
	}

	return layout
}

// renderStartTime renders the game start time
func (r *PregameRenderer) renderStartTime(game models.Game, layout PregameLayout, isFavorite bool) error {
	timeColor := r.config.Colors.TimeText
	if isFavorite {
		timeColor = r.config.Colors.HighlightText
	}

	// Format start time
	timeStr := game.StartTime.Format(r.config.TimeFormat)
	if r.config.ShowTimezone {
		timeStr += " " + game.StartTime.Format("MST")
	}

	// Add date if not today
	now := time.Now()
	if !isSameDay(game.StartTime, now) {
		dateStr := game.StartTime.Format(r.config.DateFormat)
		timeStr = dateStr + " " + timeStr
	}

	// Center the time display
	textWidth, _ := r.font.MeasureString(timeStr)
	x := (layout.MaxWidth - textWidth) / 2

	return r.display.DrawText(timeStr, x, layout.TimeRow, timeColor, r.font)
}

// renderTeamMatchup renders the team names/matchup
func (r *PregameRenderer) renderTeamMatchup(game models.Game, layout PregameLayout, isFavorite bool) error {
	awayColor := r.config.Colors.Text
	homeColor := r.config.Colors.Text
	vsColor := r.config.Colors.Accent

	// Highlight favorite teams
	if r.preferenceEngine != nil {
		if r.isFavoriteTeam(game.AwayTeam.Abbreviation) {
			awayColor = r.config.Colors.HighlightText
		}
		if r.isFavoriteTeam(game.HomeTeam.Abbreviation) {
			homeColor = r.config.Colors.HighlightText
		}
	}

	// Format: "AWAY @ HOME" or compact "AWY@HOM"
	var awayText, homeText string
	if r.config.CompactMode {
		awayText = game.AwayTeam.Abbreviation
		homeText = game.HomeTeam.Abbreviation
	} else {
		awayText = game.AwayTeam.Name
		homeText = game.HomeTeam.Name

		// Truncate long team names to fit display
		maxNameLen := (layout.MaxWidth - 8) / 2 / 6 // Approximate character width
		if len(awayText) > maxNameLen {
			awayText = game.AwayTeam.Abbreviation
		}
		if len(homeText) > maxNameLen {
			homeText = game.HomeTeam.Abbreviation
		}
	}

	// Position elements
	vsWidth, _ := r.font.MeasureString(" @ ")
	awayWidth, _ := r.font.MeasureString(awayText)
	homeWidth, _ := r.font.MeasureString(homeText)
	totalWidth := awayWidth + vsWidth + homeWidth

	startX := (layout.MaxWidth - totalWidth) / 2

	// Draw away team
	if err := r.display.DrawText(awayText, startX, layout.MatchupRow, awayColor, r.font); err != nil {
		return err
	}

	// Draw "@" symbol
	if err := r.display.DrawText(" @ ", startX+awayWidth, layout.MatchupRow, vsColor, r.font); err != nil {
		return err
	}

	// Draw home team
	return r.display.DrawText(homeText, startX+awayWidth+vsWidth, layout.MatchupRow, homeColor, r.font)
}

// renderTeamRecords renders win-loss records
func (r *PregameRenderer) renderTeamRecords(game models.Game, layout PregameLayout, isFavorite bool) error {
	recordColor := r.config.Colors.RecordText

	// Format records
	awayRecord := fmt.Sprintf("(%d-%d)", game.AwayTeam.Record.Wins, game.AwayTeam.Record.Losses)
	homeRecord := fmt.Sprintf("(%d-%d)", game.HomeTeam.Record.Wins, game.HomeTeam.Record.Losses)

	// Position records under team names
	awayWidth, _ := r.smallFont.MeasureString(awayRecord)
	homeWidth, _ := r.smallFont.MeasureString(homeRecord)

	// Align with team names from matchup
	vsWidth, _ := r.font.MeasureString(" @ ")
	teamNameWidth := (layout.MaxWidth - vsWidth) / 2

	awayX := (teamNameWidth - awayWidth) / 2
	homeX := teamNameWidth + vsWidth + (teamNameWidth-homeWidth)/2

	// Draw records
	if err := r.display.DrawText(awayRecord, awayX, layout.RecordRow, recordColor, r.smallFont); err != nil {
		return err
	}

	return r.display.DrawText(homeRecord, homeX, layout.RecordRow, recordColor, r.smallFont)
}

// renderPitchers renders probable pitcher information
func (r *PregameRenderer) renderPitchers(game models.Game, layout PregameLayout, isFavorite bool) error {
	pitcherColor := r.config.Colors.PitcherText

	// For pregame, we'd typically get probable pitchers from extended game data
	// For now, we'll use placeholder or available pitcher data
	awayPitcher := "TBA"
	homePitcher := "TBA"

	// If we have current pitcher info, use it (though this is more for live games)
	if game.AtBat.Pitcher.Name != "" {
		// This would be live game data, adapt as needed
		if game.AtBat.Pitcher.Name != "" {
			homePitcher = game.AtBat.Pitcher.Name
		}
	}

	// Format pitcher display
	pitcherText := fmt.Sprintf("P: %s vs %s", awayPitcher, homePitcher)
	if r.config.CompactMode {
		pitcherText = fmt.Sprintf("%s v %s",
			truncateName(awayPitcher, 6),
			truncateName(homePitcher, 6))
	}

	// Center pitcher information
	textWidth, _ := r.smallFont.MeasureString(pitcherText)
	x := (layout.MaxWidth - textWidth) / 2

	return r.display.DrawText(pitcherText, x, layout.PitcherRow, pitcherColor, r.smallFont)
}

// renderWeather renders weather information for the game
func (r *PregameRenderer) renderWeather(game models.Game, layout PregameLayout, isFavorite bool) error {
	if game.Weather == nil {
		return nil
	}

	weatherColor := r.config.Colors.WeatherText

	// Format weather display
	tempStr := fmt.Sprintf("%.0f°F", game.Weather.Temperature)
	conditionStr := game.Weather.Condition

	var weatherText string
	if r.config.CompactMode {
		weatherText = fmt.Sprintf("%s %s", tempStr, conditionStr)
	} else {
		windStr := ""
		if game.Weather.WindSpeed > 0 {
			windStr = fmt.Sprintf(" %0.fmph", game.Weather.WindSpeed)
		}
		weatherText = fmt.Sprintf("%s %s%s", tempStr, conditionStr, windStr)
	}

	// Center weather information
	textWidth, _ := r.smallFont.MeasureString(weatherText)
	x := (layout.MaxWidth - textWidth) / 2

	return r.display.DrawText(weatherText, x, layout.WeatherRow, weatherColor, r.smallFont)
}

// renderBroadcast renders broadcast information
func (r *PregameRenderer) renderBroadcast(game models.Game, layout PregameLayout, isFavorite bool) error {
	if len(game.Broadcast) == 0 {
		return nil
	}

	broadcastColor := r.config.Colors.BroadcastText

	// Format broadcast info (take first broadcaster)
	broadcastText := "TV: " + game.Broadcast[0]
	if len(broadcastText) > layout.MaxWidth/6 { // Approximate character width
		broadcastText = game.Broadcast[0]
	}

	// Center broadcast information
	textWidth, _ := r.smallFont.MeasureString(broadcastText)
	x := (layout.MaxWidth - textWidth) / 2

	return r.display.DrawText(broadcastText, x, layout.BroadcastRow, broadcastColor, r.smallFont)
}

// Helper methods

// isFavoriteGame checks if game involves favorite teams
func (r *PregameRenderer) isFavoriteGame(game models.Game) bool {
	if r.preferenceEngine == nil {
		return false
	}

	return r.isFavoriteTeam(game.HomeTeam.Abbreviation) ||
		r.isFavoriteTeam(game.AwayTeam.Abbreviation)
}

// isFavoriteTeam checks if a team is marked as favorite
func (r *PregameRenderer) isFavoriteTeam(teamAbbr string) bool {
	if r.preferenceEngine == nil {
		return false
	}

	// Check against favorite teams in config
	config := r.preferenceEngine.GetConfig()
	for _, team := range config.FavoriteTeams {
		if strings.EqualFold(team, teamAbbr) {
			return true
		}
	}
	return false
}

// hasProbablePitchers checks if probable pitcher data is available
func (r *PregameRenderer) hasProbablePitchers(game models.Game) bool {
	// This would be implemented based on how probable pitcher data is stored
	// For now, return true to show pitcher section
	return true
}

// truncateName truncates a name to specified length
func truncateName(name string, maxLen int) string {
	if len(name) <= maxLen {
		return name
	}

	// Try to truncate at word boundary
	if strings.Contains(name, " ") {
		parts := strings.Fields(name)
		if len(parts) >= 2 {
			firstInitial := string(parts[0][0])
			lastName := parts[len(parts)-1]
			abbreviated := firstInitial + ". " + lastName
			if len(abbreviated) <= maxLen {
				return abbreviated
			}
		}
	}

	return name[:maxLen-1] + "."
}

// isSameDay checks if two times are on the same day
func isSameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}
