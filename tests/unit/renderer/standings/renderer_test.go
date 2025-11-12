package standings_test

import (
	"image/color"
	"testing"
	"time"

	"mlb-led-scoreboard/internal/models"
	"mlb-led-scoreboard/internal/renderer/standings"
	"mlb-led-scoreboard/internal/service/preferences"
	"mlb-led-scoreboard/tests/mocks"
	"mlb-led-scoreboard/tests/fixtures"
)

func TestNewStandingsRenderer(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	if renderer == nil {
		t.Fatal("Expected non-nil renderer")
	}
}

func TestRenderDivisionStandings_Simple(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.DisplayDuration = 100 * time.Millisecond
	config.TransitionDelay = 50 * time.Millisecond

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	division := models.Division{
		ID:   "AL_EAST",
		Name: "AL East",
		Teams: []models.TeamStanding{
			createTeamStanding("NYY", "New York Yankees", 95, 60),
			createTeamStanding("TB", "Tampa Bay Rays", 88, 67),
			createTeamStanding("TOR", "Toronto Blue Jays", 85, 70),
		},
	}

	err := renderer.RenderDivisionStandings(division)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Verify display was shown
	if !mockDisplay.WasShown() {
		t.Error("Expected display to be shown")
	}
}

func TestRenderDivisionStandings_WithPagination(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.DisplayDuration = 50 * time.Millisecond
	config.TransitionDelay = 25 * time.Millisecond
	config.TeamsPerPage = 3 // Force pagination

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	division := models.Division{
		ID:   "AL_WEST",
		Name: "AL West",
		Teams: []models.TeamStanding{
			createTeamStanding("HOU", "Houston Astros", 95, 60),
			createTeamStanding("SEA", "Seattle Mariners", 88, 67),
			createTeamStanding("TEX", "Texas Rangers", 85, 70),
			createTeamStanding("LAA", "Los Angeles Angels", 75, 80),
			createTeamStanding("OAK", "Oakland Athletics", 60, 95),
		},
	}

	err := renderer.RenderDivisionStandings(division)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Should have multiple show calls for multiple pages
	if mockDisplay.ShowCount() < 2 {
		t.Errorf("Expected at least 2 show calls for pagination, got: %d", mockDisplay.ShowCount())
	}
}

func TestRenderDivisionStandings_WithPreferences(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.DisplayDuration = 100 * time.Millisecond
	config.HighlightFavorites = true

	// Create preference engine with favorite teams
	prefConfig := preferences.Config{
		FavoriteTeams: []string{"NYY", "BOS"},
	}
	prefEngine := preferences.NewEngine(prefConfig, mockLogger)

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, prefEngine)

	division := models.Division{
		ID:   "AL_EAST",
		Name: "AL East",
		Teams: []models.TeamStanding{
			createTeamStanding("NYY", "New York Yankees", 95, 60),
			createTeamStanding("BOS", "Boston Red Sox", 90, 65),
			createTeamStanding("TB", "Tampa Bay Rays", 88, 67),
		},
	}

	err := renderer.RenderDivisionStandings(division)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Verify display was shown
	if !mockDisplay.WasShown() {
		t.Error("Expected display to be shown")
	}
}

func TestRenderWildCardStandings(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.ShowWildCard = true
	config.DisplayDuration = 100 * time.Millisecond

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	wcStandings := standings.WildCardStandings{
		League: "AL",
		Teams: []models.TeamStanding{
			createTeamStanding("TB", "Tampa Bay Rays", 88, 67),
			createTeamStanding("TOR", "Toronto Blue Jays", 85, 70),
			createTeamStanding("SEA", "Seattle Mariners", 84, 71),
		},
	}

	err := renderer.RenderWildCardStandings(wcStandings)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Verify display was shown
	if !mockDisplay.WasShown() {
		t.Error("Expected display to be shown")
	}
}

func TestRenderWildCardStandings_Disabled(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.ShowWildCard = false // Disabled

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	wcStandings := standings.WildCardStandings{
		League: "NL",
		Teams:  []models.TeamStanding{},
	}

	err := renderer.RenderWildCardStandings(wcStandings)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Should not have shown display when wild card is disabled
	if mockDisplay.WasShown() {
		t.Error("Expected display not to be shown when wild card is disabled")
	}
}

func TestRenderDivisionStandings_CompactMode(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.CompactMode = true
	config.DisplayDuration = 100 * time.Millisecond

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	division := models.Division{
		ID:   "NL_CENTRAL",
		Name: "NL Central",
		Teams: []models.TeamStanding{
			createTeamStanding("MIL", "Milwaukee Brewers", 92, 63),
			createTeamStanding("STL", "St. Louis Cardinals", 88, 67),
			createTeamStanding("CHC", "Chicago Cubs", 85, 70),
		},
	}

	err := renderer.RenderDivisionStandings(division)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	if !mockDisplay.WasShown() {
		t.Error("Expected display to be shown")
	}
}

func TestDefaultStandingsConfig(t *testing.T) {
	config := standings.DefaultStandingsConfig()

	if !config.ShowDivisionName {
		t.Error("Expected ShowDivisionName to be true")
	}

	if !config.ShowGamesBack {
		t.Error("Expected ShowGamesBack to be true")
	}

	if !config.ShowWinLoss {
		t.Error("Expected ShowWinLoss to be true")
	}

	if config.ShowPct {
		t.Error("Expected ShowPct to be false")
	}

	if config.DisplayDuration != 15*time.Second {
		t.Errorf("Expected DisplayDuration to be 15s, got: %v", config.DisplayDuration)
	}

	if config.TeamsPerPage != 8 {
		t.Errorf("Expected TeamsPerPage to be 8, got: %d", config.TeamsPerPage)
	}

	if !config.HighlightFavorites {
		t.Error("Expected HighlightFavorites to be true")
	}
}

func TestStandingsColors(t *testing.T) {
	config := standings.DefaultStandingsConfig()
	colors := config.Colors

	// Verify default colors are set
	if colors.Background != (color.RGBA{0, 0, 0, 255}) {
		t.Error("Expected background to be black")
	}

	if colors.Text != (color.RGBA{255, 255, 255, 255}) {
		t.Error("Expected text to be white")
	}

	// Verify colors are non-zero (properly initialized)
	if colors.DivisionHeader.A == 0 {
		t.Error("Expected DivisionHeader color to be initialized")
	}

	if colors.Favorite.A == 0 {
		t.Error("Expected Favorite color to be initialized")
	}
}

func TestRenderDivisionStandings_EmptyDivision(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.DisplayDuration = 100 * time.Millisecond

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	division := models.Division{
		ID:    "NL_WEST",
		Name:  "NL West",
		Teams: []models.TeamStanding{},
	}

	err := renderer.RenderDivisionStandings(division)
	if err != nil {
		t.Errorf("Expected no error for empty division, got: %v", err)
	}
}

func TestRenderDivisionStandings_LongDivisionName(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.DisplayDuration = 100 * time.Millisecond

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	division := models.Division{
		ID:   "TEST",
		Name: "This Is A Very Long Division Name That Should Be Truncated",
		Teams: []models.TeamStanding{
			createTeamStanding("TEST", "Test Team", 50, 50),
		},
	}

	err := renderer.RenderDivisionStandings(division)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	if !mockDisplay.WasShown() {
		t.Error("Expected display to be shown")
	}
}

func TestRenderDivisionStandings_AllConfigOptions(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.ShowDivisionName = false
	config.ShowWildCard = false
	config.ShowGamesBack = false
	config.ShowWinLoss = false
	config.ShowPct = true
	config.DisplayDuration = 100 * time.Millisecond

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, nil)

	division := models.Division{
		ID:   "AL_CENTRAL",
		Name: "AL Central",
		Teams: []models.TeamStanding{
			createTeamStanding("CLE", "Cleveland Guardians", 90, 65),
			createTeamStanding("MIN", "Minnesota Twins", 85, 70),
		},
	}

	err := renderer.RenderDivisionStandings(division)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	if !mockDisplay.WasShown() {
		t.Error("Expected display to be shown")
	}
}

func TestRenderDivisionStandings_FavoriteTeamExtendedDuration(t *testing.T) {
	mockDisplay := mocks.NewMockDisplay(64, 32)
	mockLogger := mocks.NewMockLogger()
	config := standings.DefaultStandingsConfig()
	config.DisplayDuration = 1 * time.Second
	config.HighlightFavorites = true

	// Create preference engine with favorite teams
	prefConfig := preferences.Config{
		FavoriteTeams:    []string{"BOS"},
		DurationMultiple: 2.0, // Not directly used in standings, but part of preference system
	}
	prefEngine := preferences.NewEngine(prefConfig, mockLogger)

	renderer := standings.NewStandingsRenderer(mockDisplay, config, mockLogger, prefEngine)

	division := models.Division{
		ID:   "AL_EAST",
		Name: "AL East",
		Teams: []models.TeamStanding{
			createTeamStanding("BOS", "Boston Red Sox", 95, 60),
			createTeamStanding("TB", "Tampa Bay Rays", 88, 67),
		},
	}

	start := time.Now()
	err := renderer.RenderDivisionStandings(division)
	duration := time.Since(start)

	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Duration should be extended for favorite teams (1.5x = 1.5s)
	// Allow some tolerance for execution time
	expectedMin := 1400 * time.Millisecond
	if duration < expectedMin {
		t.Errorf("Expected duration >= %v for favorite team, got: %v", expectedMin, duration)
	}
}

// Helper functions

func createTeamStanding(abbr, name string, wins, losses int) models.TeamStanding {
	return models.TeamStanding{
		Team: models.Team{
			ID:           abbr,
			Name:         name,
			Abbreviation: abbr,
		},
		Record: models.Record{
			Wins:   wins,
			Losses: losses,
		},
		GamesBack:    "0.0",
		WildCardBack: "0.0",
		Streak:       models.Streak{},
	}
}
