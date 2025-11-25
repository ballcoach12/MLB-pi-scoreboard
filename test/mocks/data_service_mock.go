package mocks

import (
	"context"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// MockDataService provides a mock implementation of the data service interface
type MockDataService struct {
	// Mock data storage
	Games        []models.Game
	Divisions    []models.Division
	News         []models.NewsItem
	Weather      *models.WeatherData
	GameWeather  map[string]*models.WeatherData
	TeamSchedule map[string][]models.Game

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

// NewMockDataService creates a new mock data service with default test data
func NewMockDataService() *MockDataService {
	return &MockDataService{
		Games:          generateTestGames(),
		Divisions:      generateTestDivisions(),
		News:           generateTestNews(),
		Weather:        generateTestWeather(),
		GameWeather:    make(map[string]*models.WeatherData),
		TeamSchedule:   make(map[string][]models.Game),
		MethodErrors:   make(map[string]error),
		CallCount:      make(map[string]int),
		LastCalledWith: make(map[string][]interface{}),
	}
}

// GetTodaysGames mock implementation
func (m *MockDataService) GetTodaysGames(ctx context.Context) ([]models.Game, error) {
	m.trackCall("GetTodaysGames", []interface{}{ctx})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetTodaysGames"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Filter games for today
	today := time.Now().Format("2006-01-02")
	var todaysGames []models.Game

	for _, game := range m.Games {
		if game.Date.Format("2006-01-02") == today {
			todaysGames = append(todaysGames, game)
		}
	}

	return todaysGames, nil
}

// GetGamesByDate mock implementation
func (m *MockDataService) GetGamesByDate(ctx context.Context, date time.Time) ([]models.Game, error) {
	m.trackCall("GetGamesByDate", []interface{}{ctx, date})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetGamesByDate"); err != nil {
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

// GetLiveGame mock implementation
func (m *MockDataService) GetLiveGame(ctx context.Context, gameID string) (*models.Game, error) {
	m.trackCall("GetLiveGame", []interface{}{ctx, gameID})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetLiveGame"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Find game by ID
	for _, game := range m.Games {
		if game.ID == gameID {
			gameCopy := game
			return &gameCopy, nil
		}
	}

	return nil, &MockError{Code: "GAME_NOT_FOUND", Message: "Game not found: " + gameID}
}

// GetTeamSchedule mock implementation
func (m *MockDataService) GetTeamSchedule(ctx context.Context, teamName string, days int) ([]models.Game, error) {
	m.trackCall("GetTeamSchedule", []interface{}{ctx, teamName, days})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetTeamSchedule"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Check for pre-configured team schedule
	if schedule, exists := m.TeamSchedule[teamName]; exists {
		return schedule, nil
	}

	// Filter games for the team
	var teamGames []models.Game
	for _, game := range m.Games {
		if game.HomeTeam.Name == teamName || game.AwayTeam.Name == teamName {
			teamGames = append(teamGames, game)
		}
	}

	return teamGames, nil
}

// GetMLBNews mock implementation
func (m *MockDataService) GetMLBNews(ctx context.Context, limit int) ([]models.NewsItem, error) {
	m.trackCall("GetMLBNews", []interface{}{ctx, limit})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetMLBNews"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	news := make([]models.NewsItem, len(m.News))
	copy(news, m.News)

	if limit > 0 && limit < len(news) {
		news = news[:limit]
	}

	return news, nil
}

// GetTeamNews mock implementation
func (m *MockDataService) GetTeamNews(ctx context.Context, teamNames []string, limit int) ([]models.NewsItem, error) {
	m.trackCall("GetTeamNews", []interface{}{ctx, teamNames, limit})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetTeamNews"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Filter news for specified teams
	var teamNews []models.NewsItem
	teamMap := make(map[string]bool)
	for _, team := range teamNames {
		teamMap[team] = true
	}

	for _, item := range m.News {
		if teamMap[item.Team] {
			teamNews = append(teamNews, item)
		}
	}

	if limit > 0 && limit < len(teamNews) {
		teamNews = teamNews[:limit]
	}

	return teamNews, nil
}

// GetCurrentWeather mock implementation
func (m *MockDataService) GetCurrentWeather(ctx context.Context) (*models.WeatherData, error) {
	m.trackCall("GetCurrentWeather", []interface{}{ctx})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetCurrentWeather"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.Weather != nil {
		weatherCopy := *m.Weather
		return &weatherCopy, nil
	}

	return generateTestWeather(), nil
}

// GetGameWeather mock implementation
func (m *MockDataService) GetGameWeather(ctx context.Context, gameID string) (*models.WeatherData, error) {
	m.trackCall("GetGameWeather", []interface{}{ctx, gameID})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetGameWeather"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Check for game-specific weather
	if weather, exists := m.GameWeather[gameID]; exists {
		weatherCopy := *weather
		return &weatherCopy, nil
	}

	// Return default weather if no game-specific weather configured
	return generateTestGameWeather(gameID), nil
}

// GetStandings mock implementation
func (m *MockDataService) GetStandings(ctx context.Context) ([]models.Division, error) {
	m.trackCall("GetStandings", []interface{}{ctx})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("GetStandings"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	divisions := make([]models.Division, len(m.Divisions))
	copy(divisions, m.Divisions)

	return divisions, nil
}

// Mock configuration methods

// SetError sets a global error that all methods will return
func (m *MockDataService) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = err
}

// SetMethodError sets an error for a specific method
func (m *MockDataService) SetMethodError(method string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.MethodErrors[method] = err
}

// ClearErrors clears all configured errors
func (m *MockDataService) ClearErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = nil
	m.MethodErrors = make(map[string]error)
}

// SetLatency configures artificial latency for all methods
func (m *MockDataService) SetLatency(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SimulateLatency = duration
}

// AddGame adds a game to the mock data
func (m *MockDataService) AddGame(game models.Game) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Games = append(m.Games, game)
}

// UpdateGame updates an existing game or adds it if not found
func (m *MockDataService) UpdateGame(game models.Game) {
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

// SetGameWeather sets weather for a specific game
func (m *MockDataService) SetGameWeather(gameID string, weather *models.WeatherData) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.GameWeather[gameID] = weather
}

// SetTeamSchedule sets a pre-configured schedule for a team
func (m *MockDataService) SetTeamSchedule(teamName string, games []models.Game) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TeamSchedule[teamName] = games
}

// Verification methods

// GetCallCount returns the number of times a method was called
func (m *MockDataService) GetCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.CallCount[method]
}

// WasCalled returns true if the method was called at least once
func (m *MockDataService) WasCalled(method string) bool {
	return m.GetCallCount(method) > 0
}

// GetLastCallArgs returns the arguments from the last call to the method
func (m *MockDataService) GetLastCallArgs(method string) []interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.LastCalledWith[method]
}

// Reset clears all call tracking data
func (m *MockDataService) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount = make(map[string]int)
	m.LastCalledWith = make(map[string][]interface{})
}

// Helper methods

func (m *MockDataService) trackCall(method string, args []interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount[method]++
	m.LastCalledWith[method] = args
}

func (m *MockDataService) getMethodError(method string) error {
	if m.ReturnError != nil {
		return m.ReturnError
	}

	if err, exists := m.MethodErrors[method]; exists {
		return err
	}

	return nil
}

// MockError implements error interface for mock testing
type MockError struct {
	Code    string
	Message string
}

func (e *MockError) Error() string {
	return e.Message
}

// Test data generators

func generateTestGames() []models.Game {
	now := time.Now()
	return []models.Game{
		{
			ID:         "game1",
			Date:       now,
			Status:     models.StatusLive,
			Inning:     7,
			InningHalf: "Bottom",
			HomeTeam: models.Team{
				ID:           111,
				Name:         "Boston Red Sox",
				Abbreviation: "BOS",
				Division:     "AL East",
				League:       "American League",
				Record: models.Record{
					Wins:   85,
					Losses: 77,
					WinPct: 0.525,
				},
				Colors: models.TeamColors{
					Primary:   "#BD3039",
					Secondary: "#0C2340",
				},
			},
			AwayTeam: models.Team{
				ID:           147,
				Name:         "New York Yankees",
				Abbreviation: "NYY",
				Division:     "AL East",
				League:       "American League",
				Record: models.Record{
					Wins:   95,
					Losses: 67,
					WinPct: 0.586,
				},
				Colors: models.TeamColors{
					Primary:   "#132448",
					Secondary: "#C4CED4",
				},
			},
			Score: models.Score{
				Home: 5,
				Away: 3,
				Inning: []models.InningScore{
					{Inning: 1, Home: 0, Away: 1},
					{Inning: 2, Home: 2, Away: 0},
					{Inning: 3, Home: 0, Away: 0},
					{Inning: 4, Home: 1, Away: 2},
					{Inning: 5, Home: 2, Away: 0},
					{Inning: 6, Home: 0, Away: 0},
				},
				Hits:   models.Hits{Home: 8, Away: 6},
				Errors: models.Errors{Home: 1, Away: 0},
			},
			AtBat: models.AtBat{
				Batter: models.Player{
					ID:         "batter1",
					Name:       "Rafael Devers",
					Number:     "11",
					Position:   "3B",
					BattingAvg: 0.295,
				},
				Pitcher: models.Player{
					ID:       "pitcher1",
					Name:     "Gerrit Cole",
					Number:   "45",
					Position: "P",
					ERA:      3.20,
				},
				Count: models.Count{
					Balls:   2,
					Strikes: 1,
				},
				Outs: 1,
				Bases: models.Bases{
					First:  true,
					Second: false,
					Third:  true,
				},
				PitchCount: 97,
			},
			StartTime:   now.Add(-2 * time.Hour),
			LastUpdated: now,
		},
		{
			ID:     "game2",
			Date:   now.AddDate(0, 0, 1),
			Status: models.StatusPreview,
			HomeTeam: models.Team{
				ID:           119,
				Name:         "Los Angeles Dodgers",
				Abbreviation: "LAD",
				Division:     "NL West",
				League:       "National League",
				Record: models.Record{
					Wins:   100,
					Losses: 62,
					WinPct: 0.617,
				},
			},
			AwayTeam: models.Team{
				ID:           135,
				Name:         "San Diego Padres",
				Abbreviation: "SD",
				Division:     "NL West",
				League:       "National League",
				Record: models.Record{
					Wins:   82,
					Losses: 80,
					WinPct: 0.506,
				},
			},
			Score: models.Score{
				Home: 0,
				Away: 0,
			},
			StartTime:   now.AddDate(0, 0, 1).Add(4 * time.Hour),
			LastUpdated: now,
		},
	}
}

func generateTestDivisions() []models.Division {
	return []models.Division{
		{
			Name: "AL East",
			Teams: []models.TeamStanding{
				{
					Team: models.Team{
						ID:           147,
						Name:         "New York Yankees",
						Abbreviation: "NYY",
						Division:     "AL East",
						League:       "American League",
					},
					Record: models.Record{
						Wins:      95,
						Losses:    67,
						WinPct:    0.586,
						GamesBack: 0.0,
					},
				},
				{
					Team: models.Team{
						ID:           111,
						Name:         "Boston Red Sox",
						Abbreviation: "BOS",
						Division:     "AL East",
						League:       "American League",
					},
					Record: models.Record{
						Wins:      85,
						Losses:    77,
						WinPct:    0.525,
						GamesBack: 10.0,
					},
				},
			},
		},
	}
}

func generateTestNews() []models.NewsItem {
	now := time.Now()
	return []models.NewsItem{
		{
			Title:       "Yankees Win Division Championship",
			Summary:     "The New York Yankees clinched the AL East division title with a 7-3 victory over the Red Sox.",
			Source:      "MLB.com",
			URL:         "https://mlb.com/news/yankees-win-division",
			Team:        "New York Yankees",
			PublishedAt: now.Add(-1 * time.Hour),
			Category:    "playoffs",
		},
		{
			Title:       "World Series Preview: Dodgers vs Yankees",
			Summary:     "Two historic franchises meet in the Fall Classic for the first time since 1981.",
			Source:      "ESPN",
			URL:         "https://espn.com/mlb/world-series-preview",
			PublishedAt: now.Add(-2 * time.Hour),
			Category:    "world-series",
		},
	}
}

func generateTestWeather() *models.WeatherData {
	return &models.WeatherData{
		Location: models.Location{
			City:      "Boston",
			State:     "MA",
			Country:   "US",
			Latitude:  42.3601,
			Longitude: -71.0589,
		},
		Current: models.CurrentWeather{
			Temperature:   72.5,
			FeelsLike:     75.2,
			Humidity:      65,
			Pressure:      1013.25,
			Condition:     "Clear",
			Description:   "clear sky",
			CloudCover:    10,
			Visibility:    16.1,
			UVIndex:       5.0,
			WindSpeed:     8.5,
			WindDirection: 230.0,
		},
		Timestamp: time.Now(),
	}
}

func generateTestGameWeather(gameID string) *models.WeatherData {
	weather := generateTestWeather()
	weather.Location.City = "Fenway Park"
	weather.Current.Temperature = 68.0
	weather.Current.Condition = "Partly Cloudy"
	return weather
}
