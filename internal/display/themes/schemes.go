package themes

import "image/color"

// ColorScheme represents a complete color theme for the display
type ColorScheme struct {
	Name          string                       `json:"name"`
	Description   string                       `json:"description"`
	Version       string                       `json:"version"`
	Author        string                       `json:"author,omitempty"`
	Interface     InterfaceColors              `json:"interface"`
	GameStatus    GameStatusColors             `json:"game_status"`
	Inning        InningColors                 `json:"inning"`
	TeamOverrides map[string]TeamColorOverride `json:"team_overrides,omitempty"`
}

// InterfaceColors defines colors for UI elements
type InterfaceColors struct {
	Background color.RGBA `json:"background"` // Main background color
	Text       color.RGBA `json:"text"`       // Primary text color
	Border     color.RGBA `json:"border"`     // Border and separator color
	Highlight  color.RGBA `json:"highlight"`  // Highlight and selection color
	Warning    color.RGBA `json:"warning"`    // Warning message color
	Error      color.RGBA `json:"error"`      // Error message color
	Success    color.RGBA `json:"success"`    // Success message color
	Info       color.RGBA `json:"info"`       // Informational color
	Muted      color.RGBA `json:"muted"`      // Muted/secondary text color
}

// GameStatusColors defines colors for different game states
type GameStatusColors struct {
	Live      color.RGBA `json:"live"`      // Live game indicator
	Final     color.RGBA `json:"final"`     // Completed game
	Preview   color.RGBA `json:"preview"`   // Scheduled/upcoming game
	Postponed color.RGBA `json:"postponed"` // Postponed game
	Cancelled color.RGBA `json:"cancelled"` // Cancelled game
	Suspended color.RGBA `json:"suspended"` // Temporarily suspended game
	Delayed   color.RGBA `json:"delayed"`   // Weather/other delay
	Warmup    color.RGBA `json:"warmup"`    // Pre-game warmup
}

// InningColors defines colors for inning display
type InningColors struct {
	CurrentTop    color.RGBA `json:"current_top"`    // Top of current inning
	CurrentBottom color.RGBA `json:"current_bottom"` // Bottom of current inning
	Completed     color.RGBA `json:"completed"`      // Completed innings
	Future        color.RGBA `json:"future"`         // Future innings
	Extra         color.RGBA `json:"extra"`          // Extra innings (10+)
}

// TeamColorOverride allows customization of specific team colors
type TeamColorOverride struct {
	TeamID    string      `json:"team_id"`
	Primary   *color.RGBA `json:"primary,omitempty"`   // Override primary team color
	Secondary *color.RGBA `json:"secondary,omitempty"` // Override secondary team color
	Enabled   bool        `json:"enabled"`             // Whether override is active
}

// ElementColors defines colors for specific display elements
type ElementColors struct {
	Score      color.RGBA `json:"score"`      // Score numbers
	TeamName   color.RGBA `json:"team_name"`  // Team abbreviations
	Inning     color.RGBA `json:"inning"`     // Inning indicator
	Time       color.RGBA `json:"time"`       // Time display
	Weather    color.RGBA `json:"weather"`    // Weather information
	News       color.RGBA `json:"news"`       // News ticker
	Standings  color.RGBA `json:"standings"`  // Division standings
	Statistics color.RGBA `json:"statistics"` // Player/game statistics
}

// ThemeMetadata contains theme information and compatibility
type ThemeMetadata struct {
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Version       string   `json:"version"`
	Author        string   `json:"author"`
	Created       string   `json:"created"`
	Modified      string   `json:"modified"`
	Tags          []string `json:"tags,omitempty"`
	Compatibility struct {
		MinVersion string `json:"min_version"`
		MaxVersion string `json:"max_version,omitempty"`
	} `json:"compatibility"`
}

// NewDefaultColorScheme creates the default color scheme
func NewDefaultColorScheme() *ColorScheme {
	return &ColorScheme{
		Name:        "default",
		Description: "Default MLB scoreboard color scheme",
		Version:     "1.0.0",
		Interface: InterfaceColors{
			Background: color.RGBA{0, 0, 0, 255},       // Black
			Text:       color.RGBA{255, 255, 255, 255}, // White
			Border:     color.RGBA{128, 128, 128, 255}, // Gray
			Highlight:  color.RGBA{0, 255, 0, 255},     // Green
			Warning:    color.RGBA{255, 255, 0, 255},   // Yellow
			Error:      color.RGBA{255, 0, 0, 255},     // Red
			Success:    color.RGBA{0, 255, 0, 255},     // Green
			Info:       color.RGBA{0, 255, 255, 255},   // Cyan
			Muted:      color.RGBA{128, 128, 128, 255}, // Gray
		},
		GameStatus: GameStatusColors{
			Live:      color.RGBA{0, 255, 0, 255},     // Green
			Final:     color.RGBA{255, 255, 0, 255},   // Yellow
			Preview:   color.RGBA{0, 255, 255, 255},   // Cyan
			Postponed: color.RGBA{255, 0, 0, 255},     // Red
			Cancelled: color.RGBA{255, 0, 0, 255},     // Red
			Suspended: color.RGBA{255, 165, 0, 255},   // Orange
			Delayed:   color.RGBA{255, 165, 0, 255},   // Orange
			Warmup:    color.RGBA{128, 128, 128, 255}, // Gray
		},
		Inning: InningColors{
			CurrentTop:    color.RGBA{255, 255, 0, 255},   // Yellow
			CurrentBottom: color.RGBA{0, 255, 255, 255},   // Cyan
			Completed:     color.RGBA{128, 128, 128, 255}, // Gray
			Future:        color.RGBA{64, 64, 64, 255},    // Dark gray
			Extra:         color.RGBA{255, 0, 255, 255},   // Magenta
		},
		TeamOverrides: make(map[string]TeamColorOverride),
	}
}

// NewClassicColorScheme creates a classic baseball scoreboard theme
func NewClassicColorScheme() *ColorScheme {
	return &ColorScheme{
		Name:        "classic",
		Description: "Classic green and yellow baseball scoreboard",
		Version:     "1.0.0",
		Interface: InterfaceColors{
			Background: color.RGBA{0, 64, 0, 255},      // Dark green
			Text:       color.RGBA{255, 255, 0, 255},   // Yellow
			Border:     color.RGBA{255, 255, 255, 255}, // White
			Highlight:  color.RGBA{0, 255, 0, 255},     // Bright green
			Warning:    color.RGBA{255, 165, 0, 255},   // Orange
			Error:      color.RGBA{255, 0, 0, 255},     // Red
			Success:    color.RGBA{0, 255, 0, 255},     // Green
			Info:       color.RGBA{255, 255, 0, 255},   // Yellow
			Muted:      color.RGBA{128, 128, 0, 255},   // Olive
		},
		GameStatus: GameStatusColors{
			Live:      color.RGBA{0, 255, 0, 255},     // Green
			Final:     color.RGBA{255, 255, 0, 255},   // Yellow
			Preview:   color.RGBA{255, 255, 255, 255}, // White
			Postponed: color.RGBA{255, 0, 0, 255},     // Red
			Cancelled: color.RGBA{255, 0, 0, 255},     // Red
			Suspended: color.RGBA{255, 165, 0, 255},   // Orange
			Delayed:   color.RGBA{255, 165, 0, 255},   // Orange
			Warmup:    color.RGBA{128, 128, 0, 255},   // Olive
		},
		Inning: InningColors{
			CurrentTop:    color.RGBA{255, 255, 0, 255},   // Yellow
			CurrentBottom: color.RGBA{0, 255, 0, 255},     // Green
			Completed:     color.RGBA{128, 128, 0, 255},   // Olive
			Future:        color.RGBA{64, 64, 0, 255},     // Dark olive
			Extra:         color.RGBA{255, 255, 255, 255}, // White
		},
		TeamOverrides: make(map[string]TeamColorOverride),
	}
}

// NewHighContrastColorScheme creates a high contrast accessibility theme
func NewHighContrastColorScheme() *ColorScheme {
	return &ColorScheme{
		Name:        "high-contrast",
		Description: "High contrast theme for accessibility",
		Version:     "1.0.0",
		Interface: InterfaceColors{
			Background: color.RGBA{0, 0, 0, 255},       // Black
			Text:       color.RGBA{255, 255, 255, 255}, // White
			Border:     color.RGBA{255, 255, 255, 255}, // White
			Highlight:  color.RGBA{255, 255, 0, 255},   // Yellow
			Warning:    color.RGBA{255, 255, 0, 255},   // Yellow
			Error:      color.RGBA{255, 255, 255, 255}, // White
			Success:    color.RGBA{255, 255, 255, 255}, // White
			Info:       color.RGBA{255, 255, 255, 255}, // White
			Muted:      color.RGBA{192, 192, 192, 255}, // Light gray
		},
		GameStatus: GameStatusColors{
			Live:      color.RGBA{255, 255, 255, 255}, // White
			Final:     color.RGBA{255, 255, 255, 255}, // White
			Preview:   color.RGBA{255, 255, 255, 255}, // White
			Postponed: color.RGBA{255, 255, 255, 255}, // White
			Cancelled: color.RGBA{255, 255, 255, 255}, // White
			Suspended: color.RGBA{255, 255, 255, 255}, // White
			Delayed:   color.RGBA{255, 255, 255, 255}, // White
			Warmup:    color.RGBA{255, 255, 255, 255}, // White
		},
		Inning: InningColors{
			CurrentTop:    color.RGBA{255, 255, 255, 255}, // White
			CurrentBottom: color.RGBA{255, 255, 255, 255}, // White
			Completed:     color.RGBA{128, 128, 128, 255}, // Gray
			Future:        color.RGBA{64, 64, 64, 255},    // Dark gray
			Extra:         color.RGBA{255, 255, 255, 255}, // White
		},
		TeamOverrides: make(map[string]TeamColorOverride),
	}
}

// ValidateColorScheme validates that a color scheme has all required fields
func ValidateColorScheme(scheme *ColorScheme) []string {
	var errors []string

	if scheme == nil {
		return []string{"color scheme cannot be nil"}
	}

	if scheme.Name == "" {
		errors = append(errors, "name is required")
	}

	// Check for zero-value colors that might indicate missing configuration
	if isZeroColor(scheme.Interface.Text) {
		errors = append(errors, "interface text color is not set")
	}

	if isZeroColor(scheme.GameStatus.Live) {
		errors = append(errors, "live game status color is not set")
	}

	return errors
}

// isZeroColor checks if a color is the zero value (transparent black)
func isZeroColor(c color.RGBA) bool {
	return c.R == 0 && c.G == 0 && c.B == 0 && c.A == 0
}

// CloneColorScheme creates a deep copy of a color scheme
func CloneColorScheme(original *ColorScheme) *ColorScheme {
	if original == nil {
		return nil
	}

	clone := &ColorScheme{
		Name:        original.Name,
		Description: original.Description,
		Version:     original.Version,
		Author:      original.Author,
		Interface:   original.Interface,
		GameStatus:  original.GameStatus,
		Inning:      original.Inning,
	}

	// Deep copy team overrides
	clone.TeamOverrides = make(map[string]TeamColorOverride)
	for teamID, override := range original.TeamOverrides {
		newOverride := TeamColorOverride{
			TeamID:  override.TeamID,
			Enabled: override.Enabled,
		}
		if override.Primary != nil {
			primary := *override.Primary
			newOverride.Primary = &primary
		}
		if override.Secondary != nil {
			secondary := *override.Secondary
			newOverride.Secondary = &secondary
		}
		clone.TeamOverrides[teamID] = newOverride
	}

	return clone
}

// MergeColorSchemes merges two color schemes, with the second taking precedence
func MergeColorSchemes(base, overlay *ColorScheme) *ColorScheme {
	if base == nil {
		return CloneColorScheme(overlay)
	}
	if overlay == nil {
		return CloneColorScheme(base)
	}

	result := CloneColorScheme(base)

	// Merge basic info
	if overlay.Name != "" {
		result.Name = overlay.Name
	}
	if overlay.Description != "" {
		result.Description = overlay.Description
	}
	if overlay.Version != "" {
		result.Version = overlay.Version
	}
	if overlay.Author != "" {
		result.Author = overlay.Author
	}

	// Merge colors (overlay non-zero values)
	if !isZeroColor(overlay.Interface.Background) {
		result.Interface.Background = overlay.Interface.Background
	}
	if !isZeroColor(overlay.Interface.Text) {
		result.Interface.Text = overlay.Interface.Text
	}
	if !isZeroColor(overlay.Interface.Border) {
		result.Interface.Border = overlay.Interface.Border
	}
	if !isZeroColor(overlay.Interface.Highlight) {
		result.Interface.Highlight = overlay.Interface.Highlight
	}
	if !isZeroColor(overlay.Interface.Warning) {
		result.Interface.Warning = overlay.Interface.Warning
	}
	if !isZeroColor(overlay.Interface.Error) {
		result.Interface.Error = overlay.Interface.Error
	}

	// Merge team overrides
	for teamID, override := range overlay.TeamOverrides {
		result.TeamOverrides[teamID] = override
	}

	return result
}
