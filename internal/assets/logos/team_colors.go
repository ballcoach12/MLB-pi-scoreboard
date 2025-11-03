package logos

import "image/color"

// MLB team color definitions based on official team colors
var TeamColors = map[string]TeamColorScheme{
	"NYY": { // New York Yankees
		TeamID:     "NYY",
		Primary:    color.RGBA{R: 19, G: 39, B: 79, A: 255},    // Navy Blue
		Secondary:  color.RGBA{R: 196, G: 206, B: 211, A: 255}, // Gray
		Color256:   [2]uint8{17, 250},                          // Dark Blue, Light Gray
		Color16:    [2]uint8{4, 7},                             // Blue, White
		Monochrome: [2]rune{'█', '▓'},                          // Solid, Medium
	},
	"BOS": { // Boston Red Sox
		TeamID:     "BOS",
		Primary:    color.RGBA{R: 189, G: 48, B: 57, A: 255}, // Red
		Secondary:  color.RGBA{R: 12, G: 35, B: 64, A: 255},  // Navy Blue
		Color256:   [2]uint8{160, 17},                        // Red, Dark Blue
		Color16:    [2]uint8{1, 4},                           // Red, Blue
		Monochrome: [2]rune{'█', '▒'},                        // Solid, Light
	},
	"LAD": { // Los Angeles Dodgers
		TeamID:     "LAD",
		Primary:    color.RGBA{R: 0, G: 90, B: 156, A: 255},    // Dodger Blue
		Secondary:  color.RGBA{R: 239, G: 239, B: 239, A: 255}, // White
		Color256:   [2]uint8{25, 15},                           // Blue, White
		Color16:    [2]uint8{4, 7},                             // Blue, White
		Monochrome: [2]rune{'█', '░'},                          // Solid, Lightest
	},
	"SF": { // San Francisco Giants
		TeamID:     "SF",
		Primary:    color.RGBA{R: 253, G: 90, B: 30, A: 255}, // Orange
		Secondary:  color.RGBA{R: 39, G: 37, B: 31, A: 255},  // Black
		Color256:   [2]uint8{202, 0},                         // Orange, Black
		Color16:    [2]uint8{3, 0},                           // Yellow/Orange, Black
		Monochrome: [2]rune{'▓', '█'},                        // Medium, Solid
	},
	"CHC": { // Chicago Cubs
		TeamID:     "CHC",
		Primary:    color.RGBA{R: 14, G: 51, B: 134, A: 255}, // Cubs Blue
		Secondary:  color.RGBA{R: 204, G: 52, B: 51, A: 255}, // Red
		Color256:   [2]uint8{18, 160},                        // Blue, Red
		Color16:    [2]uint8{4, 1},                           // Blue, Red
		Monochrome: [2]rune{'█', '▓'},                        // Solid, Medium
	},
}

// TeamColorScheme represents color information for a team across different display modes
type TeamColorScheme struct {
	TeamID     string     `json:"team_id"`
	Primary    color.RGBA `json:"primary"`    // True color primary
	Secondary  color.RGBA `json:"secondary"`  // True color secondary
	Color256   [2]uint8   `json:"color_256"`  // 256-color palette indices
	Color16    [2]uint8   `json:"color_16"`   // 16-color ANSI codes
	Monochrome [2]rune    `json:"monochrome"` // Characters for monochrome display
}

// GetTeamColors retrieves color scheme for a team
func GetTeamColors(teamID string) (TeamColorScheme, error) {
	if colors, exists := TeamColors[teamID]; exists {
		return colors, nil
	}
	return TeamColorScheme{}, ErrTeamNotFound
}

// GetAllTeamColors returns all available team color schemes
func GetAllTeamColors() map[string]TeamColorScheme {
	return TeamColors
}

// ColorSupport represents different levels of color capability
type ColorSupport int

const (
	Monochrome ColorSupport = iota // No color support
	Color16                        // Basic 16 ANSI colors
	Color256                       // Extended 256-color palette
	TrueColor                      // Full 24-bit RGB color
)

// GetColorForCapability returns appropriate color for the given capability level
func (tcs TeamColorScheme) GetColorForCapability(capability ColorSupport, primary bool) interface{} {
	switch capability {
	case TrueColor:
		if primary {
			return tcs.Primary
		}
		return tcs.Secondary
	case Color256:
		if primary {
			return tcs.Color256[0]
		}
		return tcs.Color256[1]
	case Color16:
		if primary {
			return tcs.Color16[0]
		}
		return tcs.Color16[1]
	case Monochrome:
		if primary {
			return tcs.Monochrome[0]
		}
		return tcs.Monochrome[1]
	default:
		if primary {
			return tcs.Monochrome[0]
		}
		return tcs.Monochrome[1]
	}
}
