package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	appConfig "mlb-led-scoreboard/internal/config"
	"mlb-led-scoreboard/internal/logger"
)

// PersistenceManager handles saving and loading configurations
type PersistenceManager struct {
	configPath string
	log        *logger.Logger
	audit      *AuditLogger
}

// NewPersistenceManager creates a new configuration persistence manager
func NewPersistenceManager(configPath string, log *logger.Logger, audit *AuditLogger) *PersistenceManager {
	return &PersistenceManager{
		configPath: configPath,
		log:        log.WithComponent("config-persistence"),
		audit:      audit,
	}
}

// Save persists the configuration to disk
func (pm *PersistenceManager) Save(cs *ConfigurationSet, user string) error {
	pm.log.Info("Saving configuration version %d to %s", cs.Version, pm.configPath)

	// Create backup of existing config before overwriting
	if err := pm.createBackup(); err != nil {
		pm.log.Warn("Failed to create backup: %v", err)
		// Continue anyway - backup failure shouldn't block save
	}

	// Marshal configuration to JSON
	data, err := json.MarshalIndent(cs.Config, "", "  ")
	if err != nil {
		pm.audit.LogPersist(user, cs.Version, pm.configPath, false, err)
		return fmt.Errorf("failed to marshal configuration: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(pm.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		pm.audit.LogPersist(user, cs.Version, pm.configPath, false, err)
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Write to temporary file first
	tempPath := pm.configPath + ".tmp"
	if err := os.WriteFile(tempPath, data, 0644); err != nil {
		pm.audit.LogPersist(user, cs.Version, pm.configPath, false, err)
		return fmt.Errorf("failed to write temp config file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempPath, pm.configPath); err != nil {
		os.Remove(tempPath) // Clean up temp file
		pm.audit.LogPersist(user, cs.Version, pm.configPath, false, err)
		return fmt.Errorf("failed to rename temp config file: %w", err)
	}

	pm.log.Info("Configuration version %d saved successfully", cs.Version)
	pm.audit.LogPersist(user, cs.Version, pm.configPath, true, nil)

	return nil
}

// Load reads the configuration from disk
func (pm *PersistenceManager) Load() (*ConfigurationSet, error) {
	pm.log.Info("Loading configuration from %s", pm.configPath)

	// Check if file exists
	if _, err := os.Stat(pm.configPath); os.IsNotExist(err) {
		pm.log.Warn("Configuration file does not exist, using defaults")
		return NewConfigurationSet(appConfig.DefaultConfig()), nil
	}

	// Read file
	data, err := os.ReadFile(pm.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse DisplayConfig
	var cfg appConfig.DisplayConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Wrap in ConfigurationSet
	cs := NewConfigurationSet(&cfg)

	pm.log.Info("Configuration loaded successfully (version %d)", cs.Version)
	return cs, nil
}

// createBackup creates a timestamped backup of the current configuration
func (pm *PersistenceManager) createBackup() error {
	// Check if config file exists
	if _, err := os.Stat(pm.configPath); os.IsNotExist(err) {
		return nil // Nothing to backup
	}

	// Create backup filename with timestamp
	timestamp := time.Now().Format("20060102-150405")
	backupPath := fmt.Sprintf("%s.backup.%s", pm.configPath, timestamp)

	// Read current config
	data, err := os.ReadFile(pm.configPath)
	if err != nil {
		return fmt.Errorf("failed to read config for backup: %w", err)
	}

	// Write backup
	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write backup file: %w", err)
	}

	pm.log.Info("Created backup: %s", backupPath)

	// Clean up old backups (keep last 10)
	if err := pm.cleanOldBackups(); err != nil {
		pm.log.Warn("Failed to clean old backups: %v", err)
	}

	return nil
}

// cleanOldBackups removes old backup files, keeping only the most recent ones
func (pm *PersistenceManager) cleanOldBackups() error {
	dir := filepath.Dir(pm.configPath)
	baseName := filepath.Base(pm.configPath)
	pattern := baseName + ".backup.*"

	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return err
	}

	// Keep only the 10 most recent backups
	if len(matches) > 10 {
		// Sort by modification time (oldest first)
		// Note: This is a simple approach; could be improved with actual time sorting
		toDelete := matches[:len(matches)-10]
		for _, path := range toDelete {
			if err := os.Remove(path); err != nil {
				pm.log.Warn("Failed to remove old backup %s: %v", path, err)
			} else {
				pm.log.Debug("Removed old backup: %s", path)
			}
		}
	}

	return nil
}

// GetBackupList returns a list of available backup files
func (pm *PersistenceManager) GetBackupList() ([]string, error) {
	dir := filepath.Dir(pm.configPath)
	baseName := filepath.Base(pm.configPath)
	pattern := baseName + ".backup.*"

	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return nil, err
	}

	return matches, nil
}

// RestoreBackup restores a configuration from a backup file
func (pm *PersistenceManager) RestoreBackup(backupPath, user string) error {
	pm.log.Info("Restoring configuration from backup: %s", backupPath)

	// Read backup file
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	// Parse to validate
	var cfg appConfig.DisplayConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("backup file is invalid: %w", err)
	}

	// Create configuration set
	cs := NewConfigurationSet(&cfg)
	cs.IncrementVersion(user)

	// Validate
	if result := cs.Validate(); !result.Valid {
		return fmt.Errorf("backup configuration is invalid: %d errors", len(result.Errors))
	}

	// Save
	return pm.Save(cs, user)
}
