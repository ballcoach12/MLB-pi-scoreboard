package mocks

import (
	"context"
	"sync"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// MockRSSClient provides a mock implementation of the RSS client
type MockRSSClient struct {
	// Mock data storage
	NewsItems []models.NewsItem
	FeedGames []models.Game
	TeamFeeds map[string][]models.NewsItem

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

// NewMockRSSClient creates a new mock RSS client
func NewMockRSSClient() *MockRSSClient {
	return &MockRSSClient{
		NewsItems:      generateTestRSSNews(),
		FeedGames:      generateTestRSSGames(),
		TeamFeeds:      make(map[string][]models.NewsItem),
		MethodErrors:   make(map[string]error),
		CallCount:      make(map[string]int),
		LastCalledWith: make(map[string][]interface{}),
	}
}

// FetchNews mock implementation
func (m *MockRSSClient) FetchNews(ctx context.Context, feedURLs []string) ([]models.NewsItem, error) {
	m.trackCall("FetchNews", []interface{}{ctx, feedURLs})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("FetchNews"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return all news items (simulating aggregation from multiple feeds)
	news := make([]models.NewsItem, len(m.NewsItems))
	copy(news, m.NewsItems)

	return news, nil
}

// FetchTeamNews mock implementation
func (m *MockRSSClient) FetchTeamNews(ctx context.Context, teamNames []string) ([]models.NewsItem, error) {
	m.trackCall("FetchTeamNews", []interface{}{ctx, teamNames})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("FetchTeamNews"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	var teamNews []models.NewsItem
	teamMap := make(map[string]bool)
	for _, team := range teamNames {
		teamMap[team] = true
	}

	// Check pre-configured team feeds first
	for _, team := range teamNames {
		if feed, exists := m.TeamFeeds[team]; exists {
			teamNews = append(teamNews, feed...)
		}
	}

	// Filter from general news items
	for _, item := range m.NewsItems {
		if teamMap[item.Team] {
			teamNews = append(teamNews, item)
		}
	}

	return teamNews, nil
}

// ParseGameDataFromFeed mock implementation
func (m *MockRSSClient) ParseGameDataFromFeed(ctx context.Context, feedURL string) ([]models.Game, error) {
	m.trackCall("ParseGameDataFromFeed", []interface{}{ctx, feedURL})

	if m.SimulateLatency > 0 {
		time.Sleep(m.SimulateLatency)
	}

	if err := m.getMethodError("ParseGameDataFromFeed"); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return limited game data extracted from RSS (fallback scenario)
	games := make([]models.Game, len(m.FeedGames))
	copy(games, m.FeedGames)

	return games, nil
}

// Mock configuration methods

// SetError sets a global error that all methods will return
func (m *MockRSSClient) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = err
}

// SetMethodError sets an error for a specific method
func (m *MockRSSClient) SetMethodError(method string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.MethodErrors[method] = err
}

// ClearErrors clears all configured errors
func (m *MockRSSClient) ClearErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ReturnError = nil
	m.MethodErrors = make(map[string]error)
}

// SetLatency configures artificial latency for all methods
func (m *MockRSSClient) SetLatency(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SimulateLatency = duration
}

// AddNewsItem adds a news item to the mock data
func (m *MockRSSClient) AddNewsItem(item models.NewsItem) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.NewsItems = append(m.NewsItems, item)
}

// SetTeamFeed sets news items for a specific team feed
func (m *MockRSSClient) SetTeamFeed(teamName string, news []models.NewsItem) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TeamFeeds[teamName] = news
}

// AddFeedGame adds a game from RSS parsing to mock data
func (m *MockRSSClient) AddFeedGame(game models.Game) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.FeedGames = append(m.FeedGames, game)
}

// Verification methods

// GetCallCount returns the number of times a method was called
func (m *MockRSSClient) GetCallCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.CallCount[method]
}

// WasCalled returns true if the method was called at least once
func (m *MockRSSClient) WasCalled(method string) bool {
	return m.GetCallCount(method) > 0
}

// GetLastCallArgs returns the arguments from the last call to the method
func (m *MockRSSClient) GetLastCallArgs(method string) []interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.LastCalledWith[method]
}

// Reset clears all call tracking data
func (m *MockRSSClient) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount = make(map[string]int)
	m.LastCalledWith = make(map[string][]interface{})
}

// Helper methods

func (m *MockRSSClient) trackCall(method string, args []interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.CallCount[method]++
	m.LastCalledWith[method] = args
}

func (m *MockRSSClient) getMethodError(method string) error {
	if m.ReturnError != nil {
		return m.ReturnError
	}

	if err, exists := m.MethodErrors[method]; exists {
		return err
	}

	return nil
}

// Test data generators

func generateTestRSSNews() []models.NewsItem {
	now := time.Now()
	return []models.NewsItem{
		{
			Title:       "MLB Playoffs Heating Up",
			Summary:     "Division races remain tight as teams push for postseason spots.",
			Source:      "MLB.com RSS",
			URL:         "https://mlb.com/news/playoff-races",
			PublishedAt: now.Add(-30 * time.Minute),
			Category:    "playoffs",
		},
		{
			Title:       "Yankees Lead AL East",
			Summary:     "New York Yankees maintain their lead in the American League East division.",
			Source:      "Yankees RSS",
			URL:         "https://mlb.com/yankees/news/al-east-lead",
			Team:        "New York Yankees",
			PublishedAt: now.Add(-1 * time.Hour),
			Category:    "standings",
		},
		{
			Title:       "Red Sox Make Late Season Push",
			Summary:     "Boston Red Sox win streak keeps playoff hopes alive.",
			Source:      "Red Sox RSS",
			URL:         "https://mlb.com/redsox/news/win-streak",
			Team:        "Boston Red Sox",
			PublishedAt: now.Add(-2 * time.Hour),
			Category:    "playoffs",
		},
		{
			Title:       "World Series Predictions",
			Summary:     "Analysts weigh in on potential World Series matchups.",
			Source:      "ESPN RSS",
			URL:         "https://espn.com/mlb/world-series-predictions",
			PublishedAt: now.Add(-3 * time.Hour),
			Category:    "world-series",
		},
	}
}

func generateTestRSSGames() []models.Game {
	now := time.Now()
	return []models.Game{
		{
			ID:     "rss_game_1",
			Date:   now,
			Status: models.StatusLive,
			HomeTeam: models.Team{
				Name:         "Boston Red Sox",
				Abbreviation: "BOS",
			},
			AwayTeam: models.Team{
				Name:         "New York Yankees",
				Abbreviation: "NYY",
			},
			Score: models.Score{
				Home: 4,
				Away: 2,
			},
			StartTime:   now.Add(-2 * time.Hour),
			LastUpdated: now.Add(-5 * time.Minute),
		},
		{
			ID:     "rss_game_2",
			Date:   now.AddDate(0, 0, 1),
			Status: models.StatusPreview,
			HomeTeam: models.Team{
				Name:         "Los Angeles Dodgers",
				Abbreviation: "LAD",
			},
			AwayTeam: models.Team{
				Name:         "San Diego Padres",
				Abbreviation: "SD",
			},
			StartTime: now.AddDate(0, 0, 1).Add(4 * time.Hour),
		},
	}
}
