package preferences

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ConfigManager handles preference configuration persistence and updates
type ConfigManager struct {
	configPath   string
	config       *PreferenceConfig
	watchers     []ConfigWatcher
	mu           sync.RWMutex
	logger       Logger
	autoSave     bool
	saveInterval time.Duration
	stopSave     chan struct{}
}

// ConfigWatcher interface for configuration change notifications
type ConfigWatcher interface {
	OnConfigChanged(config *PreferenceConfig) error
}

// ConfigUpdate represents a configuration update request
type ConfigUpdate struct {
	FavoriteTeams       *[]string `json:"favorite_teams,omitempty"`
	FavoriteDivisions   *[]string `json:"favorite_divisions,omitempty"`
	PreferredMultiplier *float64  `json:"preferred_multiplier,omitempty"`
	OnlyShowFavorites   *bool     `json:"only_show_favorites,omitempty"`
	LiveGamePriority    *int      `json:"live_game_priority,omitempty"`
	PreferredPriority   *int      `json:"preferred_priority,omitempty"`
	DivisionPriority    *int      `json:"division_priority,omitempty"`
	UpdatedBy           string    `json:"updated_by"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// ConfigHistory represents a historical configuration change
type ConfigHistory struct {
	Timestamp    time.Time    `json:"timestamp"`
	UpdatedBy    string       `json:"updated_by"`
	Changes      ConfigUpdate `json:"changes"`
	PreviousHash string       `json:"previous_hash"`
	NewHash      string       `json:"new_hash"`
}

// NewConfigManager creates a new configuration manager
func NewConfigManager(configPath string, logger Logger) *ConfigManager {
	return &ConfigManager{
		configPath:   configPath,
		watchers:     make([]ConfigWatcher, 0),
		logger:       logger,
		autoSave:     true,
		saveInterval: 5 * time.Minute,
		stopSave:     make(chan struct{}),
	}
}

// LoadConfig loads configuration from file
func (cm *ConfigManager) LoadConfig() (*PreferenceConfig, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Create config directory if it doesn't exist
	configDir := filepath.Dir(cm.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	// Check if config file exists
	if _, err := os.Stat(cm.configPath); os.IsNotExist(err) {
		cm.logger.Info("Config file doesn't exist, creating default config")
		config := CreateDefaultPreferenceConfig()
		cm.config = config

		if err := cm.saveConfigUnsafe(); err != nil {
			cm.logger.Warn("Failed to save default config: %v", err)
		}

		return config, nil
	}

	// Read existing config
	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config PreferenceConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate and apply defaults for missing fields
	cm.validateAndFixConfig(&config)
	cm.config = &config

	cm.logger.Info("Loaded preference config with %d favorite teams",
		len(config.FavoriteTeams))

	return &config, nil
}

// SaveConfig saves configuration to file
func (cm *ConfigManager) SaveConfig() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	return cm.saveConfigUnsafe()
}

// saveConfigUnsafe saves config without locking (internal use)
func (cm *ConfigManager) saveConfigUnsafe() error {
	if cm.config == nil {
		return fmt.Errorf("no config to save")
	}

	// Create backup of existing config
	if err := cm.createBackup(); err != nil {
		cm.logger.Warn("Failed to create config backup: %v", err)
	}

	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to temporary file first
	tempPath := cm.configPath + ".tmp"
	if err := os.WriteFile(tempPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp config file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempPath, cm.configPath); err != nil {
		os.Remove(tempPath) // Clean up temp file
		return fmt.Errorf("failed to replace config file: %w", err)
	}

	cm.logger.Debug("Saved preference config to %s", cm.configPath)
	return nil
}

// UpdateConfig updates configuration with provided changes
func (cm *ConfigManager) UpdateConfig(update ConfigUpdate) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("no config loaded")
	}

	// Record previous state for history
	previousHash := cm.calculateConfigHash()

	// Apply updates
	if update.FavoriteTeams != nil {
		cm.config.FavoriteTeams = *update.FavoriteTeams
	}

	if update.FavoriteDivisions != nil {
		cm.config.FavoriteDivisions = *update.FavoriteDivisions
	}

	if update.PreferredMultiplier != nil {
		cm.config.PreferredMultiplier = *update.PreferredMultiplier
	}

	if update.OnlyShowFavorites != nil {
		cm.config.OnlyShowFavorites = *update.OnlyShowFavorites
	}

	if update.LiveGamePriority != nil {
		cm.config.LiveGamePriority = *update.LiveGamePriority
	}

	if update.PreferredPriority != nil {
		cm.config.PreferredPriority = *update.PreferredPriority
	}

	if update.DivisionPriority != nil {
		cm.config.DivisionPriority = *update.DivisionPriority
	}

	// Update metadata
	update.UpdatedAt = time.Now()
	newHash := cm.calculateConfigHash()

	// Save updated config
	if err := cm.saveConfigUnsafe(); err != nil {
		return fmt.Errorf("failed to save updated config: %w", err)
	}

	// Record in history
	if err := cm.recordHistory(ConfigHistory{
		Timestamp:    update.UpdatedAt,
		UpdatedBy:    update.UpdatedBy,
		Changes:      update,
		PreviousHash: previousHash,
		NewHash:      newHash,
	}); err != nil {
		cm.logger.Warn("Failed to record config history: %v", err)
	}

	// Notify watchers
	go cm.notifyWatchers()

	cm.logger.Info("Updated preference config by %s", update.UpdatedBy)
	return nil
}

// GetConfig returns current configuration (thread-safe copy)
func (cm *ConfigManager) GetConfig() *PreferenceConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return nil
	}

	// Return a deep copy to prevent modification
	configCopy := *cm.config
	configCopy.FavoriteTeams = make([]string, len(cm.config.FavoriteTeams))
	copy(configCopy.FavoriteTeams, cm.config.FavoriteTeams)

	configCopy.FavoriteDivisions = make([]string, len(cm.config.FavoriteDivisions))
	copy(configCopy.FavoriteDivisions, cm.config.FavoriteDivisions)

	return &configCopy
}

// AddWatcher adds a configuration change watcher
func (cm *ConfigManager) AddWatcher(watcher ConfigWatcher) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.watchers = append(cm.watchers, watcher)
}

// RemoveWatcher removes a configuration change watcher
func (cm *ConfigManager) RemoveWatcher(watcher ConfigWatcher) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	for i, w := range cm.watchers {
		if w == watcher {
			cm.watchers = append(cm.watchers[:i], cm.watchers[i+1:]...)
			break
		}
	}
}

// StartAutoSave begins automatic config saving
func (cm *ConfigManager) StartAutoSave(ctx context.Context) {
	if !cm.autoSave {
		return
	}

	ticker := time.NewTicker(cm.saveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-cm.stopSave:
			return
		case <-ticker.C:
			if err := cm.SaveConfig(); err != nil {
				cm.logger.Warn("Auto-save failed: %v", err)
			}
		}
	}
}

// StopAutoSave stops automatic config saving
func (cm *ConfigManager) StopAutoSave() {
	close(cm.stopSave)
}

// validateAndFixConfig validates config and applies defaults for missing fields
func (cm *ConfigManager) validateAndFixConfig(config *PreferenceConfig) {
	if config.FavoriteTeams == nil {
		config.FavoriteTeams = []string{}
	}

	if config.FavoriteDivisions == nil {
		config.FavoriteDivisions = []string{}
	}

	if config.PreferredMultiplier == 0 {
		config.PreferredMultiplier = 2.0
	}

	if config.LiveGamePriority == 0 {
		config.LiveGamePriority = 50
	}

	if config.PreferredPriority == 0 {
		config.PreferredPriority = 30
	}

	if config.DivisionPriority == 0 {
		config.DivisionPriority = 15
	}
}

// notifyWatchers notifies all registered watchers of config changes
func (cm *ConfigManager) notifyWatchers() {
	cm.mu.RLock()
	watchers := make([]ConfigWatcher, len(cm.watchers))
	copy(watchers, cm.watchers)
	config := cm.GetConfig()
	cm.mu.RUnlock()

	for _, watcher := range watchers {
		if err := watcher.OnConfigChanged(config); err != nil {
			cm.logger.Warn("Config watcher failed: %v", err)
		}
	}
}

// createBackup creates a backup of the current config file
func (cm *ConfigManager) createBackup() error {
	if _, err := os.Stat(cm.configPath); os.IsNotExist(err) {
		return nil // No existing file to backup
	}

	backupPath := cm.configPath + ".backup." +
		time.Now().Format("20060102-150405")

	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		return err
	}

	return os.WriteFile(backupPath, data, 0644)
}

// recordHistory records configuration change history
func (cm *ConfigManager) recordHistory(history ConfigHistory) error {
	historyDir := filepath.Join(filepath.Dir(cm.configPath), "history")
	if err := os.MkdirAll(historyDir, 0755); err != nil {
		return err
	}

	historyFile := filepath.Join(historyDir,
		fmt.Sprintf("config-history-%s.json",
			history.Timestamp.Format("2006-01")))

	var historyEntries []ConfigHistory

	// Load existing history for the month
	if data, err := os.ReadFile(historyFile); err == nil {
		json.Unmarshal(data, &historyEntries)
	}

	// Add new entry
	historyEntries = append(historyEntries, history)

	// Save updated history
	data, err := json.MarshalIndent(historyEntries, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(historyFile, data, 0644)
}

// calculateConfigHash calculates a hash of the current config
func (cm *ConfigManager) calculateConfigHash() string {
	if cm.config == nil {
		return ""
	}

	data, _ := json.Marshal(cm.config)
	return fmt.Sprintf("%x", len(data)) // Simple hash based on serialized length
}

// CreateDefaultPreferenceConfig returns a default preference configuration
func CreateDefaultPreferenceConfig() *PreferenceConfig {
	return &PreferenceConfig{
		FavoriteTeams:       []string{},
		FavoriteDivisions:   []string{},
		PreferredMultiplier: 2.0,
		OnlyShowFavorites:   false,
		FallbackToAll:       true,
		PreferStandings:     []string{},
		ShowWildCard:        false,
		LiveGamePriority:    50,
		PreferredPriority:   30,
		DivisionPriority:    15,
	}
}
