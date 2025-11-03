package terminal

import (
	"fmt"
	"image/color"
	"strings"

	"mlb-led-scoreboard/internal/assets/logos"
)

// LogoRenderer handles team logo rendering for terminal display
type LogoRenderer struct {
	colorRenderer *ColorRenderer
	logoConfig    logos.LogoConfig
	capabilities  TerminalCapabilities
}

// NewLogoRenderer creates a new logo renderer with terminal capabilities
func NewLogoRenderer(colorRenderer *ColorRenderer, logoConfig logos.LogoConfig, caps TerminalCapabilities) *LogoRenderer {
	return &LogoRenderer{
		colorRenderer: colorRenderer,
		logoConfig:    logoConfig,
		capabilities:  caps,
	}
}

// RenderTeamLogo renders a team logo at the specified position
func (r *LogoRenderer) RenderTeamLogo(teamCode string, x, y int) ([]PositionedCell, error) {
	switch r.logoConfig.Mode {
	case logos.LogoASCII:
		return r.renderASCIILogo(teamCode, x, y)
	case logos.LogoAbbrev:
		return r.renderAbbreviationLogo(teamCode, x, y)
	case logos.LogoDisabled:
		return nil, nil
	default:
		return nil, fmt.Errorf("unsupported logo mode: %v", r.logoConfig.Mode)
	}
}

// renderASCIILogo renders ASCII art version of team logo
func (r *LogoRenderer) renderASCIILogo(teamCode string, startX, startY int) ([]PositionedCell, error) {
	// Get team logo pattern
	teamLogo, err := logos.GetTeamLogo(teamCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get logo for team %s: %w", teamCode, err)
	}

	// Get team colors
	colorScheme, err := logos.GetTeamColors(teamCode)
	if err != nil {
		return nil, fmt.Errorf("no color scheme found for team %s: %w", teamCode, err)
	}

	// Determine color capability and get appropriate color
	var teamColor color.RGBA
	if r.capabilities.Supports24BitColor {
		teamColor = colorScheme.Primary
	} else if r.capabilities.SupportsColor {
		// Use primary color for 256-color or 16-color terminals
		teamColor = colorScheme.Primary
	} else {
		// For monochrome, we'll use white/black which maps to characters
		teamColor = color.RGBA{R: 255, G: 255, B: 255, A: 255} // White for visibility
	}

	var cells []PositionedCell

	// Render each row of the logo
	for row, rowPattern := range teamLogo.Pattern {
		for col, char := range rowPattern {
			x := startX + col
			y := startY + row

			// Skip empty characters (spaces)
			if char == ' ' {
				continue
			}

			// Create colored cell
			cell := r.colorRenderer.ConvertPixelToCell(teamColor)
			cell.Char = char

			cells = append(cells, PositionedCell{
				X:    x,
				Y:    y,
				Cell: cell,
			})
		}
	}

	return cells, nil
}

// renderAbbreviationLogo renders team abbreviation with team colors
func (r *LogoRenderer) renderAbbreviationLogo(teamCode string, startX, startY int) ([]PositionedCell, error) {
	// Get team colors
	colorScheme, err := logos.GetTeamColors(teamCode)
	if err != nil {
		return nil, fmt.Errorf("no color scheme found for team %s: %w", teamCode, err)
	}

	// Determine color capability and get appropriate color
	var teamColor color.RGBA
	if r.capabilities.Supports24BitColor {
		teamColor = colorScheme.Primary
	} else if r.capabilities.SupportsColor {
		teamColor = colorScheme.Primary
	} else {
		// For monochrome, use white for visibility
		teamColor = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}

	var cells []PositionedCell

	// Render each character of team abbreviation
	for i, char := range teamCode {
		x := startX + i
		y := startY

		// Create colored cell with team color
		cell := r.colorRenderer.ConvertPixelToCell(teamColor)
		cell.Char = char

		cells = append(cells, PositionedCell{
			X:    x,
			Y:    y,
			Cell: cell,
		})
	}

	return cells, nil
}

// GetLogoDimensions returns the dimensions of a rendered logo
func (r *LogoRenderer) GetLogoDimensions(teamCode string) (width, height int, err error) {
	switch r.logoConfig.Mode {
	case logos.LogoASCII:
		// ASCII logos are 8x12 pixels
		return 12, 8, nil
	case logos.LogoAbbrev:
		// Abbreviations are typically 3 characters wide, 1 row high
		return len(teamCode), 1, nil
	case logos.LogoDisabled:
		return 0, 0, nil
	default:
		return 0, 0, fmt.Errorf("unsupported logo mode: %v", r.logoConfig.Mode)
	}
}

// RenderLogoPreview renders a preview of all supported team logos
func (r *LogoRenderer) RenderLogoPreview() (string, error) {
	supportedTeams := logos.GetSupportedTeams()
	if len(supportedTeams) == 0 {
		return "No team logos available", nil
	}

	var preview strings.Builder
	preview.WriteString(fmt.Sprintf("Team Logo Preview (Mode: %s)\n", r.logoConfig.Mode))
	preview.WriteString(strings.Repeat("=", 50) + "\n")

	for _, teamCode := range supportedTeams {
		preview.WriteString(fmt.Sprintf("\nTeam: %s\n", teamCode))

		switch r.logoConfig.Mode {
		case logos.LogoASCII:
			cells, err := r.renderASCIILogo(teamCode, 0, 0)
			if err != nil {
				preview.WriteString(fmt.Sprintf("Error rendering logo: %v\n", err))
				continue
			}

			// Convert cells to visual representation
			logoGrid := make([][]string, 8)
			for i := range logoGrid {
				logoGrid[i] = make([]string, 12)
				for j := range logoGrid[i] {
					logoGrid[i][j] = " "
				}
			}

			for _, cell := range cells {
				if cell.Y < 8 && cell.X < 12 && cell.Y >= 0 && cell.X >= 0 {
					logoGrid[cell.Y][cell.X] = r.colorRenderer.RenderCell(cell.Cell)
				}
			}

			for _, row := range logoGrid {
				preview.WriteString(strings.Join(row, "") + "\033[0m\n")
			}

		case logos.LogoAbbrev:
			cells, err := r.renderAbbreviationLogo(teamCode, 0, 0)
			if err != nil {
				preview.WriteString(fmt.Sprintf("Error rendering abbreviation: %v\n", err))
				continue
			}

			for _, cell := range cells {
				preview.WriteString(r.colorRenderer.RenderCell(cell.Cell))
			}
			preview.WriteString("\033[0m\n")
		}
	}

	return preview.String(), nil
}

// ValidateLogoConfig validates logo configuration settings
func (r *LogoRenderer) ValidateLogoConfig() error {
	return r.logoConfig.Validate()
}

// UpdateLogoConfig updates the logo configuration
func (r *LogoRenderer) UpdateLogoConfig(newConfig logos.LogoConfig) error {
	if err := newConfig.Validate(); err != nil {
		return err
	}
	r.logoConfig = newConfig
	return nil
}

// GetLogoConfig returns the current logo configuration
func (r *LogoRenderer) GetLogoConfig() logos.LogoConfig {
	return r.logoConfig
}
