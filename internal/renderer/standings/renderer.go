package standings

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/preferences"
)

// StandingsRenderer handles rendering division and wild card standings
type StandingsRenderer struct {
	display   display.Display
	canvas    display.Canvas
	font      display.Font
	smallFont display.Font
	config    StandingsConfig
	logger    Logger

	// Preference integration
	preferenceEngine *preferences.Engine
}

// StandingsConfig configures the standings renderer
type StandingsConfig struct {
	// Display layout
	ShowDivisionName bool `json:"show_division_name"` // Show division name header
	ShowWildCard     bool `json:"show_wild_card"`     // Include wild card standings
	ShowGamesBack    bool `json:"show_games_back"`    // Show GB column
	ShowWinLoss      bool `json:"show_win_loss"`      // Show W-L record
	ShowPct          bool `json:"show_pct"`           // Show win percentage

	// Timing
	DisplayDuration time.Duration `json:"display_duration"` // Base display duration per division
	ScrollSpeed     int           `json:"scroll_speed"`     // Scroll speed for long division names
	TransitionDelay time.Duration `json:"transition_delay"` // Delay between divisions

	// Layout preferences
	TeamsPerPage       int  `json:"teams_per_page"`      // Maximum teams shown at once
	CompactMode        bool `json:"compact_mode"`        // Condensed display mode
	HighlightFavorites bool `json:"highlight_favorites"` // Highlight favorite teams

	// Colors
	Colors StandingsColors `json:"colors"`
}

// StandingsColors defines color scheme for standings display
type StandingsColors struct {
	Background     color.RGBA `json:"background"`
	Text           color.RGBA `json:"text"`
	DivisionHeader color.RGBA `json:"division_header"`
	TeamName       color.RGBA `json:"team_name"`
	Record         color.RGBA `json:"record"`
	GamesBack      color.RGBA `json:"games_back"`
	Favorite       color.RGBA `json:"favorite"`  // Favorite team highlight
	Playoff        color.RGBA `json:"playoff"`   // Playoff position highlight
	Separator      color.RGBA `json:"separator"` // Line separators
}

// Logger interface for standings renderer
type Logger interface {
	Debug(format string, args ...interface{})
	Info(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Error(format string, args ...interface{})
}

// StandingsPage represents a paginated view of standings
type StandingsPage struct {
	Division     models.Division       `json:"division"`
	Teams        []models.TeamStanding `json:"teams"`
	PageNumber   int                   `json:"page_number"`
	TotalPages   int                   `json:"total_pages"`
	ShowWildCard bool                  `json:"show_wild_card"`
}

// WildCardStandings represents wild card race standings
type WildCardStandings struct {
	League string                `json:"league"` // "AL" or "NL"
	Teams  []models.TeamStanding `json:"teams"`
}

// NewStandingsRenderer creates a new standings renderer
func NewStandingsRenderer(
	displayService display.Display,
	config StandingsConfig,
	logger Logger,
	preferenceEngine *preferences.Engine,
) *StandingsRenderer {
	return &StandingsRenderer{
		display:          displayService,
		canvas:           displayService.GetCanvas(),
		font:             display.DefaultFont(),
		smallFont:        display.SmallFont(),
		config:           config,
		logger:           logger,
		preferenceEngine: preferenceEngine,
	}
}

// RenderDivisionStandings renders a single division's standings
func (sr *StandingsRenderer) RenderDivisionStandings(division models.Division) error {
	sr.logger.Debug("Rendering standings for division: %s", division.Name)

	// Clear canvas
	sr.canvas.Clear()

	// Apply preference filtering if available
	filteredDivision := sr.applyPreferenceFiltering(division)

	// Create pages if division has many teams
	pages := sr.createStandingsPages(filteredDivision)

	for pageNum, page := range pages {
		if pageNum > 0 {
			// Pause between pages
			time.Sleep(sr.config.TransitionDelay)
			sr.canvas.Clear()
		}

		err := sr.renderStandingsPage(page)
		if err != nil {
			sr.logger.Error("Failed to render standings page %d: %v", pageNum+1, err)
			continue
		}

		// Display the page
		sr.display.Show()

		// Wait for display duration
		displayDuration := sr.getDisplayDuration(page)
		time.Sleep(displayDuration)
	}

	sr.logger.Info("Completed rendering division standings: %s", division.Name)
	return nil
}

// RenderWildCardStandings renders wild card standings for a league
func (sr *StandingsRenderer) RenderWildCardStandings(standings WildCardStandings) error {
	sr.logger.Debug("Rendering wild card standings for league: %s", standings.League)

	if !sr.config.ShowWildCard {
		sr.logger.Debug("Wild card display disabled in configuration")
		return nil
	}

	sr.canvas.Clear()

	// Create wild card display page
	page := StandingsPage{
		Division: models.Division{
			Name:  fmt.Sprintf("%s Wild Card", standings.League),
			Teams: standings.Teams,
		},
		Teams:        standings.Teams,
		PageNumber:   1,
		TotalPages:   1,
		ShowWildCard: true,
	}

	err := sr.renderStandingsPage(page)
	if err != nil {
		return fmt.Errorf("failed to render wild card page: %w", err)
	}

	sr.display.Show()
	time.Sleep(sr.getDisplayDuration(page))

	sr.logger.Info("Completed rendering wild card standings: %s", standings.League)
	return nil
}

// renderStandingsPage renders a single page of standings
func (sr *StandingsRenderer) renderStandingsPage(page StandingsPage) error {
	width := sr.display.Width()
	height := sr.display.Height()

	currentY := 1

	// Render division header if enabled
	if sr.config.ShowDivisionName && !page.ShowWildCard {
		currentY = sr.renderDivisionHeader(page.Division.Name, currentY, width)
		currentY += 2 // Add spacing
	} else if page.ShowWildCard {
		currentY = sr.renderWildCardHeader(page.Division.Name, currentY, width)
		currentY += 2
	}

	// Calculate available space for teams
	availableHeight := height - currentY - 1
	maxTeamsToShow := min(len(page.Teams), availableHeight/sr.getLineHeight())

	if maxTeamsToShow <= 0 {
		return fmt.Errorf("insufficient height to display teams")
	}

	// Render team standings
	for i, team := range page.Teams[:maxTeamsToShow] {
		if currentY >= height-1 {
			break // Prevent overflow
		}

		err := sr.renderTeamStanding(team, i+1, currentY, width)
		if err != nil {
			sr.logger.Warn("Failed to render team %s: %v", team.Team.Abbreviation, err)
			continue
		}

		currentY += sr.getLineHeight()
	}

	// Render page indicator if multiple pages
	if page.TotalPages > 1 {
		sr.renderPageIndicator(page.PageNumber, page.TotalPages, height-1, width)
	}

	return nil
}

// renderDivisionHeader renders the division name header
func (sr *StandingsRenderer) renderDivisionHeader(divisionName string, y, width int) int {
	// Truncate or scroll long division names if needed
	displayName := sr.truncateText(divisionName, width-4, sr.font)

	// Center the division name
	textWidth, _ := sr.font.MeasureString(displayName)
	x := max(0, (width-textWidth)/2)

	sr.canvas.DrawText(displayName, x, y, sr.config.Colors.DivisionHeader, sr.font)

	// Draw underline
	sr.canvas.DrawLine(2, y+sr.font.Height()+1, width-2, y+sr.font.Height()+1, sr.config.Colors.Separator)

	return y + sr.font.Height() + 1
}

// renderWildCardHeader renders the wild card header
func (sr *StandingsRenderer) renderWildCardHeader(headerText string, y, width int) int {
	displayName := sr.truncateText(headerText, width-4, sr.font)

	// Center the header
	textWidth, _ := sr.font.MeasureString(displayName)
	x := max(0, (width-textWidth)/2)

	sr.canvas.DrawText(displayName, x, y, sr.config.Colors.Playoff, sr.font)

	// Draw underline
	sr.canvas.DrawLine(2, y+sr.font.Height()+1, width-2, y+sr.font.Height()+1, sr.config.Colors.Separator)

	return y + sr.font.Height() + 1
}

// renderTeamStanding renders a single team's standing line
func (sr *StandingsRenderer) renderTeamStanding(team models.TeamStanding, rank, y, width int) error {
	currentX := 2

	// Determine if this team should be highlighted
	isHighlighted := sr.isTeamHighlighted(team.Team)
	baseColor := sr.config.Colors.Text
	if isHighlighted {
		baseColor = sr.config.Colors.Favorite
	}

	// Render rank (position)
	if rank <= 9 {
		rankText := fmt.Sprintf("%d", rank)
		sr.canvas.DrawText(rankText, currentX, y, baseColor, sr.smallFont)
		refWidth, _ := sr.smallFont.MeasureString("9")
		currentX += refWidth + 2
	}

	// Render team abbreviation
	teamAbbr := sr.truncateText(team.Team.Abbreviation, 6, sr.font)
	teamColor := sr.config.Colors.TeamName
	if isHighlighted {
		teamColor = sr.config.Colors.Favorite
	}
	sr.canvas.DrawText(teamAbbr, currentX, y, teamColor, sr.font)
	refWidth, _ := sr.font.MeasureString("XXXX")
	currentX += refWidth + 3

	// Calculate remaining width for record information
	remainingWidth := width - currentX - 2

	if sr.config.ShowWinLoss && remainingWidth > 20 {
		// Render W-L record
		record := fmt.Sprintf("%d-%d", team.Record.Wins, team.Record.Losses)
		sr.canvas.DrawText(record, currentX, y, sr.config.Colors.Record, sr.smallFont)
		refWidth, _ := sr.smallFont.MeasureString("99-99")
		currentX += refWidth + 3
		remainingWidth -= refWidth + 3
	}

	if sr.config.ShowGamesBack && remainingWidth > 15 {
		// Calculate and render games back
		gamesBack := sr.calculateGamesBack(team, rank)
		gbText := gamesBack
		if gamesBack == "0" || gamesBack == "0.0" {
			gbText = "-"
		}

		sr.canvas.DrawText(gbText, currentX, y, sr.config.Colors.GamesBack, sr.smallFont)
	}

	return nil
}

// renderPageIndicator renders page navigation indicator
func (sr *StandingsRenderer) renderPageIndicator(currentPage, totalPages, y, width int) {
	indicator := fmt.Sprintf("%d/%d", currentPage, totalPages)
	textWidth, _ := sr.smallFont.MeasureString(indicator)
	x := width - textWidth - 2

	sr.canvas.DrawText(indicator, x, y, sr.config.Colors.Text, sr.smallFont)
}

// applyPreferenceFiltering applies preference-based filtering to division standings
func (sr *StandingsRenderer) applyPreferenceFiltering(division models.Division) models.Division {
	if sr.preferenceEngine == nil {
		return division
	}

	// Use preference engine to filter standings
	filteredDivisions := sr.preferenceEngine.FilterStandings([]models.Division{division})
	if len(filteredDivisions) > 0 {
		return filteredDivisions[0]
	}

	return division
}

// createStandingsPages splits division standings into pages if needed
func (sr *StandingsRenderer) createStandingsPages(division models.Division) []StandingsPage {
	maxTeamsPerPage := sr.config.TeamsPerPage
	if maxTeamsPerPage <= 0 {
		maxTeamsPerPage = 8 // Default based on typical 32x32 display
	}

	teams := division.Teams
	totalTeams := len(teams)
	totalPages := (totalTeams + maxTeamsPerPage - 1) / maxTeamsPerPage

	if totalPages <= 1 {
		return []StandingsPage{{
			Division:     division,
			Teams:        teams,
			PageNumber:   1,
			TotalPages:   1,
			ShowWildCard: false,
		}}
	}

	pages := make([]StandingsPage, totalPages)
	for i := 0; i < totalPages; i++ {
		startIdx := i * maxTeamsPerPage
		endIdx := min(startIdx+maxTeamsPerPage, totalTeams)

		pages[i] = StandingsPage{
			Division:     division,
			Teams:        teams[startIdx:endIdx],
			PageNumber:   i + 1,
			TotalPages:   totalPages,
			ShowWildCard: false,
		}
	}

	return pages
}

// getDisplayDuration calculates display duration based on preferences
func (sr *StandingsRenderer) getDisplayDuration(page StandingsPage) time.Duration {
	baseDuration := sr.config.DisplayDuration

	// Check if this division contains favorite teams
	if sr.preferenceEngine != nil && sr.containsFavoriteTeams(page) {
		// Extend duration for divisions with favorite teams
		multiplier := 1.5 // 50% longer for favorite divisions
		return time.Duration(float64(baseDuration) * multiplier)
	}

	return baseDuration
}

// containsFavoriteTeams checks if the page contains any favorite teams
func (sr *StandingsRenderer) containsFavoriteTeams(page StandingsPage) bool {
	if sr.preferenceEngine == nil {
		return false
	}

	config := sr.preferenceEngine.GetConfig()
	for _, team := range page.Teams {
		for _, favorite := range config.FavoriteTeams {
			if strings.EqualFold(team.Team.Abbreviation, favorite) ||
				strings.EqualFold(team.Team.Name, favorite) {
				return true
			}
		}
	}

	return false
}

// isTeamHighlighted checks if a team should be visually highlighted
func (sr *StandingsRenderer) isTeamHighlighted(team models.Team) bool {
	if !sr.config.HighlightFavorites || sr.preferenceEngine == nil {
		return false
	}

	config := sr.preferenceEngine.GetConfig()
	for _, favorite := range config.FavoriteTeams {
		if strings.EqualFold(team.Abbreviation, favorite) ||
			strings.EqualFold(team.Name, favorite) {
			return true
		}
	}

	return false
}

// calculateGamesBack calculates games back for a team (simplified calculation)
func (sr *StandingsRenderer) calculateGamesBack(team models.TeamStanding, rank int) string {
	if rank == 1 {
		return "-"
	}

	// Simplified calculation - in real implementation would need leader's record
	// For now, return placeholder
	return fmt.Sprintf("%.1f", float64(rank-1)*0.5)
}

// truncateText truncates text to fit within specified width
func (sr *StandingsRenderer) truncateText(text string, maxWidth int, font display.Font) string {
	textWidth, _ := font.MeasureString(text)
	if textWidth <= maxWidth {
		return text
	}

	// Truncate with ellipsis
	for i := len(text) - 1; i > 0; i-- {
		truncated := text[:i] + "..."
		truncatedWidth, _ := font.MeasureString(truncated)
		if truncatedWidth <= maxWidth {
			return truncated
		}
	}

	return text[:1] // Return at least one character
}

// getLineHeight returns the height needed for one line of standings
func (sr *StandingsRenderer) getLineHeight() int {
	if sr.config.CompactMode {
		return sr.smallFont.Height() + 1
	}
	return sr.font.Height() + 2
}

// Helper functions
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// DefaultStandingsConfig returns default configuration for standings renderer
func DefaultStandingsConfig() StandingsConfig {
	return StandingsConfig{
		ShowDivisionName:   true,
		ShowWildCard:       false,
		ShowGamesBack:      true,
		ShowWinLoss:        true,
		ShowPct:            false,
		DisplayDuration:    15 * time.Second,
		ScrollSpeed:        2,
		TransitionDelay:    2 * time.Second,
		TeamsPerPage:       8,
		CompactMode:        false,
		HighlightFavorites: true,
		Colors: StandingsColors{
			Background:     color.RGBA{0, 0, 0, 255},
			Text:           color.RGBA{255, 255, 255, 255},
			DivisionHeader: color.RGBA{255, 215, 0, 255}, // Gold
			TeamName:       color.RGBA{200, 200, 200, 255},
			Record:         color.RGBA{150, 150, 255, 255}, // Light blue
			GamesBack:      color.RGBA{255, 200, 150, 255}, // Light orange
			Favorite:       color.RGBA{255, 100, 100, 255}, // Red highlight
			Playoff:        color.RGBA{0, 255, 0, 255},     // Green
			Separator:      color.RGBA{128, 128, 128, 255}, // Gray
		},
	}
}
