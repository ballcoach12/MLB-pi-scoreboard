package graphics

import (
	"fmt"
	"image/color"

	"mlb-led-scoreboard/internal/assets/logos"
)

// ColorManager handles team color management and resolution
type ColorManager struct {
	teamColors map[string]logos.TeamColorScheme
}

// NewColorManager creates a new color manager
func NewColorManager() *ColorManager {
	return &ColorManager{
		teamColors: logos.GetAllTeamColors(),
	}
}

// GetTeamColors retrieves team color scheme
func (cm *ColorManager) GetTeamColors(teamID string) (logos.TeamColorScheme, error) {
	if colors, exists := cm.teamColors[teamID]; exists {
		return colors, nil
	}
	return logos.TeamColorScheme{}, fmt.Errorf("team colors not found for: %s", teamID)
}

// GetTeamPrimaryColor returns the primary color for a team
func (cm *ColorManager) GetTeamPrimaryColor(teamID string) color.RGBA {
	if colors, exists := cm.teamColors[teamID]; exists {
		return colors.Primary
	}
	// Default to white if team not found
	return color.RGBA{255, 255, 255, 255}
}

// GetTeamSecondaryColor returns the secondary color for a team
func (cm *ColorManager) GetTeamSecondaryColor(teamID string) color.RGBA {
	if colors, exists := cm.teamColors[teamID]; exists {
		return colors.Secondary
	}
	// Default to gray if team not found
	return color.RGBA{128, 128, 128, 255}
}

// GetContrastingColor returns a color that contrasts well with the given background
func (cm *ColorManager) GetContrastingColor(background color.RGBA) color.RGBA {
	// Calculate luminance using relative luminance formula
	r := float64(background.R) / 255.0
	g := float64(background.G) / 255.0
	b := float64(background.B) / 255.0

	// Convert to linear RGB
	if r <= 0.03928 {
		r = r / 12.92
	} else {
		r = ((r + 0.055) / 1.055) * ((r + 0.055) / 1.055) * 2.4
	}

	if g <= 0.03928 {
		g = g / 12.92
	} else {
		g = ((g + 0.055) / 1.055) * ((g + 0.055) / 1.055) * 2.4
	}

	if b <= 0.03928 {
		b = b / 12.92
	} else {
		b = ((b + 0.055) / 1.055) * ((b + 0.055) / 1.055) * 2.4
	}

	// Calculate luminance
	luminance := 0.2126*r + 0.7152*g + 0.0722*b

	// Return white for dark backgrounds, black for light backgrounds
	if luminance < 0.5 {
		return color.RGBA{255, 255, 255, 255} // White
	} else {
		return color.RGBA{0, 0, 0, 255} // Black
	}
}

// BlendColors blends two colors with the specified alpha
func (cm *ColorManager) BlendColors(color1, color2 color.RGBA, alpha float64) color.RGBA {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}

	invAlpha := 1.0 - alpha

	return color.RGBA{
		R: uint8(float64(color1.R)*invAlpha + float64(color2.R)*alpha),
		G: uint8(float64(color1.G)*invAlpha + float64(color2.G)*alpha),
		B: uint8(float64(color1.B)*invAlpha + float64(color2.B)*alpha),
		A: 255,
	}
}

// GetStatusColor returns appropriate color for game status
func (cm *ColorManager) GetStatusColor(status string) color.RGBA {
	switch status {
	case "Live", "In Progress":
		return color.RGBA{0, 255, 0, 255} // Green
	case "Final", "Completed":
		return color.RGBA{255, 255, 0, 255} // Yellow
	case "Preview", "Scheduled":
		return color.RGBA{0, 255, 255, 255} // Cyan
	case "Postponed", "Cancelled", "Suspended":
		return color.RGBA{255, 0, 0, 255} // Red
	case "Delayed":
		return color.RGBA{255, 165, 0, 255} // Orange
	default:
		return color.RGBA{255, 255, 255, 255} // White
	}
}

// GetInningColor returns appropriate color for inning display
func (cm *ColorManager) GetInningColor(inningHalf string, isLive bool) color.RGBA {
	if !isLive {
		return color.RGBA{128, 128, 128, 255} // Gray for completed games
	}

	switch inningHalf {
	case "top":
		return color.RGBA{255, 255, 0, 255} // Yellow
	case "bottom":
		return color.RGBA{0, 255, 255, 255} // Cyan
	default:
		return color.RGBA{255, 255, 255, 255} // White
	}
}

// AddTeamColors adds or updates team colors
func (cm *ColorManager) AddTeamColors(teamID string, colors logos.TeamColorScheme) {
	cm.teamColors[teamID] = colors
}

// ListAvailableTeams returns a list of teams with color schemes
func (cm *ColorManager) ListAvailableTeams() []string {
	teams := make([]string, 0, len(cm.teamColors))
	for teamID := range cm.teamColors {
		teams = append(teams, teamID)
	}
	return teams
}

// TeamColorPalette represents a full color palette for a team
type TeamColorPalette struct {
	TeamID     string
	Primary    color.RGBA
	Secondary  color.RGBA
	Text       color.RGBA // Contrasting text color
	Highlight  color.RGBA // For emphasis/highlights
	Background color.RGBA // For backgrounds
}

// GetTeamPalette returns a full color palette for a team
func (cm *ColorManager) GetTeamPalette(teamID string) TeamColorPalette {
	colors, exists := cm.teamColors[teamID]
	if !exists {
		// Return default palette
		return TeamColorPalette{
			TeamID:     teamID,
			Primary:    color.RGBA{255, 255, 255, 255}, // White
			Secondary:  color.RGBA{128, 128, 128, 255}, // Gray
			Text:       color.RGBA{0, 0, 0, 255},       // Black
			Highlight:  color.RGBA{255, 255, 0, 255},   // Yellow
			Background: color.RGBA{0, 0, 0, 255},       // Black
		}
	}

	return TeamColorPalette{
		TeamID:     teamID,
		Primary:    colors.Primary,
		Secondary:  colors.Secondary,
		Text:       cm.GetContrastingColor(colors.Primary),
		Highlight:  cm.BlendColors(colors.Primary, color.RGBA{255, 255, 0, 255}, 0.3),
		Background: cm.BlendColors(colors.Primary, color.RGBA{0, 0, 0, 255}, 0.8),
	}
}
