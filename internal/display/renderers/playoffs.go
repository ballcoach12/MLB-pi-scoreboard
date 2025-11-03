package renderers

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/logger"
	"mlb-led-scoreboard/internal/services/playoffs"
)

// PlayoffRenderer handles displaying playoff series information
type PlayoffRenderer struct {
	mu             sync.RWMutex
	display        display.Display
	config         PlayoffRenderConfig
	logger         *logger.Logger
	isActive       bool
	ctx            context.Context
	cancel         context.CancelFunc
	playoffTracker *playoffs.PlayoffTracker
	currentElement PlayoffElement
	elementIndex   int
	lastUpdate     time.Time
}

// PlayoffRenderConfig defines configuration for playoff rendering
type PlayoffRenderConfig struct {
	ElementDuration time.Duration `json:"element_duration"` // Time to show each element
	FontSize        int           `json:"font_size"`        // Font size for text
	ShowBracket     bool          `json:"show_bracket"`     // Show bracket information
	ShowProgress    bool          `json:"show_progress"`    // Show series progress
	CompactMode     bool          `json:"compact_mode"`     // Use compact display
	MaxSeries       int           `json:"max_series"`       // Maximum series to show
	TeamColors      bool          `json:"team_colors"`      // Use team colors
}

// PlayoffElement represents different types of playoff information to display
type PlayoffElement int

const (
	ElementBracket PlayoffElement = iota
	ElementSeries
	ElementStandings
	ElementUpcoming
)

// NewPlayoffRenderer creates a new playoff renderer
func NewPlayoffRenderer(display display.Display, tracker *playoffs.PlayoffTracker, config PlayoffRenderConfig, log *logger.Logger) *PlayoffRenderer {
	return &PlayoffRenderer{
		display:        display,
		config:         config,
		logger:         log,
		playoffTracker: tracker,
		currentElement: ElementBracket,
		elementIndex:   0,
		lastUpdate:     time.Time{},
	}
}

// Start begins the playoff rendering loop
func (pr *PlayoffRenderer) Start(ctx context.Context) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	if pr.isActive {
		return fmt.Errorf("playoff renderer already active")
	}

	pr.ctx, pr.cancel = context.WithCancel(ctx)
	pr.isActive = true

	pr.logger.Info("Starting playoff renderer")

	// Start rendering loop
	go pr.renderLoop(pr.ctx)

	return nil
}

// Stop stops the playoff renderer
func (pr *PlayoffRenderer) Stop() error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	if !pr.isActive {
		return fmt.Errorf("playoff renderer not active")
	}

	pr.isActive = false
	if pr.cancel != nil {
		pr.cancel()
	}

	pr.logger.Info("Stopping playoff renderer")
	return nil
}

// renderLoop runs the main rendering loop
func (pr *PlayoffRenderer) renderLoop(ctx context.Context) {
	ticker := time.NewTicker(pr.config.ElementDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			pr.logger.Debug("Playoff render loop stopped")
			return
		case <-ticker.C:
			if pr.shouldRender() {
				if err := pr.renderCurrentElement(); err != nil {
					pr.logger.Error("Error rendering playoff element: %v", err)
				}
				pr.advanceElement()
			}
		}
	}
}

// shouldRender determines if playoff information should be rendered
func (pr *PlayoffRenderer) shouldRender() bool {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	// Only render during playoff season
	return pr.playoffTracker != nil && pr.playoffTracker.IsPlayoffsActive()
}

// renderCurrentElement renders the current playoff element
func (pr *PlayoffRenderer) renderCurrentElement() error {
	pr.mu.RLock()
	element := pr.currentElement
	pr.mu.RUnlock()

	// Clear the display first
	if err := pr.display.Clear(); err != nil {
		return fmt.Errorf("failed to clear display: %w", err)
	}

	// Get display bounds (assuming standard LED matrix size)
	bounds := image.Rect(0, 0, 64, 32) // Default LED matrix size

	switch element {
	case ElementBracket:
		return pr.renderBracket(bounds)
	case ElementSeries:
		return pr.renderSeries(bounds)
	case ElementStandings:
		return pr.renderStandings(bounds)
	case ElementUpcoming:
		return pr.renderUpcoming(bounds)
	default:
		return fmt.Errorf("unknown playoff element: %d", element)
	}
}

// renderBracket renders the playoff bracket overview
func (pr *PlayoffRenderer) renderBracket(bounds image.Rectangle) error {
	bracket := pr.playoffTracker.GetBracket()
	if bracket == nil {
		return pr.renderNoPlayoffs()
	}

	font := pr.getFont()
	if font == nil {
		return fmt.Errorf("no font available")
	}

	y := 2

	// Title
	title := fmt.Sprintf("%d MLB PLAYOFFS", bracket.Season)
	if err := pr.display.DrawText(title, 2, y, color.RGBA{255, 255, 255, 255}, font); err != nil {
		return err
	}
	y += 10

	// Current round
	currentRound := pr.playoffTracker.GetCurrentRound()
	roundText := pr.formatRoundName(currentRound)
	if err := pr.display.DrawText(roundText, 2, y, color.RGBA{255, 255, 0, 255}, font); err != nil {
		return err
	}
	y += 10

	// Show progress for current round
	series := pr.playoffTracker.GetSeriesByRound(currentRound)
	if len(series) > 0 && y < bounds.Max.Y-8 {
		seriesText := fmt.Sprintf("%d SERIES", len(series))
		if err := pr.display.DrawText(seriesText, 2, y, color.RGBA{200, 200, 200, 255}, font); err != nil {
			return err
		}
	}

	return pr.display.Show()
}

// renderSeries renders current playoff series information
func (pr *PlayoffRenderer) renderSeries(bounds image.Rectangle) error {
	series := pr.playoffTracker.GetAllSeries()
	if len(series) == 0 {
		return pr.renderNoPlayoffs()
	}

	font := pr.getFont()
	if font == nil {
		return fmt.Errorf("no font available")
	}

	// Select series to display based on element index
	seriesIndex := pr.elementIndex % len(series)
	currentSeries := series[seriesIndex]

	y := 2

	// Series title (round)
	roundText := pr.formatRoundName(currentSeries.Round)
	if err := pr.display.DrawText(roundText, 2, y, color.RGBA{255, 255, 0, 255}, font); err != nil {
		return err
	}
	y += 10

	// Team matchup
	matchup := fmt.Sprintf("%s vs %s", currentSeries.AwayTeam.Abbreviation, currentSeries.HomeTeam.Abbreviation)
	if err := pr.display.DrawText(matchup, 2, y, color.RGBA{255, 255, 255, 255}, font); err != nil {
		return err
	}
	y += 8

	// Series score
	seriesScore := fmt.Sprintf("%d-%d", currentSeries.AwayWins, currentSeries.HomeWins)
	if err := pr.display.DrawText(seriesScore, 2, y, color.RGBA{255, 255, 255, 255}, font); err != nil {
		return err
	}
	y += 8

	// Status
	status := "IN PROGRESS"
	statusColor := color.RGBA{0, 255, 0, 255}
	if currentSeries.IsComplete {
		status = "COMPLETE"
		statusColor = color.RGBA{255, 255, 0, 255}
		if currentSeries.Winner != nil {
			status = fmt.Sprintf("%s WINS", currentSeries.Winner.Abbreviation)
		}
	}

	if y < bounds.Max.Y-8 {
		if err := pr.display.DrawText(status, 2, y, statusColor, font); err != nil {
			return err
		}
	}

	return pr.display.Show()
}

// renderStandings renders playoff standings/bracket standings
func (pr *PlayoffRenderer) renderStandings(bounds image.Rectangle) error {
	bracket := pr.playoffTracker.GetBracket()
	if bracket == nil {
		return pr.renderNoPlayoffs()
	}

	font := pr.getFont()
	if font == nil {
		return fmt.Errorf("no font available")
	}

	y := 2

	// Title
	if err := pr.display.DrawText("PLAYOFF TEAMS", 2, y, color.RGBA{255, 255, 255, 255}, font); err != nil {
		return err
	}
	y += 10

	// Show AL teams
	if err := pr.display.DrawText("AMERICAN LEAGUE", 2, y, color.RGBA{255, 0, 0, 255}, font); err != nil {
		return err
	}
	y += 8

	// Show NL teams
	if y < bounds.Max.Y-16 {
		if err := pr.display.DrawText("NATIONAL LEAGUE", 2, y, color.RGBA{0, 0, 255, 255}, font); err != nil {
			return err
		}
	}

	return pr.display.Show()
}

// renderUpcoming renders upcoming playoff games
func (pr *PlayoffRenderer) renderUpcoming(bounds image.Rectangle) error {
	seriesStatuses := pr.playoffTracker.GetSeriesStatus()
	if len(seriesStatuses) == 0 {
		return pr.renderNoPlayoffs()
	}

	font := pr.getFont()
	if font == nil {
		return fmt.Errorf("no font available")
	}

	y := 2

	// Title
	if err := pr.display.DrawText("NEXT GAMES", 2, y, color.RGBA{255, 255, 255, 255}, font); err != nil {
		return err
	}
	y += 10

	// Find upcoming games
	upcomingCount := 0
	for _, status := range seriesStatuses {
		if status.NextGameDate != nil && upcomingCount < 2 && y < bounds.Max.Y-8 {
			// Format game info
			gameInfo := fmt.Sprintf("%s@%s", status.AwayTeam, status.HomeTeam)
			if err := pr.display.DrawText(gameInfo, 2, y, color.RGBA{255, 255, 255, 255}, font); err != nil {
				return err
			}
			y += 8

			// Format date/time
			if y < bounds.Max.Y-8 {
				timeStr := status.NextGameDate.Format("Jan 2 3:04PM")
				if err := pr.display.DrawText(timeStr, 2, y, color.RGBA{200, 200, 200, 255}, font); err != nil {
					return err
				}
				y += 10
				upcomingCount++
			}
		}
	}

	if upcomingCount == 0 {
		if err := pr.display.DrawText("NO UPCOMING", 2, y, color.RGBA{200, 200, 200, 255}, font); err != nil {
			return err
		}
	}

	return pr.display.Show()
}

// renderNoPlayoffs renders a message when no playoffs are active
func (pr *PlayoffRenderer) renderNoPlayoffs() error {
	font := pr.getFont()
	if font == nil {
		return fmt.Errorf("no font available")
	}

	text := "NO PLAYOFFS ACTIVE"
	if err := pr.display.DrawText(text, 2, 10, color.RGBA{255, 255, 255, 255}, font); err != nil {
		return err
	}
	return pr.display.Show()
}

// advanceElement moves to the next playoff element
func (pr *PlayoffRenderer) advanceElement() {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.elementIndex++

	// Cycle through elements
	switch pr.currentElement {
	case ElementBracket:
		pr.currentElement = ElementSeries
	case ElementSeries:
		pr.currentElement = ElementStandings
	case ElementStandings:
		pr.currentElement = ElementUpcoming
	case ElementUpcoming:
		pr.currentElement = ElementBracket
		pr.elementIndex = 0 // Reset for series cycling
	}

	pr.logger.Debug("Advanced to playoff element: %d", pr.currentElement)
}

// formatRoundName converts PlayoffRound to display text
func (pr *PlayoffRenderer) formatRoundName(round playoffs.PlayoffRound) string {
	switch round {
	case playoffs.RoundWildCard:
		return "WILD CARD"
	case playoffs.RoundDivisional:
		return "DIVISIONAL"
	case playoffs.RoundChampionship:
		return "LEAGUE CHAMPIONSHIP"
	case playoffs.RoundWorldSeries:
		return "WORLD SERIES"
	case playoffs.RoundComplete:
		return "SEASON COMPLETE"
	default:
		return "PLAYOFFS"
	}
}

// getFont returns the font for rendering text
func (pr *PlayoffRenderer) getFont() display.Font {
	// Return nil to use default font - actual implementation would load font based on config.FontSize
	return nil
}

// IsActive returns whether the playoff renderer is active
func (pr *PlayoffRenderer) IsActive() bool {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	return pr.isActive
}

// UpdateTracker updates the playoff tracker reference
func (pr *PlayoffRenderer) UpdateTracker(tracker *playoffs.PlayoffTracker) {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.playoffTracker = tracker
	pr.lastUpdate = time.Now()
	pr.logger.Debug("Updated playoff tracker reference")
}

// GetConfig returns the current configuration
func (pr *PlayoffRenderer) GetConfig() PlayoffRenderConfig {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	return pr.config
}

// UpdateConfig updates the renderer configuration
func (pr *PlayoffRenderer) UpdateConfig(config PlayoffRenderConfig) {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.config = config
	pr.logger.Debug("Updated playoff renderer configuration")
}

// GetCurrentElement returns the current display element
func (pr *PlayoffRenderer) GetCurrentElement() PlayoffElement {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	return pr.currentElement
}

// ForceElement forces display of a specific playoff element
func (pr *PlayoffRenderer) ForceElement(element PlayoffElement) {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.currentElement = element
	pr.elementIndex = 0
	pr.logger.Debug("Forced playoff element to: %d", element)
}

// GetLastUpdate returns the timestamp of the last update
func (pr *PlayoffRenderer) GetLastUpdate() time.Time {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	return pr.lastUpdate
}

// DefaultPlayoffRenderConfig returns default configuration for playoff rendering
func DefaultPlayoffRenderConfig() PlayoffRenderConfig {
	return PlayoffRenderConfig{
		ElementDuration: 10 * time.Second, // Show each element for 10 seconds
		FontSize:        8,                // Small font for compact display
		ShowBracket:     true,             // Show bracket information
		ShowProgress:    true,             // Show series progress
		CompactMode:     true,             // Use compact display for LED matrix
		MaxSeries:       4,                // Show up to 4 series
		TeamColors:      false,            // Don't use team colors (LED matrix limitations)
	}
}
