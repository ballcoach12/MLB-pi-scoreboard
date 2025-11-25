package config

import (
	"encoding/json"
	"fmt"
	"time"

	"mlb-led-scoreboard/internal/config"
)

// ConfigurationSet represents the complete configuration exposed via web API
type ConfigurationSet struct {
	ID        string                `json:"id"`         // Always "active"
	Version   int                   `json:"version"`    // Increments on each update
	UpdatedAt time.Time             `json:"updated_at"` // Last update timestamp
	UpdatedBy string                `json:"updated_by"` // User who made the update
	Config    *config.DisplayConfig `json:"config"`     // The actual configuration
}

// ValidationError represents a configuration validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationResult holds the results of configuration validation
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors,omitempty"`
}

// NewConfigurationSet creates a new configuration set from DisplayConfig
func NewConfigurationSet(cfg *config.DisplayConfig) *ConfigurationSet {
	return &ConfigurationSet{
		ID:        "active",
		Version:   1,
		UpdatedAt: time.Now(),
		UpdatedBy: "system",
		Config:    cfg,
	}
}

// Validate performs comprehensive validation of the configuration
func (cs *ConfigurationSet) Validate() *ValidationResult {
	result := &ValidationResult{
		Valid:  true,
		Errors: []ValidationError{},
	}

	if cs.Config == nil {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "config",
			Message: "configuration cannot be null",
		})
		return result
	}

	// Validate display preferences
	if cs.Config.Display.Brightness < 1 || cs.Config.Display.Brightness > 100 {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "display.brightness",
			Message: "brightness must be between 1 and 100",
		})
	}

	if cs.Config.Display.ScrollSpeed < 1 || cs.Config.Display.ScrollSpeed > 7 {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "display.scroll_speed",
			Message: "scroll_speed must be between 1 and 7",
		})
	}

	if cs.Config.Display.TimeFormat != "12h" && cs.Config.Display.TimeFormat != "24h" {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "display.time_format",
			Message: "time_format must be '12h' or '24h'",
		})
	}

	// Validate hardware configuration
	validMatrixSizes := map[string]bool{
		"32x32": true,
		"64x32": true,
		"64x64": true,
	}
	matrixSize := fmt.Sprintf("%dx%d", cs.Config.Hardware.MatrixWidth, cs.Config.Hardware.MatrixHeight)
	if !validMatrixSizes[matrixSize] {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "hardware.matrix_size",
			Message: fmt.Sprintf("matrix size %s is invalid; valid sizes: 32x32, 64x32, 64x64", matrixSize),
		})
	}

	if cs.Config.Hardware.Chains < 1 || cs.Config.Hardware.Chains > 4 {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "hardware.chains",
			Message: "chains must be between 1 and 4",
		})
	}

	if cs.Config.Hardware.PWMBits < 1 || cs.Config.Hardware.PWMBits > 11 {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "hardware.pwm_bits",
			Message: "pwm_bits must be between 1 and 11",
		})
	}

	// Validate rotation preferences
	if cs.Config.Rotation.LiveRate < 1.0 || cs.Config.Rotation.LiveRate > 60.0 {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "rotation.live_rate",
			Message: "live_rate must be between 1.0 and 60.0 seconds",
		})
	}

	if cs.Config.Rotation.PregameRate < 1.0 || cs.Config.Rotation.PregameRate > 60.0 {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "rotation.pregame_rate",
			Message: "pregame_rate must be between 1.0 and 60.0 seconds",
		})
	}

	if cs.Config.Rotation.FinalRate < 1.0 || cs.Config.Rotation.FinalRate > 60.0 {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "rotation.final_rate",
			Message: "final_rate must be between 1.0 and 60.0 seconds",
		})
	}

	// Validate weather preferences
	if cs.Config.Weather.Units != "" && cs.Config.Weather.Units != "imperial" && cs.Config.Weather.Units != "metric" {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "weather.units",
			Message: "units must be 'imperial' or 'metric'",
		})
	}

	return result
}

// ToJSON converts the configuration set to JSON
func (cs *ConfigurationSet) ToJSON() ([]byte, error) {
	return json.MarshalIndent(cs, "", "  ")
}

// FromJSON parses a ConfigurationSet from JSON
func FromJSON(data []byte) (*ConfigurationSet, error) {
	var cs ConfigurationSet
	if err := json.Unmarshal(data, &cs); err != nil {
		return nil, fmt.Errorf("failed to parse configuration: %w", err)
	}
	return &cs, nil
}

// Clone creates a deep copy of the configuration set
func (cs *ConfigurationSet) Clone() *ConfigurationSet {
	// Use JSON marshaling for deep copy
	data, _ := json.Marshal(cs)
	clone, _ := FromJSON(data)
	return clone
}

// IncrementVersion increments the version number and updates timestamp
func (cs *ConfigurationSet) IncrementVersion(updatedBy string) {
	cs.Version++
	cs.UpdatedAt = time.Now()
	cs.UpdatedBy = updatedBy
}

// GetSummary returns a summary of key configuration values
func (cs *ConfigurationSet) GetSummary() map[string]interface{} {
	return map[string]interface{}{
		"id":           cs.ID,
		"version":      cs.Version,
		"updated_at":   cs.UpdatedAt,
		"updated_by":   cs.UpdatedBy,
		"matrix_size":  fmt.Sprintf("%dx%d", cs.Config.Hardware.MatrixWidth, cs.Config.Hardware.MatrixHeight),
		"brightness":   cs.Config.Display.Brightness,
		"scroll_speed": cs.Config.Display.ScrollSpeed,
		"rotation":     cs.Config.Rotation.Enabled,
		"emulation":    cs.Config.Hardware.Emulation,
	}
}
