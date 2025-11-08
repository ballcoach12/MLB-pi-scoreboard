package mocks

import (
	"context"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// MockMLBClient provides a mock implementation of the MLB API client
type MockMLBClient struct {
	// Mock data storage
	Games     []models.Game
	Teams     []models.Team
	Standings []models.Division

	// Error simulation
	ReturnError  error
	MethodErrors map[string]error

	// Call tracking
	CallCount      map[string]int
	LastCalledWith map[string][]interface{}

	// Behavior configuration
	SimulateLatency time.Duration

	// Thread safety
	mu sync.RWMutex
}

// NewMockMLBClient creates a new mock MLB API client
func NewMockMLBClient() *MockMLBClient {
	return &MockMLBClient{
		Games:          generateTestGames(),
		Teams:          generateTestTeamList(),
		Standings:      generateTestDivisions(),
		MethodErrors:   make(map[string]error),
		CallCount:      make(map[string]int),
		LastCalledWith: make(map[string][]interface{}),
	}
}

// GetSchedule mock implementation
func (m *MockMLBClient) GetSchedule(ctx context.Context, date time.Time) ([]models.Game, error) {
	m.trackCall("GetSchedule", []interface{}{ctx, date})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetSchedule"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Filter games for the requested date
	targetDate := date.Format("2006-01-02")
	var dateGames []models.Game

	for _, game := range m.Games {
		if game.Date.Format("2006-01-02") == targetDate {
			dateGames = append(dateGames, game)
		}
	}

	return dateGames, nil
}

// GetScheduleRange mock implementation
func (m *MockMLBClient) GetScheduleRange(ctx context.Context, startDate, endDate time.Time) ([]models.Game, error) {
	m.trackCall("GetScheduleRange", []interface{}{ctx, startDate, endDate})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetScheduleRange"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Filter games within date range
	var rangeGames []models.Game

	for _, game := range m.Games {
		if (game.Date.After(startDate) || game.Date.Equal(startDate)) &&
			(game.Date.Before(endDate) || game.Date.Equal(endDate)) {
			rangeGames = append(rangeGames, game)
		}
	}

	return rangeGames, nil
}

// GetLiveGame mock implementation
func (m *MockMLBClient) GetLiveGame(ctx context.Context, gameID string, game *models.Game) error {
	m.trackCall("GetLiveGame", []interface{}{ctx, gameID, game})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetLiveGame"); err != nil {
		return err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Find and update the game
	for _, g := range m.Games {
		if g.ID == gameID {
			*game = g
			game.LastUpdated = time.Now()
			return nil
		}
	}

	return &MockError{Code: "GAME_NOT_FOUND", Message: "Game not found: " + gameID}
}

// GetStandings mock implementation
func (m *MockMLBClient) GetStandings(ctx context.Context, divisions []string) ([]models.Division, error) {
	m.trackCall("GetStandings", []interface{}{ctx, divisions})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetStandings"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Filter standings by requested divisions
	var standings []models.Division
	divisionMap := make(map[string]bool)
	for _, div := range divisions {
		divisionMap[div] = true
	}

	for _, standing := range m.Standings {
		if len(divisionMap) == 0 || divisionMap[standing.Name] {
			standings = append(standings, standing)
		}
	}

	return standings, nil
}

// GetTeam mock implementation
func (m *MockMLBClient) GetTeam(ctx context.Context, teamID int) (*models.Team, error) {
	m.trackCall("GetTeam", []interface{}{ctx, teamID})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetTeam"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, team := range m.Teams {
		if team.ID == teamID {
			teamCopy := team
			return &teamCopy, nil
		}
	}

	return nil, &MockError{Code: "TEAM_NOT_FOUND", Message: "Team not found"}
}

// GetAllTeams mock implementation
func (m *MockMLBClient) GetAllTeams(ctx context.Context) ([]models.Team, error) {
	m.trackCall("GetAllTeams", []interface{}{ctx})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetAllTeams"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	teams := make([]models.Team, len(m.Teams))
	copy(teams, m.Teams)

	return teams, nil
}

// Mock configuration methods

// SetError sets a global error that all methods will return
func (m *MockMLBClient) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = err
}

// SetMethodError sets an error for a specific method
func (m *MockMLBClient) SetMethodError(method string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.MethodErrors[method] = err
}

// ClearErrors clears all configured errors
func (m *MockMLBClient) ClearErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = nil
	m.MethodErrors = make(map[string]error)
}

// SetLatency configures artificial latency for all methods
func (m *MockMLBClient) SetLatency(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SimulateLatency = duration
}

// AddGame adds a game to the mock data
func (m *MockMLBClient) AddGame(game models.Game) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Games = append(m.Games, game)
}

// UpdateGame updates an existing game or adds it if not found
func (m *MockMLBClient) UpdateGame(game models.Game) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, existing := range m.Games {
		if existing.ID == game.ID {
			m.Games[i] = game
			return
		}
	}

	m.Games = append(m.Games, game)
}

// Verification methods

// GetCallCount returns the number of times a method was called
func (m *MockMLBClient) GetCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.CallCount[method]
}

// WasCalled returns true if the method was called at least once
func (m *MockMLBClient) WasCalled(method string) bool {
	return m.GetCallCount(method) > 0
}

// GetLastCallArgs returns the arguments from the last call to the method
func (m *MockMLBClient) GetLastCallArgs(method string) []interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.LastCalledWith[method]
}

// Reset clears all call tracking data
func (m *MockMLBClient) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount = make(map[string]int)
	m.LastCalledWith = make(map[string][]interface{})
}

// Helper methods

func (m *MockMLBClient) trackCall(method string, args []interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount[method]++
	m.LastCalledWith[method] = args
}

func (m *MockMLBClient) getMethodError(method string) error {
	if m.ReturnError != nil {
		return m.ReturnError
	}

	if err, exists := m.MethodErrors[method]; exists {
		return err
	}

	return nil
}

// Test data generators

func generateTestTeamList() []models.Team {
	teams := []models.Team{}
	for _, team := range generateTestTeamMap() {
		teams = append(teams, team)
	}
	return teams
}

func generateTestTeamMap() map[string]models.Team {
	return map[string]models.Team{
		"BOS": {
			ID:           111,
			Name:         "Boston Red Sox",
			Abbreviation: "BOS",
			Division:     "AL East",
			League:       "American League",
			Record: models.Record{
				Wins:      85,
				Losses:    77,
				WinPct:    0.525,
				GamesBack: 10.0,
			},
			Colors: models.TeamColors{
				Primary:   "#BD3039",
				Secondary: "#0C2340",
			},
		},
		"NYY": {
			ID:           147,
			Name:         "New York Yankees",
			Abbreviation: "NYY",
			Division:     "AL East",
			League:       "American League",
			Record: models.Record{
				Wins:      95,
				Losses:    67,
				WinPct:    0.586,
				GamesBack: 0.0,
			},
			Colors: models.TeamColors{
				Primary:   "#132448",
				Secondary: "#C4CED4",
			},
		},
		"LAD": {
			ID:           119,
			Name:         "Los Angeles Dodgers",
			Abbreviation: "LAD",
			Division:     "NL West",
			League:       "National League",
			Record: models.Record{
				Wins:      100,
				Losses:    62,
				WinPct:    0.617,
				GamesBack: 0.0,
			},
			Colors: models.TeamColors{
				Primary:   "#005A9C",
				Secondary: "#EF3E42",
			},
		},
	}
}
