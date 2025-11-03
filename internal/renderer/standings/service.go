package standings

import (
	"context"
	"fmt"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/preferences"
)

// Service provides standings display functionality
type Service struct {
	divisionRenderer *DivisionRenderer
	standingsConfig  StandingsConfig
	rotationConfig   DivisionRotationConfig
	logger           Logger

	// Service state
	ctx    context.Context
	cancel context.CancelFunc
}

// ServiceConfig combines all standings service configuration
type ServiceConfig struct {
	Standings StandingsConfig        `json:"standings"`
	Rotation  DivisionRotationConfig `json:"rotation"`
}

// NewService creates a new standings service
func NewService(
	display display.Display,
	config ServiceConfig,
	logger Logger,
	preferenceEngine *preferences.Engine,
) *Service {
	ctx, cancel := context.WithCancel(context.Background())

	divisionRenderer := NewDivisionRenderer(
		display,
		config.Standings,
		config.Rotation,
		logger,
		preferenceEngine,
	)

	return &Service{
		divisionRenderer: divisionRenderer,
		standingsConfig:  config.Standings,
		rotationConfig:   config.Rotation,
		logger:           logger,
		ctx:              ctx,
		cancel:           cancel,
	}
}

// Start starts the standings service
func (s *Service) Start() error {
	s.logger.Info("Starting standings service")

	// The service is now ready to display standings when requested
	// Actual display happens when UpdateStandings is called

	return nil
}

// Stop stops the standings service
func (s *Service) Stop() error {
	s.logger.Info("Stopping standings service")

	s.divisionRenderer.StopRotation()
	s.cancel()

	return nil
}

// UpdateStandings updates standings data and triggers display
func (s *Service) UpdateStandings(divisions []models.Division) error {
	s.logger.Debug("Updating standings with %d divisions", len(divisions))

	s.divisionRenderer.UpdateDivisions(divisions)

	return nil
}

// DisplayStandings shows standings for all divisions once
func (s *Service) DisplayStandings() error {
	s.logger.Info("Displaying current standings")

	return s.divisionRenderer.RenderAllDivisions(s.rotationConfig)
}

// DisplayDivision shows standings for a specific division
func (s *Service) DisplayDivision(divisionName string, divisions []models.Division) error {
	s.logger.Info("Displaying standings for division: %s", divisionName)

	// Find the specific division
	for _, division := range divisions {
		if division.Name == divisionName {
			return s.divisionRenderer.renderer.RenderDivisionStandings(division)
		}
	}

	return fmt.Errorf("division not found: %s", divisionName)
}

// StartContinuousRotation begins continuous rotation through divisions
func (s *Service) StartContinuousRotation(divisions []models.Division) error {
	s.logger.Info("Starting continuous standings rotation")

	s.divisionRenderer.UpdateDivisions(divisions)

	return s.divisionRenderer.StartRotation(s.ctx, s.rotationConfig)
}

// StopRotation stops the continuous rotation
func (s *Service) StopRotation() {
	s.logger.Info("Stopping standings rotation")
	s.divisionRenderer.StopRotation()
}

// GetStatus returns current service status
func (s *Service) GetStatus() map[string]interface{} {
	status := map[string]interface{}{
		"service_running": s.ctx.Err() == nil,
		"rotation_info":   s.divisionRenderer.GetCurrentDivisionInfo(),
	}

	return status
}

// UpdateConfiguration updates service configuration
func (s *Service) UpdateConfiguration(config ServiceConfig) error {
	s.logger.Info("Updating standings service configuration")

	s.standingsConfig = config.Standings
	s.rotationConfig = config.Rotation

	return nil
}

// GetConfiguration returns current configuration
func (s *Service) GetConfiguration() ServiceConfig {
	return ServiceConfig{
		Standings: s.standingsConfig,
		Rotation:  s.rotationConfig,
	}
}

// NextDivision manually advances to the next division
func (s *Service) NextDivision() error {
	if !s.divisionRenderer.NextDivision() {
		return fmt.Errorf("no divisions available or failed to advance")
	}

	return s.divisionRenderer.RenderCurrentDivision()
}

// PreviousDivision manually goes to the previous division
func (s *Service) PreviousDivision() error {
	if !s.divisionRenderer.PreviousDivision() {
		return fmt.Errorf("no divisions available or failed to go back")
	}

	return s.divisionRenderer.RenderCurrentDivision()
}

// IsRotationRunning returns whether continuous rotation is active
func (s *Service) IsRotationRunning() bool {
	return s.divisionRenderer.IsRunning()
}

// DefaultServiceConfig returns default standings service configuration
func DefaultServiceConfig() ServiceConfig {
	return ServiceConfig{
		Standings: DefaultStandingsConfig(),
		Rotation:  DefaultDivisionRotationConfig(),
	}
}

// StandingsDisplayMode represents different ways to show standings
type StandingsDisplayMode int

const (
	ModeAllDivisions   StandingsDisplayMode = iota // Show all divisions in rotation
	ModePreferredOnly                              // Show only preferred divisions
	ModeSingleDivision                             // Show single division
	ModeWildCardOnly                               // Show only wild card standings
)

// DisplayModeConfig configures how standings are displayed
type DisplayModeConfig struct {
	Mode         StandingsDisplayMode `json:"mode"`
	DivisionName string               `json:"division_name,omitempty"` // For single division mode
	Duration     time.Duration        `json:"duration"`                // How long to display
	AutoReturn   bool                 `json:"auto_return"`             // Return to normal rotation after duration
}

// DisplayWithMode shows standings using a specific display mode
func (s *Service) DisplayWithMode(divisions []models.Division, modeConfig DisplayModeConfig) error {
	s.logger.Info("Displaying standings with mode: %d", modeConfig.Mode)

	switch modeConfig.Mode {
	case ModeAllDivisions:
		s.divisionRenderer.UpdateDivisions(divisions)
		return s.divisionRenderer.RenderAllDivisions(s.rotationConfig)

	case ModePreferredOnly:
		// Filter to preferred divisions only
		filteredDivisions := s.filterPreferredDivisions(divisions)
		if len(filteredDivisions) == 0 {
			return fmt.Errorf("no preferred divisions found")
		}
		s.divisionRenderer.UpdateDivisions(filteredDivisions)
		return s.divisionRenderer.RenderAllDivisions(s.rotationConfig)

	case ModeSingleDivision:
		return s.DisplayDivision(modeConfig.DivisionName, divisions)

	case ModeWildCardOnly:
		// Display wild card standings only
		return s.displayWildCardOnly()

	default:
		return fmt.Errorf("unsupported display mode: %d", modeConfig.Mode)
	}
}

// filterPreferredDivisions filters divisions to preferred ones only
func (s *Service) filterPreferredDivisions(divisions []models.Division) []models.Division {
	if len(s.rotationConfig.PreferredDivisions) == 0 {
		return divisions // If no preferences, return all
	}

	filtered := make([]models.Division, 0)

	for _, division := range divisions {
		for _, preferred := range s.rotationConfig.PreferredDivisions {
			if division.Name == preferred {
				filtered = append(filtered, division)
				break
			}
		}
	}

	return filtered
}

// displayWildCardOnly shows only wild card standings
func (s *Service) displayWildCardOnly() error {
	// Create placeholder wild card standings
	alWildCard := WildCardStandings{
		League: "AL",
		Teams:  []models.TeamStanding{},
	}

	nlWildCard := WildCardStandings{
		League: "NL",
		Teams:  []models.TeamStanding{},
	}

	// Render both leagues
	err := s.divisionRenderer.renderer.RenderWildCardStandings(alWildCard)
	if err != nil {
		return fmt.Errorf("failed to render AL wild card: %w", err)
	}

	time.Sleep(s.rotationConfig.PauseBetweenDivisions)

	err = s.divisionRenderer.renderer.RenderWildCardStandings(nlWildCard)
	if err != nil {
		return fmt.Errorf("failed to render NL wild card: %w", err)
	}

	return nil
}
