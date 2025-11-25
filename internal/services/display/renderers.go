package display

import (
	"fmt"
	"image/color"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
)

// Rendering helper methods for different content types

// renderPreviewGame renders a game in preview status
func (s *Service) renderPreviewGame(canvas display.Canvas, game *models.Game, layout Layout) error {
	// Simple preview rendering - show teams and start time
	y := layout.Spacing.Padding

	// Away team
	awayText := fmt.Sprintf("%s @ ", game.AwayTeam.Abbreviation)
	if err := s.renderText(canvas, awayText, 0, y, display.ColorWhite); err != nil {
		return err
	}

	// Home team
	homeText := game.HomeTeam.Abbreviation
	if err := s.renderText(canvas, homeText, len(awayText)*6, y, display.ColorWhite); err != nil {
		return err
	}

	// Start time (simplified)
	y += 10
	timeText := game.StartTime.Format("3:04 PM")
	if err := s.renderText(canvas, timeText, 0, y, display.ColorYellow); err != nil {
		return err
	}

	return s.display.Show()
}

// renderLiveGame renders a game in live status
func (s *Service) renderLiveGame(canvas display.Canvas, game *models.Game, layout Layout) error {
	y := layout.Spacing.Padding

	// Away team and score
	awayText := fmt.Sprintf("%s %d", game.AwayTeam.Abbreviation, game.Score.Away)
	if err := s.renderText(canvas, awayText, 0, y, display.ColorWhite); err != nil {
		return err
	}

	// Home team and score
	y += 10
	homeText := fmt.Sprintf("%s %d", game.HomeTeam.Abbreviation, game.Score.Home)
	if err := s.renderText(canvas, homeText, 0, y, display.ColorWhite); err != nil {
		return err
	}

	// Inning
	y += 10
	inningText := fmt.Sprintf("T%d", game.Inning)
	if game.InningHalf == "Bottom" {
		inningText = fmt.Sprintf("B%d", game.Inning)
	}
	if err := s.renderText(canvas, inningText, 0, y, display.ColorGreen); err != nil {
		return err
	}

	return s.display.Show()
}

// renderFinalGame renders a completed game
func (s *Service) renderFinalGame(canvas display.Canvas, game *models.Game, layout Layout) error {
	y := layout.Spacing.Padding

	// "FINAL" indicator
	if err := s.renderText(canvas, "FINAL", 0, y, display.ColorRed); err != nil {
		return err
	}

	// Away team and score
	y += 10
	awayText := fmt.Sprintf("%s %d", game.AwayTeam.Abbreviation, game.Score.Away)
	if err := s.renderText(canvas, awayText, 0, y, display.ColorWhite); err != nil {
		return err
	}

	// Home team and score
	y += 10
	homeText := fmt.Sprintf("%s %d", game.HomeTeam.Abbreviation, game.Score.Home)
	if err := s.renderText(canvas, homeText, 0, y, display.ColorWhite); err != nil {
		return err
	}

	return s.display.Show()
}

// renderPostponedGame renders a postponed or cancelled game
func (s *Service) renderPostponedGame(canvas display.Canvas, game *models.Game, layout Layout) error {
	y := layout.Spacing.Padding

	// Status
	statusText := string(game.Status)
	if err := s.renderText(canvas, statusText, 0, y, display.ColorOrange); err != nil {
		return err
	}

	// Teams
	y += 10
	teamsText := fmt.Sprintf("%s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	if err := s.renderText(canvas, teamsText, 0, y, display.ColorWhite); err != nil {
		return err
	}

	return s.display.Show()
}

// renderGenericGame renders a game with unknown status
func (s *Service) renderGenericGame(canvas display.Canvas, game *models.Game, layout Layout) error {
	y := layout.Spacing.Padding

	// Teams
	teamsText := fmt.Sprintf("%s @ %s", game.AwayTeam.Abbreviation, game.HomeTeam.Abbreviation)
	if err := s.renderText(canvas, teamsText, 0, y, display.ColorWhite); err != nil {
		return err
	}

	// Status
	y += 10
	statusText := string(game.Status)
	if err := s.renderText(canvas, statusText, 0, y, display.ColorCyan); err != nil {
		return err
	}

	return s.display.Show()
}

// renderStandingsContent renders division standings
func (s *Service) renderStandingsContent(canvas display.Canvas, standings []models.Division, layout Layout) error {
	y := layout.Spacing.Padding

	// Render first division (simplified)
	if len(standings) > 0 {
		division := standings[0]

		// Division name
		if err := s.renderText(canvas, division.Name, 0, y, display.ColorYellow); err != nil {
			return err
		}

		// Show top few teams
		y += 10
		for i, teamStanding := range division.Teams {
			if i >= 3 { // Limit to top 3 teams for space
				break
			}

			teamText := fmt.Sprintf("%s %d-%d", teamStanding.Team.Abbreviation, teamStanding.Record.Wins, teamStanding.Record.Losses)
			if err := s.renderText(canvas, teamText, 0, y, display.ColorWhite); err != nil {
				return err
			}
			y += 8
		}
	}

	return s.display.Show()
}

// renderNewsContent renders news items
func (s *Service) renderNewsContent(canvas display.Canvas, items []models.NewsItem, layout Layout) error {
	y := layout.Spacing.Padding

	// Show first news item (simplified scrolling would be more complex)
	if len(items) > 0 {
		item := items[0]

		// Title (truncated if too long)
		title := item.Title
		if len(title) > 20 {
			title = title[:17] + "..."
		}

		if err := s.renderText(canvas, title, 0, y, display.ColorWhite); err != nil {
			return err
		}

		// Source
		y += 10
		if err := s.renderText(canvas, item.Source, 0, y, display.ColorCyan); err != nil {
			return err
		}
	}

	return s.display.Show()
}

// renderWeatherContent renders weather information
func (s *Service) renderWeatherContent(canvas display.Canvas, weather *models.Weather, layout Layout) error {
	y := layout.Spacing.Padding

	// Location
	if err := s.renderText(canvas, weather.Location, 0, y, display.ColorYellow); err != nil {
		return err
	}

	// Temperature
	y += 10
	tempText := fmt.Sprintf("%.0f°F", weather.Temperature)
	if err := s.renderText(canvas, tempText, 0, y, display.ColorWhite); err != nil {
		return err
	}

	// Condition
	y += 10
	condition := weather.Condition
	if len(condition) > 15 {
		condition = condition[:12] + "..."
	}
	if err := s.renderText(canvas, condition, 0, y, display.ColorCyan); err != nil {
		return err
	}

	return s.display.Show()
}

// renderText renders text at the specified position using a simple font
func (s *Service) renderText(canvas display.Canvas, text string, x, y int, c color.Color) error {
	// Simple character-by-character rendering using pixel operations
	// This is a basic implementation - in practice you'd use proper font rendering

	for i, char := range text {
		charX := x + (i * 6) // 6 pixels per character width

		if charX >= s.capabilities.Width {
			break // Text extends beyond display width
		}

		if err := s.renderChar(canvas, char, charX, y, c); err != nil {
			return err
		}
	}

	return nil
}

// renderChar renders a single character using simple pixel patterns
func (s *Service) renderChar(canvas display.Canvas, char rune, x, y int, c color.Color) error {
	// Simple 5x7 character patterns (very basic implementation)
	// In practice, you'd use proper bitmap fonts or font libraries

	switch char {
	case ' ':
		// Space - no pixels
		return nil
	case 'A', 'a':
		// Simple 'A' pattern
		canvas.Set(x+1, y, c)
		canvas.Set(x+2, y, c)
		canvas.Set(x+3, y, c)
		canvas.Set(x, y+1, c)
		canvas.Set(x+4, y+1, c)
		canvas.Set(x, y+2, c)
		canvas.Set(x+1, y+2, c)
		canvas.Set(x+2, y+2, c)
		canvas.Set(x+3, y+2, c)
		canvas.Set(x+4, y+2, c)
		canvas.Set(x, y+3, c)
		canvas.Set(x+4, y+3, c)
		canvas.Set(x, y+4, c)
		canvas.Set(x+4, y+4, c)
	case '@':
		// Simple @ symbol
		canvas.Set(x+1, y, c)
		canvas.Set(x+2, y, c)
		canvas.Set(x, y+1, c)
		canvas.Set(x+3, y+1, c)
		canvas.Set(x+1, y+2, c)
		canvas.Set(x+2, y+2, c)
	default:
		// Default character - simple rectangle
		canvas.Set(x, y, c)
		canvas.Set(x+1, y, c)
		canvas.Set(x, y+1, c)
		canvas.Set(x+1, y+1, c)
		canvas.Set(x, y+2, c)
		canvas.Set(x+1, y+2, c)
		canvas.Set(x, y+3, c)
		canvas.Set(x+1, y+3, c)
	}

	return nil
}
