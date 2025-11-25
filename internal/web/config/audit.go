package config

import (
	"encoding/json"
	"fmt"
	"time"

	"mlb-led-scoreboard/internal/logger"
)

// AuditAction represents the type of configuration action
type AuditAction string

const (
	// AuditActionRead indicates a configuration read operation
	AuditActionRead AuditAction = "read"
	// AuditActionUpdate indicates a configuration update operation
	AuditActionUpdate AuditAction = "update"
	// AuditActionValidate indicates a configuration validation operation
	AuditActionValidate AuditAction = "validate"
	// AuditActionPersist indicates a configuration persistence operation
	AuditActionPersist AuditAction = "persist"
)

// AuditEntry represents a single configuration audit log entry
type AuditEntry struct {
	Timestamp   time.Time              `json:"timestamp"`
	Action      AuditAction            `json:"action"`
	User        string                 `json:"user"`
	IPAddress   string                 `json:"ip_address,omitempty"`
	Version     int                    `json:"version"`
	Success     bool                   `json:"success"`
	Error       string                 `json:"error,omitempty"`
	Changes     map[string]interface{} `json:"changes,omitempty"`
	FieldsCount int                    `json:"fields_count,omitempty"`
	RedactLevel RedactionLevel         `json:"redact_level,omitempty"`
}

// AuditLogger handles configuration audit logging
type AuditLogger struct {
	log *logger.Logger
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(log *logger.Logger) *AuditLogger {
	return &AuditLogger{
		log: log.WithComponent("config-audit"),
	}
}

// LogRead logs a configuration read operation
func (al *AuditLogger) LogRead(user, ipAddress string, version int, redactLevel RedactionLevel) {
	entry := &AuditEntry{
		Timestamp:   time.Now(),
		Action:      AuditActionRead,
		User:        user,
		IPAddress:   ipAddress,
		Version:     version,
		Success:     true,
		RedactLevel: redactLevel,
	}
	al.logEntry(entry)
}

// LogUpdate logs a configuration update operation
func (al *AuditLogger) LogUpdate(user, ipAddress string, oldVersion, newVersion int, changes map[string]interface{}, success bool, err error) {
	entry := &AuditEntry{
		Timestamp:   time.Now(),
		Action:      AuditActionUpdate,
		User:        user,
		IPAddress:   ipAddress,
		Version:     newVersion,
		Success:     success,
		Changes:     changes,
		FieldsCount: len(changes),
	}

	if err != nil {
		entry.Error = err.Error()
	}

	al.logEntry(entry)
}

// LogValidation logs a configuration validation operation
func (al *AuditLogger) LogValidation(user string, version int, valid bool, errors []ValidationError) {
	entry := &AuditEntry{
		Timestamp:   time.Now(),
		Action:      AuditActionValidate,
		User:        user,
		Version:     version,
		Success:     valid,
		FieldsCount: len(errors),
	}

	if !valid {
		// Convert validation errors to changes map for logging
		entry.Changes = make(map[string]interface{})
		for _, err := range errors {
			entry.Changes[err.Field] = err.Message
		}
	}

	al.logEntry(entry)
}

// LogPersist logs a configuration persistence operation
func (al *AuditLogger) LogPersist(user string, version int, path string, success bool, err error) {
	entry := &AuditEntry{
		Timestamp: time.Now(),
		Action:    AuditActionPersist,
		User:      user,
		Version:   version,
		Success:   success,
		Changes: map[string]interface{}{
			"path": path,
		},
	}

	if err != nil {
		entry.Error = err.Error()
	}

	al.logEntry(entry)
}

// logEntry formats and logs an audit entry
func (al *AuditLogger) logEntry(entry *AuditEntry) {
	// Create a structured log message
	msg := fmt.Sprintf("CONFIG_AUDIT: action=%s user=%s version=%d success=%t",
		entry.Action, entry.User, entry.Version, entry.Success)

	if entry.IPAddress != "" {
		msg += fmt.Sprintf(" ip=%s", entry.IPAddress)
	}

	if entry.FieldsCount > 0 {
		msg += fmt.Sprintf(" fields=%d", entry.FieldsCount)
	}

	if entry.Error != "" {
		msg += fmt.Sprintf(" error=%q", entry.Error)
	}

	// Log at appropriate level
	if entry.Success {
		al.log.Info("%s", msg)
	} else {
		al.log.Warn("%s", msg)
	}

	// If there are changes, log them separately as JSON for detailed audit trail
	if len(entry.Changes) > 0 {
		if changesJSON, err := json.Marshal(entry.Changes); err == nil {
			al.log.Debug("CONFIG_CHANGES: %s", string(changesJSON))
		}
	}
}

// GetChanges compares two configurations and returns the differences
func GetChanges(oldConfig, newConfig *ConfigurationSet) map[string]interface{} {
	changes := make(map[string]interface{})

	// Compare display settings
	if oldConfig.Config.Display.Brightness != newConfig.Config.Display.Brightness {
		changes["display.brightness"] = map[string]interface{}{
			"old": oldConfig.Config.Display.Brightness,
			"new": newConfig.Config.Display.Brightness,
		}
	}

	if oldConfig.Config.Display.ScrollSpeed != newConfig.Config.Display.ScrollSpeed {
		changes["display.scroll_speed"] = map[string]interface{}{
			"old": oldConfig.Config.Display.ScrollSpeed,
			"new": newConfig.Config.Display.ScrollSpeed,
		}
	}

	if oldConfig.Config.Display.TimeFormat != newConfig.Config.Display.TimeFormat {
		changes["display.time_format"] = map[string]interface{}{
			"old": oldConfig.Config.Display.TimeFormat,
			"new": newConfig.Config.Display.TimeFormat,
		}
	}

	// Compare rotation settings
	if oldConfig.Config.Rotation.Enabled != newConfig.Config.Rotation.Enabled {
		changes["rotation.enabled"] = map[string]interface{}{
			"old": oldConfig.Config.Rotation.Enabled,
			"new": newConfig.Config.Rotation.Enabled,
		}
	}

	if oldConfig.Config.Rotation.LiveRate != newConfig.Config.Rotation.LiveRate {
		changes["rotation.live_rate"] = map[string]interface{}{
			"old": oldConfig.Config.Rotation.LiveRate,
			"new": newConfig.Config.Rotation.LiveRate,
		}
	}

	// Compare hardware settings
	if oldConfig.Config.Hardware.MatrixWidth != newConfig.Config.Hardware.MatrixWidth ||
		oldConfig.Config.Hardware.MatrixHeight != newConfig.Config.Hardware.MatrixHeight {
		changes["hardware.matrix_size"] = map[string]interface{}{
			"old": fmt.Sprintf("%dx%d", oldConfig.Config.Hardware.MatrixWidth, oldConfig.Config.Hardware.MatrixHeight),
			"new": fmt.Sprintf("%dx%d", newConfig.Config.Hardware.MatrixWidth, newConfig.Config.Hardware.MatrixHeight),
		}
	}

	if oldConfig.Config.Hardware.Emulation != newConfig.Config.Hardware.Emulation {
		changes["hardware.emulation"] = map[string]interface{}{
			"old": oldConfig.Config.Hardware.Emulation,
			"new": newConfig.Config.Hardware.Emulation,
		}
	}

	// Note: Weather API key changes are not logged in detail for security
	if oldConfig.Config.Weather.APIKey != newConfig.Config.Weather.APIKey {
		changes["weather.api_key"] = "***CHANGED***"
	}

	return changes
}
