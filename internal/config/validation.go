package config

import (
	"fmt"
	"regexp"
	"strings"
)

// ValidationError represents a configuration validation error
type ValidationError struct {
	Field   string      `json:"field"`
	Value   interface{} `json:"value"`
	Rule    string      `json:"rule"`
	Message string      `json:"message"`
}

// ValidationResult represents the result of configuration validation
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors,omitempty"`
}

// Validate validates the entire configuration
func (c *DisplayConfig) Validate() ValidationResult {
	var errors []ValidationError

	// Validate team preferences
	errors = append(errors, c.Teams.validate()...)

	// Validate display preferences
	errors = append(errors, c.Display.validate()...)

	// Validate rotation preferences
	errors = append(errors, c.Rotation.validate()...)

	// Validate weather preferences
	errors = append(errors, c.Weather.validate()...)

	// Validate news preferences
	errors = append(errors, c.News.validate()...)

	// Validate hardware configuration
	errors = append(errors, c.Hardware.validate()...)

	return ValidationResult{
		Valid:  len(errors) == 0,
		Errors: errors,
	}
}

func (t *TeamPrefs) validate() []ValidationError {
	var errors []ValidationError

	// Validate preferred teams count
	if len(t.Preferred) > 10 {
		errors = append(errors, ValidationError{
			Field:   "teams.preferred",
			Value:   len(t.Preferred),
			Rule:    "max_length",
			Message: "Maximum 10 preferred teams allowed",
		})
	}

	// Validate team names are not empty
	for i, team := range t.Preferred {
		if strings.TrimSpace(team) == "" {
			errors = append(errors, ValidationError{
				Field:   fmt.Sprintf("teams.preferred[%d]", i),
				Value:   team,
				Rule:    "not_empty",
				Message: "Team name cannot be empty",
			})
		}
	}

	// Validate priority multiplier
	if t.Priority < 1 || t.Priority > 10 {
		errors = append(errors, ValidationError{
			Field:   "teams.priority",
			Value:   t.Priority,
			Rule:    "range",
			Message: "Priority must be between 1 and 10",
		})
	}

	return errors
}

func (d *DisplayPrefs) validate() []ValidationError {
	var errors []ValidationError

	// Validate brightness
	if d.Brightness < 1 || d.Brightness > 100 {
		errors = append(errors, ValidationError{
			Field:   "display.brightness",
			Value:   d.Brightness,
			Rule:    "range",
			Message: "Brightness must be between 1 and 100",
		})
	}

	// Validate scroll speed
	if d.ScrollSpeed < 1 || d.ScrollSpeed > 7 {
		errors = append(errors, ValidationError{
			Field:   "display.scroll_speed",
			Value:   d.ScrollSpeed,
			Rule:    "range",
			Message: "Scroll speed must be between 1 and 7",
		})
	}

	// Validate time format
	if d.TimeFormat != "12h" && d.TimeFormat != "24h" {
		errors = append(errors, ValidationError{
			Field:   "display.time_format",
			Value:   d.TimeFormat,
			Rule:    "enum",
			Message: "Time format must be '12h' or '24h'",
		})
	}

	// Validate color scheme
	errors = append(errors, d.Colors.validate()...)

	return errors
}

func (c *ColorScheme) validate() []ValidationError {
	var errors []ValidationError
	hexPattern := regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

	colorFields := map[string]string{
		"display.colors.primary":    c.Primary,
		"display.colors.secondary":  c.Secondary,
		"display.colors.text":       c.Text,
		"display.colors.background": c.Background,
	}

	for field, value := range colorFields {
		if !hexPattern.MatchString(value) {
			errors = append(errors, ValidationError{
				Field:   field,
				Value:   value,
				Rule:    "hex_color",
				Message: "Color must be a valid hex color code (#RRGGBB)",
			})
		}
	}

	return errors
}

func (r *RotationPrefs) validate() []ValidationError {
	var errors []ValidationError

	// Validate rotation rates (minimum 2 seconds, maximum 300 seconds)
	rates := map[string]float64{
		"rotation.live_rate":    r.LiveRate,
		"rotation.pregame_rate": r.PregameRate,
		"rotation.final_rate":   r.FinalRate,
	}

	for field, rate := range rates {
		if r.Enabled && (rate < 2.0 || rate > 300.0) {
			errors = append(errors, ValidationError{
				Field:   field,
				Value:   rate,
				Rule:    "range",
				Message: "Rotation rate must be between 2 and 300 seconds",
			})
		}
	}

	return errors
}

func (w *WeatherPrefs) validate() []ValidationError {
	var errors []ValidationError

	// Validate API key is not empty if weather is used
	if w.ShowPregame && strings.TrimSpace(w.APIKey) == "" {
		errors = append(errors, ValidationError{
			Field:   "weather.api_key",
			Value:   w.APIKey,
			Rule:    "required",
			Message: "Weather API key is required when weather display is enabled",
		})
	}

	// Validate units
	if w.Units != "imperial" && w.Units != "metric" {
		errors = append(errors, ValidationError{
			Field:   "weather.units",
			Value:   w.Units,
			Rule:    "enum",
			Message: "Weather units must be 'imperial' or 'metric'",
		})
	}

	// Validate location format (basic check)
	if w.ShowPregame && strings.TrimSpace(w.Location) == "" {
		errors = append(errors, ValidationError{
			Field:   "weather.location",
			Value:   w.Location,
			Rule:    "required",
			Message: "Weather location is required when weather display is enabled",
		})
	}

	return errors
}

func (n *NewsPrefs) validate() []ValidationError {
	var errors []ValidationError

	// Validate news sources are valid URLs
	urlPattern := regexp.MustCompile(`^https?://`)
	for i, source := range n.Sources {
		if !urlPattern.MatchString(source) {
			errors = append(errors, ValidationError{
				Field:   fmt.Sprintf("news.sources[%d]", i),
				Value:   source,
				Rule:    "url_format",
				Message: "News source must be a valid HTTP/HTTPS URL",
			})
		}
	}

	return errors
}

func (h *HardwareConfig) validate() []ValidationError {
	var errors []ValidationError

	// Validate supported matrix dimensions
	supportedSizes := map[int][]int{
		32:  {32},
		64:  {32, 64},
		128: {32, 64},
	}

	validSize := false
	if heights, exists := supportedSizes[h.MatrixWidth]; exists {
		for _, height := range heights {
			if h.MatrixHeight == height {
				validSize = true
				break
			}
		}
	}

	if !validSize {
		errors = append(errors, ValidationError{
			Field:   "hardware.matrix_size",
			Value:   fmt.Sprintf("%dx%d", h.MatrixWidth, h.MatrixHeight),
			Rule:    "supported_size",
			Message: "Unsupported matrix size. Supported sizes: 32x32, 64x32, 64x64, 128x32, 128x64",
		})
	}

	// Validate chains count
	if h.Chains < 1 || h.Chains > 8 {
		errors = append(errors, ValidationError{
			Field:   "hardware.chains",
			Value:   h.Chains,
			Rule:    "range",
			Message: "Chain count must be between 1 and 8",
		})
	}

	// Validate PWM bits
	if h.PWMBits < 1 || h.PWMBits > 11 {
		errors = append(errors, ValidationError{
			Field:   "hardware.pwm_bits",
			Value:   h.PWMBits,
			Rule:    "range",
			Message: "PWM bits must be between 1 and 11",
		})
	}

	// Validate GPIO mapping
	validMappings := []string{"regular", "adafruit-hat", "adafruit-hat-pwm", "compute-module"}
	validMapping := false
	for _, mapping := range validMappings {
		if h.GPIOMapping == mapping {
			validMapping = true
			break
		}
	}

	if !validMapping {
		errors = append(errors, ValidationError{
			Field:   "hardware.gpio_mapping",
			Value:   h.GPIOMapping,
			Rule:    "enum",
			Message: "GPIO mapping must be one of: regular, adafruit-hat, adafruit-hat-pwm, compute-module",
		})
	}

	return errors
}
