package standings

import (
	"context"
	"fmt"
	"time"

	"mlb-led-scoreboard/internal/display"
	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/service/preferences"
)

// DivisionRenderer handles rendering multiple divisions and manages rotation
type DivisionRenderer struct {
	renderer         *StandingsRenderer
	logger           Logger
	preferenceEngine *preferences.Engine

	// Rotation state
	currentDivision int
	divisions       []models.Division
	isRunning       bool
	stopChan        chan struct{}
}

// DivisionRotationConfig configures division rotation behavior
type DivisionRotationConfig struct {
	// Timing
	DivisionDisplayDuration time.Duration `json:"division_display_duration"` // Time to show each division
	PauseBetweenDivisions   time.Duration `json:"pause_between_divisions"`   // Pause between divisions
	WildCardDisplayDuration time.Duration `json:"wildcard_display_duration"` // Time for wild card standings

	// Display preferences
	ShowAllDivisions   bool     `json:"show_all_divisions"`   // Show all divisions or just favorites
	PreferredDivisions []string `json:"preferred_divisions"`  // Divisions to show first/longer
	ShowWildCard       bool     `json:"show_wild_card"`       // Include wild card standings
	ShowPreferredFirst bool     `json:"show_preferred_first"` // Show preferred divisions first

	// Rotation control
	ContinuousRotation bool `json:"continuous_rotation"` // Continuously rotate through divisions
	MaxRotationCycles  int  `json:"max_rotation_cycles"` // Maximum rotation cycles (0 = infinite)
}

// NewDivisionRenderer creates a new division renderer
func NewDivisionRenderer(
	display display.Display,
	config StandingsConfig,
	rotationConfig DivisionRotationConfig,
	logger Logger,
	preferenceEngine *preferences.Engine,
) *DivisionRenderer {
	renderer := NewStandingsRenderer(display, config, logger, preferenceEngine)

	return &DivisionRenderer{
		renderer:         renderer,
		logger:           logger,
		preferenceEngine: preferenceEngine,
		currentDivision:  0,
		divisions:        make([]models.Division, 0),
		isRunning:        false,
		stopChan:         make(chan struct{}),
	}
}

// UpdateDivisions updates the list of divisions to display
func (dr *DivisionRenderer) UpdateDivisions(divisions []models.Division) {
	dr.logger.Debug("Updating divisions list with %d divisions", len(divisions))

	// Apply preference filtering if available
	if dr.preferenceEngine != nil {
		divisions = dr.preferenceEngine.FilterStandings(divisions)
		dr.logger.Debug("After preference filtering: %d divisions", len(divisions))
	}

	dr.divisions = divisions

	// Reset current division if out of bounds
	if dr.currentDivision >= len(dr.divisions) {
		dr.currentDivision = 0
	}

	dr.logger.Info("Updated division list: %d divisions available", len(divisions))
}

// StartRotation begins rotating through divisions
func (dr *DivisionRenderer) StartRotation(ctx context.Context, config DivisionRotationConfig) error {
	if dr.isRunning {
		return fmt.Errorf("division rotation already running")
	}

	if len(dr.divisions) == 0 {
		return fmt.Errorf("no divisions available to display")
	}

	dr.isRunning = true
	dr.logger.Info("Starting division rotation with %d divisions", len(dr.divisions))

	go dr.rotationLoop(ctx, config)

	return nil
}

// StopRotation stops the division rotation
func (dr *DivisionRenderer) StopRotation() {
	if !dr.isRunning {
		return
	}

	dr.logger.Info("Stopping division rotation")
	close(dr.stopChan)
	dr.isRunning = false
}

// RenderCurrentDivision renders the current division once
func (dr *DivisionRenderer) RenderCurrentDivision() error {
	if len(dr.divisions) == 0 {
		return fmt.Errorf("no divisions available")
	}

	currentDivision := dr.divisions[dr.currentDivision]
	return dr.renderer.RenderDivisionStandings(currentDivision)
}

// RenderAllDivisions renders all divisions once in sequence
func (dr *DivisionRenderer) RenderAllDivisions(config DivisionRotationConfig) error {
	if len(dr.divisions) == 0 {
		return fmt.Errorf("no divisions available")
	}

	dr.logger.Info("Rendering all %d divisions in sequence", len(dr.divisions))

	// Sort divisions by preference if needed
	orderedDivisions := dr.getOrderedDivisions(config)

	for i, division := range orderedDivisions {
		dr.logger.Debug("Rendering division %d/%d: %s", i+1, len(orderedDivisions), division.Name)

		err := dr.renderer.RenderDivisionStandings(division)
		if err != nil {
			dr.logger.Error("Failed to render division %s: %v", division.Name, err)
			continue
		}

		// Pause between divisions (except for the last one)
		if i < len(orderedDivisions)-1 {
			time.Sleep(config.PauseBetweenDivisions)
		}
	}

	// Render wild card if enabled
	if config.ShowWildCard {
		err := dr.renderWildCardStandings(config)
		if err != nil {
			dr.logger.Error("Failed to render wild card standings: %v", err)
		}
	}

	return nil
}

// rotationLoop runs the continuous division rotation
func (dr *DivisionRenderer) rotationLoop(ctx context.Context, config DivisionRotationConfig) {
	defer func() {
		dr.isRunning = false
	}()

	cycles := 0

	for {
		// Check for stop signal or context cancellation
		select {
		case <-ctx.Done():
			dr.logger.Info("Division rotation stopped due to context cancellation")
			return
		case <-dr.stopChan:
			dr.logger.Info("Division rotation stopped")
			return
		default:
		}

		// Check rotation limits
		if config.MaxRotationCycles > 0 && cycles >= config.MaxRotationCycles {
			dr.logger.Info("Division rotation completed after %d cycles", cycles)
			return
		}

		// Render all divisions
		err := dr.RenderAllDivisions(config)
		if err != nil {
			dr.logger.Error("Error in division rotation cycle %d: %v", cycles+1, err)
			time.Sleep(5 * time.Second) // Brief pause on error
			continue
		}

		cycles++
		dr.logger.Debug("Completed division rotation cycle %d", cycles)

		// Break if not continuous
		if !config.ContinuousRotation {
			break
		}

		// Pause before next rotation cycle
		time.Sleep(2 * time.Second)
	}
}

// getOrderedDivisions returns divisions ordered by preference
func (dr *DivisionRenderer) getOrderedDivisions(config DivisionRotationConfig) []models.Division {
	if !config.ShowPreferredFirst || dr.preferenceEngine == nil {
		return dr.divisions
	}

	engineConfig := dr.preferenceEngine.GetConfig()
	preferred := make([]models.Division, 0)
	others := make([]models.Division, 0)

	// Separate preferred and other divisions
	for _, division := range dr.divisions {
		isPreferred := false
		for _, prefDiv := range engineConfig.FavoriteDivisions {
			if division.Name == prefDiv {
				isPreferred = true
				break
			}
		}

		if isPreferred {
			preferred = append(preferred, division)
		} else {
			others = append(others, division)
		}
	}

	// Combine with preferred divisions first
	result := append(preferred, others...)
	dr.logger.Debug("Ordered divisions: %d preferred, %d others", len(preferred), len(others))

	return result
}

// renderWildCardStandings renders wild card standings for both leagues
func (dr *DivisionRenderer) renderWildCardStandings(config DivisionRotationConfig) error {
	// This would need actual wild card data from the MLB API
	// For now, create placeholder wild card standings

	alWildCard := WildCardStandings{
		League: "AL",
		Teams:  []models.TeamStanding{}, // Would be populated with actual wild card teams
	}

	nlWildCard := WildCardStandings{
		League: "NL",
		Teams:  []models.TeamStanding{}, // Would be populated with actual wild card teams
	}

	// Render AL Wild Card
	err := dr.renderer.RenderWildCardStandings(alWildCard)
	if err != nil {
		return fmt.Errorf("failed to render AL wild card: %w", err)
	}

	time.Sleep(config.PauseBetweenDivisions)

	// Render NL Wild Card
	err = dr.renderer.RenderWildCardStandings(nlWildCard)
	if err != nil {
		return fmt.Errorf("failed to render NL wild card: %w", err)
	}

	return nil
}

// GetCurrentDivisionInfo returns information about the current division
func (dr *DivisionRenderer) GetCurrentDivisionInfo() map[string]interface{} {
	info := map[string]interface{}{
		"is_running":      dr.isRunning,
		"total_divisions": len(dr.divisions),
		"current_index":   dr.currentDivision,
	}

	if len(dr.divisions) > 0 && dr.currentDivision < len(dr.divisions) {
		currentDiv := dr.divisions[dr.currentDivision]
		info["current_division"] = map[string]interface{}{
			"name":       currentDiv.Name,
			"team_count": len(currentDiv.Teams),
		}
	}

	return info
}

// NextDivision advances to the next division
func (dr *DivisionRenderer) NextDivision() bool {
	if len(dr.divisions) == 0 {
		return false
	}

	dr.currentDivision = (dr.currentDivision + 1) % len(dr.divisions)
	return true
}

// PreviousDivision goes back to the previous division
func (dr *DivisionRenderer) PreviousDivision() bool {
	if len(dr.divisions) == 0 {
		return false
	}

	if dr.currentDivision == 0 {
		dr.currentDivision = len(dr.divisions) - 1
	} else {
		dr.currentDivision--
	}
	return true
}

// IsRunning returns whether the rotation is currently running
func (dr *DivisionRenderer) IsRunning() bool {
	return dr.isRunning
}

// GetDivisionCount returns the number of available divisions
func (dr *DivisionRenderer) GetDivisionCount() int {
	return len(dr.divisions)
}

// DefaultDivisionRotationConfig returns default configuration for division rotation
func DefaultDivisionRotationConfig() DivisionRotationConfig {
	return DivisionRotationConfig{
		DivisionDisplayDuration: 15 * time.Second,
		PauseBetweenDivisions:   2 * time.Second,
		WildCardDisplayDuration: 12 * time.Second,
		ShowAllDivisions:        true,
		PreferredDivisions:      []string{},
		ShowWildCard:            false,
		ShowPreferredFirst:      true,
		ContinuousRotation:      true,
		MaxRotationCycles:       0, // Infinite
	}
}
