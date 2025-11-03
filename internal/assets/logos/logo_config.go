package logos

import (
	"errors"
	"image/color"
)

// LogoDisplayMode represents different ways to display team logos
type LogoDisplayMode int

const (
	LogoASCII    LogoDisplayMode = iota // ASCII art patterns with team colors (default)
	LogoAbbrev                          // Team abbreviations with color coding
	LogoDisabled                        // No logos, show team names only
)

// String returns the string representation of LogoDisplayMode
func (ldm LogoDisplayMode) String() string {
	switch ldm {
	case LogoASCII:
		return "ascii"
	case LogoAbbrev:
		return "abbrev"
	case LogoDisabled:
		return "disabled"
	default:
		return "unknown"
	}
}

// ParseLogoDisplayMode parses a string into LogoDisplayMode
func ParseLogoDisplayMode(mode string) (LogoDisplayMode, error) {
	switch mode {
	case "ascii":
		return LogoASCII, nil
	case "abbrev":
		return LogoAbbrev, nil
	case "disabled":
		return LogoDisabled, nil
	default:
		return LogoASCII, errors.New("invalid logo display mode: " + mode)
	}
}

// TeamLogo represents a team's visual logo information
type TeamLogo struct {
	TeamID         string      `json:"team_id"`         // Official MLB team ID (e.g., "NYY", "BOS")
	Name           string      `json:"name"`            // Full team name
	Pattern        [8][12]rune `json:"pattern"`         // 8x12 ASCII art pattern
	PrimaryColor   color.RGBA  `json:"primary_color"`   // Team primary color
	SecondaryColor color.RGBA  `json:"secondary_color"` // Team secondary/accent color
	Abbreviation   string      `json:"abbreviation"`    // Short abbreviation for abbrev mode
}

// LogoConfig represents user configuration for logo display
type LogoConfig struct {
	Mode      LogoDisplayMode `json:"mode"`       // How logos should be displayed
	MaxWidth  int             `json:"max_width"`  // Maximum logo width in characters
	MaxHeight int             `json:"max_height"` // Maximum logo height in characters
	UseColor  bool            `json:"use_color"`  // Enable team colors in logo display
	ForceMode bool            `json:"force_mode"` // Override automatic capability detection
}

// DefaultLogoConfig returns the default logo configuration
func DefaultLogoConfig() LogoConfig {
	return LogoConfig{
		Mode:      LogoASCII,
		MaxWidth:  12,
		MaxHeight: 8,
		UseColor:  true,
		ForceMode: false,
	}
}

// Validate checks if the LogoConfig has valid values
func (lc LogoConfig) Validate() error {
	if lc.MaxWidth < 1 || lc.MaxWidth > 20 {
		return errors.New("logo max_width must be between 1 and 20")
	}
	if lc.MaxHeight < 1 || lc.MaxHeight > 10 {
		return errors.New("logo max_height must be between 1 and 10")
	}
	return nil
}

// Dimensions represents width and height
type Dimensions struct {
	Width  int
	Height int
}

// GetLogoDimensions returns the dimensions for a given logo mode
func (lc LogoConfig) GetLogoDimensions(mode LogoDisplayMode) Dimensions {
	switch mode {
	case LogoASCII:
		return Dimensions{
			Width:  min(lc.MaxWidth, 12), // ASCII patterns are up to 12 wide
			Height: min(lc.MaxHeight, 8), // ASCII patterns are up to 8 tall
		}
	case LogoAbbrev:
		return Dimensions{
			Width:  min(lc.MaxWidth, 5), // Abbreviations typically 2-4 chars + brackets
			Height: 1,                   // Single line
		}
	default:
		return Dimensions{Width: 0, Height: 0}
	}
}

// Common errors
var (
	ErrTeamNotFound    = errors.New("team ID not found")
	ErrInvalidLogoMode = errors.New("invalid logo display mode")
	ErrLogoTooLarge    = errors.New("logo exceeds display dimensions")
	ErrPatternInvalid  = errors.New("logo pattern contains invalid characters")
)

// min returns the smaller of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
