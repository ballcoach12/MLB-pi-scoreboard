package themes

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"

	"mlb-led-scoreboard/internal/assets/logos"
)

// Manager handles theme loading, validation, and management
type Manager struct {
	mu             sync.RWMutex
	themes         map[string]*ColorScheme
	currentTheme   string
	defaultTheme   *ColorScheme
	customSchemes  map[string]*TeamColorOverride
	themeDirectory string
	logger         Logger
}

// Logger interface for theme manager
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// NewManager creates a new theme manager
func NewManager(themeDirectory string, logger Logger) *Manager {
	return &Manager{
		themes:         make(map[string]*ColorScheme),
		customSchemes:  make(map[string]*TeamColorOverride),
		themeDirectory: themeDirectory,
		logger:         logger,
		defaultTheme:   NewDefaultColorScheme(),
		currentTheme:   "default",
	}
}

// Initialize loads all theme files and sets up the default theme
func (tm *Manager) Initialize() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// Register default theme
	tm.themes["default"] = tm.defaultTheme

	// Load themes from directory
	if err := tm.loadThemesFromDirectory(); err != nil {
		tm.logger.Warn("Failed to load themes from directory: %v", err)
	}

	// Load built-in themes
	tm.loadBuiltinThemes()

	tm.logger.Info("Theme manager initialized with %d themes", len(tm.themes))
	return nil
}

// loadThemesFromDirectory loads theme files from the configured directory
func (tm *Manager) loadThemesFromDirectory() error {
	if tm.themeDirectory == "" {
		return nil
	}

	// Check if directory exists
	if _, err := os.Stat(tm.themeDirectory); os.IsNotExist(err) {
		// Create directory if it doesn't exist
		if err := os.MkdirAll(tm.themeDirectory, 0755); err != nil {
			return fmt.Errorf("failed to create theme directory: %v", err)
		}
		tm.logger.Info("Created theme directory: %s", tm.themeDirectory)
		return nil
	}

	// Read all JSON files in theme directory
	files, err := filepath.Glob(filepath.Join(tm.themeDirectory, "*.json"))
	if err != nil {
		return fmt.Errorf("failed to scan theme directory: %v", err)
	}

	for _, file := range files {
		if err := tm.loadThemeFromFile(file); err != nil {
			tm.logger.Warn("Failed to load theme from %s: %v", file, err)
		}
	}

	return nil
}

// loadThemeFromFile loads a single theme file
func (tm *Manager) loadThemeFromFile(filename string) error {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read theme file: %v", err)
	}

	var scheme ColorScheme
	if err := json.Unmarshal(data, &scheme); err != nil {
		return fmt.Errorf("failed to parse theme JSON: %v", err)
	}

	// Validate theme
	if err := tm.validateColorScheme(&scheme); err != nil {
		return fmt.Errorf("theme validation failed: %v", err)
	}

	// Extract theme name from filename if not specified
	if scheme.Name == "" {
		basename := filepath.Base(filename)
		scheme.Name = basename[:len(basename)-len(filepath.Ext(basename))]
	}

	tm.themes[scheme.Name] = &scheme
	tm.logger.Debug("Loaded theme: %s from %s", scheme.Name, filename)

	return nil
}

// loadBuiltinThemes loads predefined color schemes
func (tm *Manager) loadBuiltinThemes() {
	// Classic theme
	classic := &ColorScheme{
		Name:        "classic",
		Description: "Classic baseball scoreboard colors",
		Interface: InterfaceColors{
			Background: color.RGBA{0, 0, 0, 255},       // Black
			Text:       color.RGBA{255, 255, 0, 255},   // Yellow
			Border:     color.RGBA{255, 255, 255, 255}, // White
			Highlight:  color.RGBA{0, 255, 0, 255},     // Green
			Warning:    color.RGBA{255, 165, 0, 255},   // Orange
			Error:      color.RGBA{255, 0, 0, 255},     // Red
		},
		GameStatus: GameStatusColors{
			Live:      color.RGBA{0, 255, 0, 255},   // Green
			Final:     color.RGBA{255, 255, 0, 255}, // Yellow
			Preview:   color.RGBA{0, 255, 255, 255}, // Cyan
			Postponed: color.RGBA{255, 0, 0, 255},   // Red
			Cancelled: color.RGBA{255, 0, 0, 255},   // Red
			Suspended: color.RGBA{255, 165, 0, 255}, // Orange
		},
		Inning: InningColors{
			CurrentTop:    color.RGBA{255, 255, 0, 255},   // Yellow
			CurrentBottom: color.RGBA{0, 255, 255, 255},   // Cyan
			Completed:     color.RGBA{128, 128, 128, 255}, // Gray
		},
		TeamOverrides: make(map[string]TeamColorOverride),
	}

	// High contrast theme
	highContrast := &ColorScheme{
		Name:        "high-contrast",
		Description: "High contrast theme for better visibility",
		Interface: InterfaceColors{
			Background: color.RGBA{0, 0, 0, 255},       // Black
			Text:       color.RGBA{255, 255, 255, 255}, // White
			Border:     color.RGBA{255, 255, 255, 255}, // White
			Highlight:  color.RGBA{255, 255, 0, 255},   // Yellow
			Warning:    color.RGBA{255, 255, 0, 255},   // Yellow
			Error:      color.RGBA{255, 255, 255, 255}, // White
		},
		GameStatus: GameStatusColors{
			Live:      color.RGBA{255, 255, 255, 255}, // White
			Final:     color.RGBA{255, 255, 255, 255}, // White
			Preview:   color.RGBA{255, 255, 255, 255}, // White
			Postponed: color.RGBA{255, 255, 255, 255}, // White
			Cancelled: color.RGBA{255, 255, 255, 255}, // White
			Suspended: color.RGBA{255, 255, 255, 255}, // White
		},
		Inning: InningColors{
			CurrentTop:    color.RGBA{255, 255, 255, 255}, // White
			CurrentBottom: color.RGBA{255, 255, 255, 255}, // White
			Completed:     color.RGBA{128, 128, 128, 255}, // Gray
		},
		TeamOverrides: make(map[string]TeamColorOverride),
	}

	tm.themes["classic"] = classic
	tm.themes["high-contrast"] = highContrast
}

// GetCurrentTheme returns the currently active color scheme
func (tm *Manager) GetCurrentTheme() *ColorScheme {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	if theme, exists := tm.themes[tm.currentTheme]; exists {
		return theme
	}
	return tm.defaultTheme
}

// SetTheme changes the current active theme
func (tm *Manager) SetTheme(themeName string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if _, exists := tm.themes[themeName]; exists {
		tm.currentTheme = themeName
		tm.logger.Info("Active theme changed to: %s", themeName)
		return nil
	}

	return fmt.Errorf("theme not found: %s", themeName)
}

// ListThemes returns all available theme names
func (tm *Manager) ListThemes() []string {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	themes := make([]string, 0, len(tm.themes))
	for name := range tm.themes {
		themes = append(themes, name)
	}
	return themes
}

// GetTheme returns a specific theme by name
func (tm *Manager) GetTheme(name string) (*ColorScheme, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	if theme, exists := tm.themes[name]; exists {
		return theme, nil
	}
	return nil, fmt.Errorf("theme not found: %s", name)
}

// AddTheme adds a new theme to the manager
func (tm *Manager) AddTheme(scheme *ColorScheme) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if err := tm.validateColorScheme(scheme); err != nil {
		return fmt.Errorf("theme validation failed: %v", err)
	}

	tm.themes[scheme.Name] = scheme
	tm.logger.Info("Added theme: %s", scheme.Name)
	return nil
}

// SaveTheme saves a theme to a file
func (tm *Manager) SaveTheme(scheme *ColorScheme, filename string) error {
	if err := tm.validateColorScheme(scheme); err != nil {
		return fmt.Errorf("theme validation failed: %v", err)
	}

	data, err := json.MarshalIndent(scheme, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal theme: %v", err)
	}

	fullPath := filepath.Join(tm.themeDirectory, filename)
	if err := ioutil.WriteFile(fullPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write theme file: %v", err)
	}

	tm.logger.Info("Saved theme %s to %s", scheme.Name, fullPath)
	return nil
}

// GetTeamColors returns team colors with theme overrides applied
func (tm *Manager) GetTeamColors(teamID string) (logos.TeamColorScheme, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	// Get base team colors
	baseColors, err := logos.GetTeamColors(teamID)
	if err != nil {
		return logos.TeamColorScheme{}, err
	}

	// Apply theme overrides if they exist
	currentTheme := tm.themes[tm.currentTheme]
	if override, exists := currentTheme.TeamOverrides[teamID]; exists {
		if override.Primary != nil {
			baseColors.Primary = *override.Primary
		}
		if override.Secondary != nil {
			baseColors.Secondary = *override.Secondary
		}
	}

	return baseColors, nil
}

// SetTeamColorOverride sets a team color override for the current theme
func (tm *Manager) SetTeamColorOverride(teamID string, override TeamColorOverride) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	currentTheme := tm.themes[tm.currentTheme]
	if currentTheme.TeamOverrides == nil {
		currentTheme.TeamOverrides = make(map[string]TeamColorOverride)
	}

	currentTheme.TeamOverrides[teamID] = override
	tm.logger.Info("Set team color override for %s in theme %s", teamID, tm.currentTheme)
	return nil
}

// PreviewTheme applies a theme temporarily for testing
func (tm *Manager) PreviewTheme(scheme *ColorScheme) error {
	if err := tm.validateColorScheme(scheme); err != nil {
		return fmt.Errorf("theme validation failed: %v", err)
	}

	tm.mu.Lock()
	defer tm.mu.Unlock()

	// Store as a temporary theme
	tm.themes["preview"] = scheme
	previousTheme := tm.currentTheme
	tm.currentTheme = "preview"

	tm.logger.Info("Preview theme applied (previous: %s)", previousTheme)
	return nil
}

// validateColorScheme validates that a color scheme is properly formed
func (tm *Manager) validateColorScheme(scheme *ColorScheme) error {
	if scheme == nil {
		return fmt.Errorf("scheme cannot be nil")
	}

	if scheme.Name == "" {
		return fmt.Errorf("scheme name cannot be empty")
	}

	// Validate that required colors are set (non-zero values)
	if scheme.Interface.Text.R == 0 && scheme.Interface.Text.G == 0 && scheme.Interface.Text.B == 0 {
		return fmt.Errorf("text color cannot be completely black (0,0,0)")
	}

	// Team overrides should be valid if present
	for teamID, override := range scheme.TeamOverrides {
		if teamID == "" {
			return fmt.Errorf("team ID cannot be empty in overrides")
		}
		if override.Primary == nil && override.Secondary == nil {
			return fmt.Errorf("team override for %s must specify at least one color", teamID)
		}
	}

	return nil
}

// GetInterfaceColors returns interface colors from current theme
func (tm *Manager) GetInterfaceColors() InterfaceColors {
	theme := tm.GetCurrentTheme()
	return theme.Interface
}

// GetGameStatusColors returns game status colors from current theme
func (tm *Manager) GetGameStatusColors() GameStatusColors {
	theme := tm.GetCurrentTheme()
	return theme.GameStatus
}

// GetInningColors returns inning colors from current theme
func (tm *Manager) GetInningColors() InningColors {
	theme := tm.GetCurrentTheme()
	return theme.Inning
}

// Reset resets to default theme
func (tm *Manager) Reset() {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tm.currentTheme = "default"
	tm.logger.Info("Theme reset to default")
}
