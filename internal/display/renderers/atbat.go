package renderers

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// AtBatRenderer handles specialized at-bat situation display functionality
type AtBatRenderer struct {
	config AtBatRenderConfig
	logger Logger
}

// AtBatRenderConfig holds configuration for at-bat rendering
type AtBatRenderConfig struct {
	ShowBatter     bool `json:"show_batter"`      // Display current batter
	ShowPitcher    bool `json:"show_pitcher"`     // Display current pitcher
	ShowCount      bool `json:"show_count"`       // Display ball/strike count
	ShowOuts       bool `json:"show_outs"`        // Display number of outs
	ShowBases      bool `json:"show_bases"`       // Display base runners
	ShowStats      bool `json:"show_stats"`       // Show batting avg, ERA
	ShowPitchCount bool `json:"show_pitch_count"` // Show total pitches in at-bat
	ShowLastPitch  bool `json:"show_last_pitch"`  // Show last pitch information
	ShowLastPlay   bool `json:"show_last_play"`   // Show result of last play
	CompactMode    bool `json:"compact_mode"`     // Use compact layout
	AnimateBases   bool `json:"animate_bases"`    // Animate base runner changes
	BlinkOuts      bool `json:"blink_outs"`       // Blink out indicators

	// Colors
	BackgroundColor   color.Color `json:"background_color"`
	BatterColor       color.Color `json:"batter_color"`
	PitcherColor      color.Color `json:"pitcher_color"`
	CountColor        color.Color `json:"count_color"`
	OutsColor         color.Color `json:"outs_color"`
	BaseEmptyColor    color.Color `json:"base_empty_color"`
	BaseOccupiedColor color.Color `json:"base_occupied_color"`
	StatsColor        color.Color `json:"stats_color"`
	HighlightColor    color.Color `json:"highlight_color"`
	AlertColor        color.Color `json:"alert_color"`
}

// DefaultAtBatRenderConfig returns default configuration
func DefaultAtBatRenderConfig() AtBatRenderConfig {
	return AtBatRenderConfig{
		ShowBatter:     true,
		ShowPitcher:    true,
		ShowCount:      true,
		ShowOuts:       true,
		ShowBases:      true,
		ShowStats:      false, // Too much for small displays
		ShowPitchCount: false,
		ShowLastPitch:  false,
		ShowLastPlay:   true,
		CompactMode:    true,
		AnimateBases:   false, // Keep simple for LED matrix
		BlinkOuts:      false,

		BackgroundColor:   color.RGBA{0, 0, 0, 255},       // Black
		BatterColor:       color.RGBA{255, 255, 255, 255}, // White
		PitcherColor:      color.RGBA{200, 200, 200, 255}, // Light Gray
		CountColor:        color.RGBA{255, 255, 0, 255},   // Yellow
		OutsColor:         color.RGBA{255, 0, 0, 255},     // Red
		BaseEmptyColor:    color.RGBA{100, 100, 100, 255}, // Dark Gray
		BaseOccupiedColor: color.RGBA{0, 255, 0, 255},     // Green
		StatsColor:        color.RGBA{0, 200, 255, 255},   // Light Blue
		HighlightColor:    color.RGBA{255, 0, 255, 255},   // Magenta
		AlertColor:        color.RGBA{255, 165, 0, 255},   // Orange
	}
}

// NewAtBatRenderer creates a new at-bat renderer
func NewAtBatRenderer(config AtBatRenderConfig, logger Logger) *AtBatRenderer {
	return &AtBatRenderer{
		config: config,
		logger: logger,
	}
}

// RenderAtBat renders the current at-bat situation
func (abr *AtBatRenderer) RenderAtBat(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font) error {
	if game == nil {
		return fmt.Errorf("game is nil")
	}

	canvas.Clear()

	if abr.config.CompactMode || bounds.Max.Y <= 32 {
		return abr.renderCompactAtBat(canvas, bounds, game, font)
	}

	return abr.renderFullAtBat(canvas, bounds, game, font)
}

// renderFullAtBat renders complete at-bat information
func (abr *AtBatRenderer) renderFullAtBat(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font) error {
	currentY := 2

	// Batter information (top line)
	if abr.config.ShowBatter {
		batterText := abr.formatBatterInfo(game.AtBat.Batter)
		canvas.DrawText(batterText, 2, currentY, abr.config.BatterColor, font)
		currentY += 10
	}

	// Pitcher information
	if abr.config.ShowPitcher {
		pitcherText := abr.formatPitcherInfo(game.AtBat.Pitcher)
		canvas.DrawText(pitcherText, 2, currentY, abr.config.PitcherColor, font)
		currentY += 10
	}

	// Count and outs
	if abr.config.ShowCount || abr.config.ShowOuts {
		countText := abr.formatCountAndOuts(game.AtBat.Count, game.AtBat.Outs)
		canvas.DrawText(countText, 2, currentY, abr.config.CountColor, font)
		currentY += 12
	}

	// Base runners
	if abr.config.ShowBases {
		abr.renderBases(canvas, bounds, game.AtBat.Bases, currentY)
		currentY += 16
	}

	// Last play/pitch information
	if abr.config.ShowLastPlay && game.AtBat.LastPlay != nil {
		playText := abr.formatLastPlay(*game.AtBat.LastPlay)
		canvas.DrawText(playText, 2, currentY, abr.config.HighlightColor, font)
	} else if abr.config.ShowLastPitch && game.AtBat.LastPitch != nil {
		pitchText := abr.formatLastPitch(*game.AtBat.LastPitch)
		canvas.DrawText(pitchText, 2, currentY, abr.config.HighlightColor, font)
	}

	return nil
}

// renderCompactAtBat renders compact at-bat display for small screens
func (abr *AtBatRenderer) renderCompactAtBat(canvas display.Canvas, bounds image.Rectangle, game *models.Game, font display.Font) error {
	// Line 1: Batter and count
	line1 := ""
	if abr.config.ShowBatter {
		batterName := abr.formatPlayerName(game.AtBat.Batter.Name)
		line1 = fmt.Sprintf("BAT: %s", batterName)
	}

	if abr.config.ShowCount {
		countText := fmt.Sprintf("%d-%d", game.AtBat.Count.Balls, game.AtBat.Count.Strikes)
		if line1 != "" {
			line1 += fmt.Sprintf(" (%s)", countText)
		} else {
			line1 = fmt.Sprintf("Count: %s", countText)
		}
	}

	if line1 != "" {
		canvas.DrawText(line1, 2, 8, abr.config.BatterColor, font)
	}

	// Line 2: Outs and bases
	line2 := ""
	if abr.config.ShowOuts {
		line2 = fmt.Sprintf("%d outs", game.AtBat.Outs)
	}

	canvas.DrawText(line2, 2, 20, abr.config.OutsColor, font)

	// Compact bases display (right side)
	if abr.config.ShowBases && bounds.Max.X >= 50 {
		abr.renderCompactBases(canvas, bounds, game.AtBat.Bases)
	}

	// Last play on bottom line if space allows
	if abr.config.ShowLastPlay && game.AtBat.LastPlay != nil && bounds.Max.Y >= 32 {
		playText := abr.formatLastPlayCompact(*game.AtBat.LastPlay)
		canvas.DrawText(playText, 2, 32, abr.config.HighlightColor, font)
	}

	return nil
}

// renderBases renders base runner status in diamond formation
func (abr *AtBatRenderer) renderBases(canvas display.Canvas, bounds image.Rectangle, bases models.Bases, y int) {
	centerX := bounds.Max.X / 2
	baseSize := 4

	// Second base (top of diamond)
	secondColor := abr.getBaseColor(bases.Second)
	abr.drawBase(canvas, centerX, y, baseSize, secondColor)

	// First base (right)
	firstColor := abr.getBaseColor(bases.First)
	abr.drawBase(canvas, centerX+12, y+8, baseSize, firstColor)

	// Third base (left)
	thirdColor := abr.getBaseColor(bases.Third)
	abr.drawBase(canvas, centerX-12, y+8, baseSize, thirdColor)

	// Home plate (bottom) - always empty during at-bat
	abr.drawBase(canvas, centerX, y+16, baseSize, abr.config.BaseEmptyColor)

	// Add base labels if space allows
	if bounds.Max.X >= 64 {
		canvas.DrawText("2", centerX-2, y-6, abr.config.StatsColor, nil)
		canvas.DrawText("1", centerX+10, y+2, abr.config.StatsColor, nil)
		canvas.DrawText("3", centerX-14, y+2, abr.config.StatsColor, nil)
		canvas.DrawText("H", centerX-2, y+22, abr.config.StatsColor, nil)
	}
}

// renderCompactBases renders bases as small indicators
func (abr *AtBatRenderer) renderCompactBases(canvas display.Canvas, bounds image.Rectangle, bases models.Bases) {
	baseX := bounds.Max.X - 12
	baseY := 16

	// Three small rectangles for the bases
	canvas.FillRect(baseX, baseY-4, 2, 2, abr.getBaseColor(bases.Second)) // 2nd
	canvas.FillRect(baseX+4, baseY, 2, 2, abr.getBaseColor(bases.First))  // 1st
	canvas.FillRect(baseX-4, baseY, 2, 2, abr.getBaseColor(bases.Third))  // 3rd
}

// drawBase draws a single base
func (abr *AtBatRenderer) drawBase(canvas display.Canvas, x, y, size int, baseColor color.Color) {
	// Draw base as filled rectangle
	canvas.FillRect(x-size/2, y-size/2, size, size, baseColor)

	// Add border for visibility
	borderColor := color.RGBA{255, 255, 255, 255}
	if baseColor == abr.config.BaseOccupiedColor {
		borderColor = color.RGBA{0, 0, 0, 255} // Black border for occupied bases
	}
	canvas.DrawRect(x-size/2, y-size/2, size, size, borderColor)
}

// getBaseColor returns the appropriate color for base status
func (abr *AtBatRenderer) getBaseColor(occupied bool) color.Color {
	if occupied {
		return abr.config.BaseOccupiedColor
	}
	return abr.config.BaseEmptyColor
}

// formatBatterInfo formats batter information for display
func (abr *AtBatRenderer) formatBatterInfo(batter models.Player) string {
	name := abr.formatPlayerName(batter.Name)

	if abr.config.ShowStats && batter.BattingAvg > 0 {
		avg := fmt.Sprintf("%.3f", batter.BattingAvg)
		return fmt.Sprintf("BAT: %s (%s)", name, avg)
	}

	return fmt.Sprintf("BAT: %s", name)
}

// formatPitcherInfo formats pitcher information for display
func (abr *AtBatRenderer) formatPitcherInfo(pitcher models.Player) string {
	name := abr.formatPlayerName(pitcher.Name)

	if abr.config.ShowStats && pitcher.ERA > 0 {
		era := fmt.Sprintf("%.2f", pitcher.ERA)
		return fmt.Sprintf("PIT: %s (%s)", name, era)
	}

	return fmt.Sprintf("PIT: %s", name)
}

// formatCountAndOuts formats count and outs for display
func (abr *AtBatRenderer) formatCountAndOuts(count models.Count, outs int) string {
	result := ""

	if abr.config.ShowCount {
		result = fmt.Sprintf("Count: %d-%d", count.Balls, count.Strikes)
	}

	if abr.config.ShowOuts {
		outsText := fmt.Sprintf("%d outs", outs)
		if result != "" {
			result += fmt.Sprintf(" • %s", outsText)
		} else {
			result = outsText
		}
	}

	return result
}

// formatLastPitch formats last pitch information
func (abr *AtBatRenderer) formatLastPitch(pitch models.Pitch) string {
	if pitch.Speed > 0 {
		return fmt.Sprintf("%s %.1f mph - %s", pitch.Type, pitch.Speed, pitch.Result)
	}
	return fmt.Sprintf("%s - %s", pitch.Type, pitch.Result)
}

// formatLastPlay formats last play information
func (abr *AtBatRenderer) formatLastPlay(play models.Play) string {
	if play.RBI > 0 {
		return fmt.Sprintf("%s (%d RBI)", play.Result, play.RBI)
	}
	return play.Result
}

// formatLastPlayCompact formats last play in compact form
func (abr *AtBatRenderer) formatLastPlayCompact(play models.Play) string {
	// Abbreviate common results
	result := play.Result
	result = strings.Replace(result, "Ground out", "GO", 1)
	result = strings.Replace(result, "Fly out", "FO", 1)
	result = strings.Replace(result, "Strike out", "K", 1)
	result = strings.Replace(result, "Single", "1B", 1)
	result = strings.Replace(result, "Double", "2B", 1)
	result = strings.Replace(result, "Triple", "3B", 1)
	result = strings.Replace(result, "Home run", "HR", 1)
	result = strings.Replace(result, "Walk", "BB", 1)

	if len(result) > 20 {
		result = result[:17] + "..."
	}

	return result
}

// formatPlayerName shortens player names for display
func (abr *AtBatRenderer) formatPlayerName(name string) string {
	parts := strings.Fields(name)
	if len(parts) >= 2 {
		// Use first initial and last name for space
		return fmt.Sprintf("%s. %s", string(parts[0][0]), parts[len(parts)-1])
	}
	return name
}

// RenderCountUpdate renders count update with highlighting
func (abr *AtBatRenderer) RenderCountUpdate(canvas display.Canvas, bounds image.Rectangle, oldCount, newCount models.Count, font display.Font) error {
	canvas.Clear()

	// Highlight changed count elements
	ballsColor := abr.config.CountColor
	strikesColor := abr.config.CountColor

	if oldCount.Balls != newCount.Balls {
		ballsColor = abr.config.HighlightColor
	}
	if oldCount.Strikes != newCount.Strikes {
		strikesColor = abr.config.HighlightColor
	}

	// Display count with highlighting
	ballsText := fmt.Sprintf("Balls: %d", newCount.Balls)
	strikesText := fmt.Sprintf("Strikes: %d", newCount.Strikes)

	canvas.DrawText(ballsText, 2, 10, ballsColor, font)
	canvas.DrawText(strikesText, 2, 22, strikesColor, font)

	return nil
}

// RenderBaseRunnerUpdate renders base runner changes with highlighting
func (abr *AtBatRenderer) RenderBaseRunnerUpdate(canvas display.Canvas, bounds image.Rectangle, oldBases, newBases models.Bases, font display.Font) error {
	canvas.Clear()

	// Render bases with highlighting for changes
	centerX := bounds.Max.X / 2
	baseY := 16
	baseSize := 6

	// Check for changes and highlight accordingly
	secondColor := abr.getHighlightedBaseColor(oldBases.Second, newBases.Second)
	firstColor := abr.getHighlightedBaseColor(oldBases.First, newBases.First)
	thirdColor := abr.getHighlightedBaseColor(oldBases.Third, newBases.Third)

	abr.drawBase(canvas, centerX, baseY-8, baseSize, secondColor) // 2nd
	abr.drawBase(canvas, centerX+12, baseY, baseSize, firstColor) // 1st
	abr.drawBase(canvas, centerX-12, baseY, baseSize, thirdColor) // 3rd

	// Show status text
	statusText := abr.getBaseChangeStatus(oldBases, newBases)
	if statusText != "" {
		textX := (bounds.Max.X - len(statusText)*6) / 2
		canvas.DrawText(statusText, textX, bounds.Max.Y-8, abr.config.HighlightColor, font)
	}

	return nil
}

// getHighlightedBaseColor returns base color with highlighting for changes
func (abr *AtBatRenderer) getHighlightedBaseColor(oldOccupied, newOccupied bool) color.Color {
	if oldOccupied != newOccupied {
		// Base status changed - highlight it
		return abr.config.HighlightColor
	}
	return abr.getBaseColor(newOccupied)
}

// getBaseChangeStatus returns text describing base runner changes
func (abr *AtBatRenderer) getBaseChangeStatus(oldBases, newBases models.Bases) string {
	changes := []string{}

	if !oldBases.First && newBases.First {
		changes = append(changes, "Runner on 1st")
	} else if oldBases.First && !newBases.First {
		changes = append(changes, "1st base cleared")
	}

	if !oldBases.Second && newBases.Second {
		changes = append(changes, "Runner on 2nd")
	} else if oldBases.Second && !newBases.Second {
		changes = append(changes, "2nd base cleared")
	}

	if !oldBases.Third && newBases.Third {
		changes = append(changes, "Runner on 3rd")
	} else if oldBases.Third && !newBases.Third {
		changes = append(changes, "3rd base cleared")
	}

	if len(changes) == 0 {
		return ""
	}

	if len(changes) == 1 {
		return changes[0]
	}

	return "Runners moved"
}

// GetCountText returns formatted count text
func (abr *AtBatRenderer) GetCountText(count models.Count) string {
	return fmt.Sprintf("%d-%d", count.Balls, count.Strikes)
}

// GetBaseRunnersText returns text description of base runners
func (abr *AtBatRenderer) GetBaseRunnersText(bases models.Bases) string {
	runners := []string{}

	if bases.First {
		runners = append(runners, "1st")
	}
	if bases.Second {
		runners = append(runners, "2nd")
	}
	if bases.Third {
		runners = append(runners, "3rd")
	}

	if len(runners) == 0 {
		return "Bases empty"
	}

	return fmt.Sprintf("Runners on %s", strings.Join(runners, ", "))
}

// GetConfig returns the current configuration
func (abr *AtBatRenderer) GetConfig() AtBatRenderConfig {
	return abr.config
}

// UpdateConfig updates the renderer configuration
func (abr *AtBatRenderer) UpdateConfig(config AtBatRenderConfig) {
	abr.config = config
	abr.logger.Info("At-bat renderer configuration updated")
}
