package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// DemoConfiguration represents system-wide demo mode configuration and preferences.
type DemoConfiguration struct {
	Enabled          bool                   `json:"enabled"`           // Demo mode enabled flag
	DefaultSettings  DemoSessionConfig      `json:"default_settings"`  // Default session configuration
	GameSelection    DemoGameSelection      `json:"game_selection"`    // Game filtering preferences
	CacheSettings    DemoCacheSettings      `json:"cache_settings"`    // Local cache configuration
	DevelopmentMode  DemoDevelopmentConfig  `json:"development_mode"`  // Development-specific settings
	PresentationMode DemoPresentationConfig `json:"presentation_mode"` // Presentation-specific settings
	APISettings      DemoAPISettings        `json:"api_settings"`      // MLB API configuration
	UpdatedAt        time.Time              `json:"updated_at"`        // Last configuration update
}

// DemoSessionConfig represents session-specific configuration.
type DemoSessionConfig struct {
	InningDurationMinutes int     `json:"inning_duration_minutes"` // Minutes per inning (3-20)
	BetweenInningsSeconds int     `json:"between_innings_seconds"` // Delay between innings (10-120)
	AutoAdvance           bool    `json:"auto_advance"`            // Automatic inning progression
	ShowDetailedStats     bool    `json:"show_detailed_stats"`     // Display comprehensive statistics
	SpeedMultiplier       float64 `json:"speed_multiplier"`        // Timing speed adjustment (0.1-5.0)
}

// DemoGameSelection represents game filtering preferences.
type DemoGameSelection struct {
	PreferredSeasons    []string `json:"preferred_seasons"`     // Target seasons (e.g., ["2023", "2024"])
	PreferredTeams      []string `json:"preferred_teams"`       // Favorite teams for demos
	GameTypes           []string `json:"game_types"`            // Regular, playoff, etc.
	ExcludeBlowouts     bool     `json:"exclude_blowouts"`      // Skip games with >10 run difference
	PreferCloseGames    bool     `json:"prefer_close_games"`    // Favor games within 3 runs
	IncludeExtraInnings bool     `json:"include_extra_innings"` // Allow games >9 innings
	MinimumGameLength   int      `json:"minimum_game_length"`   // Minimum innings (default: 9)
}

// DemoCacheSettings represents local cache configuration.
type DemoCacheSettings struct {
	CacheDirectory       string `json:"cache_directory"`        // Local cache path
	MaxCachedGames       int    `json:"max_cached_games"`       // Maximum games to cache
	RefreshIntervalHours int    `json:"refresh_interval_hours"` // Cache refresh frequency
	OfflineMode          bool   `json:"offline_mode"`           // Disable API calls, cache-only
	PreloadFavorites     bool   `json:"preload_favorites"`      // Cache preferred teams/seasons
}

// DemoDevelopmentConfig represents development-specific settings.
type DemoDevelopmentConfig struct {
	FastMode             bool `json:"fast_mode"`              // Accelerated timing for testing
	DebugLogging         bool `json:"debug_logging"`          // Verbose logging output
	MockAPIFailures      bool `json:"mock_api_failures"`      // Simulate API failures for testing
	AllowIncompleteGames bool `json:"allow_incomplete_games"` // Use games with missing data
}

// DemoPresentationConfig represents presentation-specific settings.
type DemoPresentationConfig struct {
	LoopMode        bool   `json:"loop_mode"`        // Restart game after completion
	ShowIntro       bool   `json:"show_intro"`       // Show intro animation
	ShowOutro       bool   `json:"show_outro"`       // Show outro animation
	TransitionStyle string `json:"transition_style"` // "fade", "slide", "cut"
}

// DemoAPISettings represents MLB API configuration for demo mode.
type DemoAPISettings struct {
	BaseURL       string        `json:"base_url"`
	Timeout       time.Duration `json:"timeout"`
	RetryAttempts int           `json:"retry_attempts"`
}

// DefaultConfig returns a default configuration.
func DefaultConfig() DemoConfiguration {
	return DemoConfiguration{
		Enabled: true,
		DefaultSettings: DemoSessionConfig{
			InningDurationMinutes: 5,
			BetweenInningsSeconds: 30,
			AutoAdvance:           true,
			ShowDetailedStats:     true,
			SpeedMultiplier:       1.0,
		},
		GameSelection: DemoGameSelection{
			PreferredSeasons:    []string{"2023", "2024"},
			GameTypes:           []string{"R", "P"},
			MinimumGameLength:   9,
			IncludeExtraInnings: true,
		},
		CacheSettings: DemoCacheSettings{
			CacheDirectory:       "./cache/demo",
			MaxCachedGames:       100,
			RefreshIntervalHours: 24,
			OfflineMode:          false,
		},
		DevelopmentMode: DemoDevelopmentConfig{
			FastMode:     false,
			DebugLogging: false,
		},
		PresentationMode: DemoPresentationConfig{
			LoopMode:        true,
			ShowIntro:       true,
			TransitionStyle: "fade",
		},
		APISettings: DemoAPISettings{
			BaseURL:       "https://statsapi.mlb.com/api/v1",
			Timeout:       10 * time.Second,
			RetryAttempts: 3,
		},
		UpdatedAt: time.Now(),
	}
}

// LoadConfig loads configuration from a JSON file.
func LoadConfig(path string) (*DemoConfiguration, error) {
	if path == "" {
		return nil, fmt.Errorf("config path cannot be empty")
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Return default config if file doesn't exist
		cfg := DefaultConfig()
		return &cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg DemoConfiguration
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// SaveConfig saves configuration to a JSON file.
func SaveConfig(cfg *DemoConfiguration, path string) error {
	if path == "" {
		return fmt.Errorf("config path cannot be empty")
	}

	cfg.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
