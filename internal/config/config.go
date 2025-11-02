package config

import (
	"time"
)

// DisplayConfig represents the complete application configuration
type DisplayConfig struct {
	Teams     TeamPrefs      `json:"teams"`
	Display   DisplayPrefs   `json:"display"`
	Rotation  RotationPrefs  `json:"rotation"`
	Weather   WeatherPrefs   `json:"weather"`
	News      NewsPrefs      `json:"news"`
	Hardware  HardwareConfig `json:"hardware"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// TeamPrefs defines team and division preferences
type TeamPrefs struct {
	Preferred []string `json:"preferred"` // Preferred team names
	Divisions []string `json:"divisions"` // Preferred divisions
	Priority  int      `json:"priority"`  // Preferred team priority multiplier
}

// DisplayPrefs defines visual display preferences
type DisplayPrefs struct {
	Brightness  int         `json:"brightness"`   // Display brightness (1-100)
	ScrollSpeed int         `json:"scroll_speed"` // Text scroll speed (1-7)
	Colors      ColorScheme `json:"colors"`       // Color customization
	FullNames   bool        `json:"full_names"`   // Show full vs abbreviated names
	TimeFormat  string      `json:"time_format"`  // "12h" or "24h"
}

// ColorScheme defines color customization options
type ColorScheme struct {
	Primary    string `json:"primary"`    // Primary color hex
	Secondary  string `json:"secondary"`  // Secondary color hex
	Text       string `json:"text"`       // Text color hex
	Background string `json:"background"` // Background color hex
}

// RotationPrefs defines game rotation timing preferences
type RotationPrefs struct {
	Enabled       bool    `json:"enabled"`        // Enable game rotation
	LiveRate      float64 `json:"live_rate"`      // Seconds between live games
	PregameRate   float64 `json:"pregame_rate"`   // Seconds between pregame
	FinalRate     float64 `json:"final_rate"`     // Seconds between final games
	OnlyPreferred bool    `json:"only_preferred"` // Rotate only preferred teams
	OnlyLive      bool    `json:"only_live"`      // Rotate only live games
}

// WeatherPrefs defines weather service configuration
type WeatherPrefs struct {
	APIKey      string `json:"api_key"`      // OpenWeatherMap API key
	Location    string `json:"location"`     // "City,State,Country"
	Units       string `json:"units"`        // "imperial" or "metric"
	ShowPregame bool   `json:"show_pregame"` // Show weather in pregame
}

// NewsPrefs defines news feed configuration
type NewsPrefs struct {
	Enabled    bool     `json:"enabled"`    // Enable news ticker
	Sources    []string `json:"sources"`    // News source URLs
	TeamNews   bool     `json:"team_news"`  // Include team-specific news
	MLBNews    bool     `json:"mlb_news"`   // Include general MLB news
	Countdowns bool     `json:"countdowns"` // Include event countdowns
}

// HardwareConfig defines LED matrix hardware configuration
type HardwareConfig struct {
	MatrixWidth  int    `json:"matrix_width"`  // LED matrix width
	MatrixHeight int    `json:"matrix_height"` // LED matrix height
	Chains       int    `json:"chains"`        // Number of chained panels
	GPIOMapping  string `json:"gpio_mapping"`  // GPIO pin mapping
	PWMBits      int    `json:"pwm_bits"`      // PWM bit depth
	Emulation    bool   `json:"emulation"`     // Software emulation mode
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *DisplayConfig {
	return &DisplayConfig{
		Teams: TeamPrefs{
			Preferred: []string{},
			Divisions: []string{"AL East", "NL East"},
			Priority:  2,
		},
		Display: DisplayPrefs{
			Brightness:  80,
			ScrollSpeed: 3,
			Colors: ColorScheme{
				Primary:    "#FFFFFF",
				Secondary:  "#00FF00",
				Text:       "#FFFFFF",
				Background: "#000000",
			},
			FullNames:  false,
			TimeFormat: "12h",
		},
		Rotation: RotationPrefs{
			Enabled:       true,
			LiveRate:      10.0,
			PregameRate:   30.0,
			FinalRate:     60.0,
			OnlyPreferred: false,
			OnlyLive:      false,
		},
		Weather: WeatherPrefs{
			APIKey:      "",
			Location:    "",
			Units:       "imperial",
			ShowPregame: false, // Disabled by default - requires API key
		},
		News: NewsPrefs{
			Enabled:    true,
			Sources:    []string{"https://www.mlb.com/feeds/news/rss.xml"},
			TeamNews:   true,
			MLBNews:    true,
			Countdowns: true,
		},
		Hardware: HardwareConfig{
			MatrixWidth:  64,
			MatrixHeight: 32,
			Chains:       1,
			GPIOMapping:  "regular",
			PWMBits:      11,
			Emulation:    false,
		},
		UpdatedAt: time.Now(),
	}
}
