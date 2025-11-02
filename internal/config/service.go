package config

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Logger interface for configuration service logging
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
}

// Service manages configuration loading, saving, and monitoring
type Service struct {
	mu          sync.RWMutex
	config      *DisplayConfig
	configPath  string
	watcher     *fsnotify.Watcher
	subscribers []chan<- *DisplayConfig
	logger      Logger
}

// NewService creates a new configuration service
func NewService(configPath string, logger Logger) *Service {
	return &Service{
		configPath:  configPath,
		logger:      logger,
		subscribers: make([]chan<- *DisplayConfig, 0),
	}
}

// Load loads configuration from the specified file path
func (s *Service) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if config file exists, create default if not
	if _, err := os.Stat(s.configPath); os.IsNotExist(err) {
		s.logger.Info("Configuration file not found, creating default: %s", s.configPath)

		// Create directory if it doesn't exist
		if err := os.MkdirAll(filepath.Dir(s.configPath), 0755); err != nil {
			return fmt.Errorf("failed to create config directory: %w", err)
		}

		// Create default configuration
		defaultConfig := DefaultConfig()
		if err := s.saveConfig(defaultConfig); err != nil {
			return fmt.Errorf("failed to create default config: %w", err)
		}

		s.config = defaultConfig
		return nil
	}

	// Load existing configuration
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	var config DisplayConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate configuration
	result := config.Validate()
	if !result.Valid {
		s.logger.Error("Configuration validation failed:")
		for _, err := range result.Errors {
			s.logger.Error("  %s: %s", err.Field, err.Message)
		}
		return fmt.Errorf("configuration validation failed with %d errors", len(result.Errors))
	}

	s.config = &config
	s.logger.Info("Configuration loaded successfully from: %s", s.configPath)
	return nil
}

// Save saves the current configuration to file
func (s *Service) Save(config *DisplayConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Validate configuration before saving
	result := config.Validate()
	if !result.Valid {
		return fmt.Errorf("configuration validation failed with %d errors", len(result.Errors))
	}

	// Update timestamp
	config.UpdatedAt = time.Now()

	if err := s.saveConfig(config); err != nil {
		return err
	}

	s.config = config
	s.logger.Info("Configuration saved successfully to: %s", s.configPath)

	// Notify subscribers of configuration change
	s.notifySubscribers(config)

	return nil
}

// Get returns the current configuration (thread-safe copy)
func (s *Service) Get() *DisplayConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.config == nil {
		return DefaultConfig()
	}

	// Return a copy to prevent external modification
	configCopy := *s.config
	return &configCopy
}

// Watch starts watching the configuration file for changes
func (s *Service) Watch(ctx context.Context) (<-chan *DisplayConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create file watcher if not already created
	if s.watcher == nil {
		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			return nil, fmt.Errorf("failed to create file watcher: %w", err)
		}
		s.watcher = watcher

		// Watch the config directory (not just the file, in case it gets replaced)
		configDir := filepath.Dir(s.configPath)
		if err := s.watcher.Add(configDir); err != nil {
			s.watcher.Close()
			s.watcher = nil
			return nil, fmt.Errorf("failed to watch config directory: %w", err)
		}

		// Start watching in a goroutine
		go s.watchLoop(ctx)
	}

	// Create a channel for this subscriber
	ch := make(chan *DisplayConfig, 1)
	s.subscribers = append(s.subscribers, ch)

	// Send current configuration immediately
	if s.config != nil {
		ch <- s.config
	}

	return ch, nil
}

// Backup creates a backup of the current configuration
func (s *Service) Backup() (string, error) {
	s.mu.RLock()
	config := s.config
	s.mu.RUnlock()

	if config == nil {
		return "", fmt.Errorf("no configuration loaded")
	}

	// Create backup filename with timestamp
	timestamp := time.Now().Format("20060102-150405")
	backupPath := fmt.Sprintf("%s.backup-%s", s.configPath, timestamp)

	if err := s.saveConfigToPath(config, backupPath); err != nil {
		return "", fmt.Errorf("failed to create backup: %w", err)
	}

	s.logger.Info("Configuration backup created: %s", backupPath)
	return backupPath, nil
}

// Restore restores configuration from a backup file
func (s *Service) Restore(backupPath string) error {
	// Load configuration from backup
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	var config DisplayConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse backup file: %w", err)
	}

	// Validate configuration
	result := config.Validate()
	if !result.Valid {
		return fmt.Errorf("backup configuration is invalid")
	}

	// Save as current configuration
	return s.Save(&config)
}

// Close stops watching and closes resources
func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.watcher != nil {
		err := s.watcher.Close()
		s.watcher = nil

		// Close all subscriber channels
		for _, ch := range s.subscribers {
			close(ch)
		}
		s.subscribers = nil

		return err
	}

	return nil
}

// saveConfig saves configuration to the configured path
func (s *Service) saveConfig(config *DisplayConfig) error {
	return s.saveConfigToPath(config, s.configPath)
}

// saveConfigToPath saves configuration to a specific path
func (s *Service) saveConfigToPath(config *DisplayConfig, path string) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write to temporary file first, then rename (atomic operation)
	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp config: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
		os.Remove(tempPath) // Clean up temp file
		return fmt.Errorf("failed to rename temp config: %w", err)
	}

	return nil
}

// watchLoop handles file system events
func (s *Service) watchLoop(ctx context.Context) {
	defer s.Close()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Configuration watcher stopping")
			return

		case event, ok := <-s.watcher.Events:
			if !ok {
				s.logger.Error("Configuration watcher channel closed")
				return
			}

			// Check if it's our config file that changed
			if filepath.Clean(event.Name) == filepath.Clean(s.configPath) {
				if event.Op&fsnotify.Write == fsnotify.Write ||
					event.Op&fsnotify.Create == fsnotify.Create {
					s.logger.Info("Configuration file changed, reloading...")

					// Reload configuration
					if err := s.Load(); err != nil {
						s.logger.Error("Failed to reload configuration: %v", err)
					} else {
						s.logger.Info("Configuration reloaded successfully")
						// Notify subscribers of the change
						s.mu.RLock()
						config := s.config
						s.mu.RUnlock()
						if config != nil {
							s.notifySubscribers(config)
						}
					}
				}
			}

		case err, ok := <-s.watcher.Errors:
			if !ok {
				s.logger.Error("Configuration watcher error channel closed")
				return
			}
			s.logger.Error("Configuration watcher error: %v", err)
		}
	}
}

// notifySubscribers sends configuration updates to all subscribers
func (s *Service) notifySubscribers(config *DisplayConfig) {
	configCopy := *config
	for _, ch := range s.subscribers {
		select {
		case ch <- &configCopy:
		default:
			// Channel is full, skip this subscriber
			s.logger.Debug("Skipping blocked configuration subscriber")
		}
	}
}

// GetValidationErrors returns validation errors for the current configuration
func (s *Service) GetValidationErrors() []ValidationError {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.config == nil {
		return nil
	}

	result := s.config.Validate()
	return result.Errors
}
