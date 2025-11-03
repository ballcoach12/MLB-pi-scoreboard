package renderers

import (
	"image/color"
	"strings"
)

// WeatherIcon represents a weather icon using ASCII/Unicode characters
type WeatherIcon struct {
	Character rune        `json:"character"` // Unicode character for the icon
	Color     color.Color `json:"color"`     // Color for the icon
	Name      string      `json:"name"`      // Icon name
}

// WeatherIcons provides weather icon mappings
var WeatherIcons = map[string]WeatherIcon{
	// Clear/Sunny conditions
	"Clear": {
		Character: '☀',
		Color:     color.RGBA{255, 255, 0, 255}, // Yellow
		Name:      "sunny",
	},
	"Sunny": {
		Character: '☀',
		Color:     color.RGBA{255, 255, 0, 255}, // Yellow
		Name:      "sunny",
	},

	// Cloudy conditions
	"Clouds": {
		Character: '☁',
		Color:     color.RGBA{192, 192, 192, 255}, // Light gray
		Name:      "cloudy",
	},
	"Cloudy": {
		Character: '☁',
		Color:     color.RGBA{192, 192, 192, 255}, // Light gray
		Name:      "cloudy",
	},
	"Overcast": {
		Character: '☁',
		Color:     color.RGBA{128, 128, 128, 255}, // Gray
		Name:      "overcast",
	},
	"Partly Cloudy": {
		Character: '⛅',
		Color:     color.RGBA{255, 255, 255, 255}, // White
		Name:      "partly_cloudy",
	},

	// Rain conditions
	"Rain": {
		Character: '🌧',
		Color:     color.RGBA{0, 100, 255, 255}, // Blue
		Name:      "rain",
	},
	"Drizzle": {
		Character: '🌦',
		Color:     color.RGBA{0, 150, 255, 255}, // Light blue
		Name:      "drizzle",
	},
	"Heavy Rain": {
		Character: '⛈',
		Color:     color.RGBA{0, 0, 255, 255}, // Dark blue
		Name:      "heavy_rain",
	},
	"Light Rain": {
		Character: '🌦',
		Color:     color.RGBA{100, 150, 255, 255}, // Light blue
		Name:      "light_rain",
	},

	// Thunderstorm conditions
	"Thunderstorm": {
		Character: '⛈',
		Color:     color.RGBA{128, 0, 128, 255}, // Purple
		Name:      "thunderstorm",
	},
	"Storm": {
		Character: '⛈',
		Color:     color.RGBA{128, 0, 128, 255}, // Purple
		Name:      "storm",
	},

	// Snow conditions
	"Snow": {
		Character: '❄',
		Color:     color.RGBA{255, 255, 255, 255}, // White
		Name:      "snow",
	},
	"Light Snow": {
		Character: '🌨',
		Color:     color.RGBA{240, 240, 240, 255}, // Light gray
		Name:      "light_snow",
	},
	"Heavy Snow": {
		Character: '❄',
		Color:     color.RGBA{200, 200, 255, 255}, // Light blue-white
		Name:      "heavy_snow",
	},
	"Sleet": {
		Character: '🌨',
		Color:     color.RGBA{180, 180, 200, 255}, // Gray-blue
		Name:      "sleet",
	},

	// Mist/Fog conditions
	"Mist": {
		Character: '🌫',
		Color:     color.RGBA{160, 160, 160, 255}, // Gray
		Name:      "mist",
	},
	"Fog": {
		Character: '🌫',
		Color:     color.RGBA{140, 140, 140, 255}, // Dark gray
		Name:      "fog",
	},
	"Haze": {
		Character: '🌫',
		Color:     color.RGBA{200, 180, 140, 255}, // Brown-gray
		Name:      "haze",
	},

	// Wind conditions
	"Windy": {
		Character: '💨',
		Color:     color.RGBA{200, 200, 200, 255}, // Light gray
		Name:      "windy",
	},

	// Extreme conditions
	"Tornado": {
		Character: '🌪',
		Color:     color.RGBA{128, 0, 0, 255}, // Dark red
		Name:      "tornado",
	},
	"Hurricane": {
		Character: '🌀',
		Color:     color.RGBA{255, 0, 0, 255}, // Red
		Name:      "hurricane",
	},

	// Default/Unknown
	"Unknown": {
		Character: '?',
		Color:     color.RGBA{128, 128, 128, 255}, // Gray
		Name:      "unknown",
	},
}

// ASCII Weather Icons (for terminals that don't support Unicode)
var ASCIIWeatherIcons = map[string]WeatherIcon{
	"Clear": {
		Character: 'O',
		Color:     color.RGBA{255, 255, 0, 255}, // Yellow
		Name:      "sunny",
	},
	"Sunny": {
		Character: 'O',
		Color:     color.RGBA{255, 255, 0, 255}, // Yellow
		Name:      "sunny",
	},
	"Clouds": {
		Character: '#',
		Color:     color.RGBA{192, 192, 192, 255}, // Light gray
		Name:      "cloudy",
	},
	"Cloudy": {
		Character: '#',
		Color:     color.RGBA{192, 192, 192, 255}, // Light gray
		Name:      "cloudy",
	},
	"Rain": {
		Character: '|',
		Color:     color.RGBA{0, 100, 255, 255}, // Blue
		Name:      "rain",
	},
	"Drizzle": {
		Character: ':',
		Color:     color.RGBA{0, 150, 255, 255}, // Light blue
		Name:      "drizzle",
	},
	"Thunderstorm": {
		Character: '^',
		Color:     color.RGBA{128, 0, 128, 255}, // Purple
		Name:      "thunderstorm",
	},
	"Snow": {
		Character: '*',
		Color:     color.RGBA{255, 255, 255, 255}, // White
		Name:      "snow",
	},
	"Mist": {
		Character: '~',
		Color:     color.RGBA{160, 160, 160, 255}, // Gray
		Name:      "mist",
	},
	"Fog": {
		Character: '=',
		Color:     color.RGBA{140, 140, 140, 255}, // Dark gray
		Name:      "fog",
	},
	"Windy": {
		Character: '>',
		Color:     color.RGBA{200, 200, 200, 255}, // Light gray
		Name:      "windy",
	},
	"Unknown": {
		Character: '?',
		Color:     color.RGBA{128, 128, 128, 255}, // Gray
		Name:      "unknown",
	},
}

// GetWeatherIcon returns the appropriate weather icon for a condition
func GetWeatherIcon(condition string, useUnicode bool) WeatherIcon {
	var icons map[string]WeatherIcon

	if useUnicode {
		icons = WeatherIcons
	} else {
		icons = ASCIIWeatherIcons
	}

	// Try exact match first
	if icon, exists := icons[condition]; exists {
		return icon
	}

	// Try case-insensitive partial matches
	conditionLower := strings.ToLower(condition)

	// Check for common patterns
	if strings.Contains(conditionLower, "clear") || strings.Contains(conditionLower, "sunny") {
		return icons["Clear"]
	}
	if strings.Contains(conditionLower, "cloud") {
		return icons["Clouds"]
	}
	if strings.Contains(conditionLower, "rain") {
		if strings.Contains(conditionLower, "heavy") {
			if heavyIcon, exists := icons["Heavy Rain"]; exists {
				return heavyIcon
			}
		} else if strings.Contains(conditionLower, "light") {
			if lightIcon, exists := icons["Light Rain"]; exists {
				return lightIcon
			}
		}
		return icons["Rain"]
	}
	if strings.Contains(conditionLower, "drizzle") {
		return icons["Drizzle"]
	}
	if strings.Contains(conditionLower, "thunder") || strings.Contains(conditionLower, "storm") {
		return icons["Thunderstorm"]
	}
	if strings.Contains(conditionLower, "snow") {
		if strings.Contains(conditionLower, "heavy") {
			if heavyIcon, exists := icons["Heavy Snow"]; exists {
				return heavyIcon
			}
		} else if strings.Contains(conditionLower, "light") {
			if lightIcon, exists := icons["Light Snow"]; exists {
				return lightIcon
			}
		}
		return icons["Snow"]
	}
	if strings.Contains(conditionLower, "sleet") {
		if sleetIcon, exists := icons["Sleet"]; exists {
			return sleetIcon
		}
		return icons["Snow"]
	}
	if strings.Contains(conditionLower, "mist") {
		return icons["Mist"]
	}
	if strings.Contains(conditionLower, "fog") {
		return icons["Fog"]
	}
	if strings.Contains(conditionLower, "haze") {
		if hazeIcon, exists := icons["Haze"]; exists {
			return hazeIcon
		}
		return icons["Mist"]
	}
	if strings.Contains(conditionLower, "wind") {
		return icons["Windy"]
	}

	// Return unknown icon for unrecognized conditions
	return icons["Unknown"]
}

// WeatherIconManager provides icon management functionality
type WeatherIconManager struct {
	useUnicode    bool
	customIcons   map[string]WeatherIcon
	fallbackIcons map[string]WeatherIcon
}

// NewWeatherIconManager creates a new weather icon manager
func NewWeatherIconManager(useUnicode bool) *WeatherIconManager {
	return &WeatherIconManager{
		useUnicode:    useUnicode,
		customIcons:   make(map[string]WeatherIcon),
		fallbackIcons: ASCIIWeatherIcons,
	}
}

// GetIcon returns the appropriate icon for a weather condition
func (wim *WeatherIconManager) GetIcon(condition string) WeatherIcon {
	// Check custom icons first
	if icon, exists := wim.customIcons[condition]; exists {
		return icon
	}

	// Use standard icon mapping
	return GetWeatherIcon(condition, wim.useUnicode)
}

// SetCustomIcon allows setting custom icons for specific conditions
func (wim *WeatherIconManager) SetCustomIcon(condition string, icon WeatherIcon) {
	wim.customIcons[condition] = icon
}

// SetUnicodeSupport enables or disables Unicode icon support
func (wim *WeatherIconManager) SetUnicodeSupport(enabled bool) {
	wim.useUnicode = enabled
}

// GetIconCharacter returns just the character for an icon
func (wim *WeatherIconManager) GetIconCharacter(condition string) rune {
	icon := wim.GetIcon(condition)
	return icon.Character
}

// GetIconColor returns just the color for an icon
func (wim *WeatherIconManager) GetIconColor(condition string) color.Color {
	icon := wim.GetIcon(condition)
	return icon.Color
}

// ListAvailableIcons returns all available weather conditions with icons
func (wim *WeatherIconManager) ListAvailableIcons() map[string]WeatherIcon {
	icons := make(map[string]WeatherIcon)

	// Add standard icons
	var standardIcons map[string]WeatherIcon
	if wim.useUnicode {
		standardIcons = WeatherIcons
	} else {
		standardIcons = ASCIIWeatherIcons
	}

	for condition, icon := range standardIcons {
		icons[condition] = icon
	}

	// Add custom icons (they override standard ones)
	for condition, icon := range wim.customIcons {
		icons[condition] = icon
	}

	return icons
}
