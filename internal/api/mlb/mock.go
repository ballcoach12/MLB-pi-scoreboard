package mlb

import (
	"context"
	"time"

	"mlb-led-scoreboard/internal/models"
)

// MockMLBClient implements MLBClient interface for demo/testing purposes
type MockMLBClient struct {
	mockGames []models.Game
}

// NewMockMLBClient creates a new mock MLB client with predefined game data
func NewMockMLBClient() *MockMLBClient {
	return &MockMLBClient{
		mockGames: generateMockGames(),
	}
}

// GetSchedule returns mock games
func (m *MockMLBClient) GetSchedule(ctx context.Context, date time.Time) ([]models.Game, error) {
	return m.mockGames, nil
}

// GetScheduleRange returns mock games
func (m *MockMLBClient) GetScheduleRange(ctx context.Context, startDate, endDate time.Time) ([]models.Game, error) {
	return m.mockGames, nil
}

// GetLiveGame updates the provided game with mock data
func (m *MockMLBClient) GetLiveGame(ctx context.Context, gameID string, game *models.Game) error {
	for _, mockGame := range m.mockGames {
		if mockGame.ID == gameID {
			*game = mockGame
			return nil
		}
	}
	return nil
}

// GetStandings returns empty standings for now
func (m *MockMLBClient) GetStandings(ctx context.Context, divisions []string) ([]models.Division, error) {
	return []models.Division{}, nil
}

// GetTeam returns a mock team
func (m *MockMLBClient) GetTeam(ctx context.Context, teamID int) (*models.Team, error) {
	for _, game := range m.mockGames {
		if game.HomeTeam.ID == teamID {
			return &game.HomeTeam, nil
		}
		if game.AwayTeam.ID == teamID {
			return &game.AwayTeam, nil
		}
	}
	return nil, nil
}

// GetAllTeams returns all teams from mock games
func (m *MockMLBClient) GetAllTeams(ctx context.Context) ([]models.Team, error) {
	teams := make([]models.Team, 0)
	seen := make(map[int]bool)
	
	for _, game := range m.mockGames {
		if !seen[game.HomeTeam.ID] {
			teams = append(teams, game.HomeTeam)
			seen[game.HomeTeam.ID] = true
		}
		if !seen[game.AwayTeam.ID] {
			teams = append(teams, game.AwayTeam)
			seen[game.AwayTeam.ID] = true
		}
	}
	
	return teams, nil
}

// generateMockGames creates realistic mock game data
func generateMockGames() []models.Game {
	now := time.Now()
	
	return []models.Game{
		// Game 1: Yankees vs Red Sox - Live in 5th inning
		{
			ID:         "mock-game-1",
			Date:       now,
			Status:     models.StatusLive,
			Inning:     5,
			InningHalf: "Top",
			HomeTeam: models.Team{
				ID:           111,
				Name:         "Boston Red Sox",
				Abbreviation: "BOS",
			},
			AwayTeam: models.Team{
				ID:           147,
				Name:         "New York Yankees",
				Abbreviation: "NYY",
			},
			Score: models.Score{
				Home: 3,
				Away: 4,
			},
			AtBat: models.AtBat{
				Batter: models.Player{
					ID:       "605141",
					Name:     "Aaron Judge",
					Number:   "99",
					Position: "RF",
				},
				Pitcher: models.Player{
					ID:       "605200",
					Name:     "Tanner Houck",
					Number:   "89",
					Position: "P",
				},
				Count: models.Count{
					Balls:   2,
					Strikes: 1,
				},
				Outs: 1,
				Bases: models.Bases{
					First: true,
					Third: true,
				},
			},
			StartTime:   now.Add(-2 * time.Hour),
			LastUpdated: now,
		},
		
		// Game 2: Dodgers vs Giants - Pregame
		{
			ID:         "mock-game-2",
			Date:       now.Add(30 * time.Minute),
			Status:     models.StatusPreview,
			Inning:     0,
			InningHalf: "Mid",
			HomeTeam: models.Team{
				ID:           137,
				Name:         "San Francisco Giants",
				Abbreviation: "SF",
			},
			AwayTeam: models.Team{
				ID:           119,
				Name:         "Los Angeles Dodgers",
				Abbreviation: "LAD",
			},
			Score: models.Score{
				Home: 0,
				Away: 0,
			},
			AtBat:       models.AtBat{},
			StartTime:   now.Add(30 * time.Minute),
			LastUpdated: now,
		},
		
		// Game 3: Astros vs Rangers - Final
		{
			ID:         "mock-game-3",
			Date:       now.Add(-2 * time.Hour),
			Status:     models.StatusFinal,
			Inning:     9,
			InningHalf: "End",
			HomeTeam: models.Team{
				ID:           140,
				Name:         "Texas Rangers",
				Abbreviation: "TEX",
			},
			AwayTeam: models.Team{
				ID:           117,
				Name:         "Houston Astros",
				Abbreviation: "HOU",
			},
			Score: models.Score{
				Home: 4,
				Away: 6,
			},
			AtBat:       models.AtBat{},
			StartTime:   now.Add(-4 * time.Hour),
			LastUpdated: now.Add(-30 * time.Minute),
		},
		
		// Game 4: Cubs vs Cardinals - Live 8th inning tie game
		{
			ID:         "mock-game-4",
			Date:       now,
			Status:     models.StatusLive,
			Inning:     8,
			InningHalf: "Bottom",
			HomeTeam: models.Team{
				ID:           138,
				Name:         "St. Louis Cardinals",
				Abbreviation: "STL",
			},
			AwayTeam: models.Team{
				ID:           112,
				Name:         "Chicago Cubs",
				Abbreviation: "CHC",
			},
			Score: models.Score{
				Home: 5,
				Away: 5,
			},
			AtBat: models.AtBat{
				Batter: models.Player{
					ID:       "571745",
					Name:     "Paul Goldschmidt",
					Number:   "46",
					Position: "1B",
				},
				Pitcher: models.Player{
					ID:       "641835",
					Name:     "Adbert Alzolay",
					Number:   "73",
					Position: "P",
				},
				Count: models.Count{
					Balls:   1,
					Strikes: 2,
				},
				Outs: 2,
				Bases: models.Bases{
					Second: true,
				},
			},
			StartTime:   now.Add(-2*time.Hour - 30*time.Minute),
			LastUpdated: now,
		},
		
		// Game 5: Braves vs Mets - Live early game
		{
			ID:         "mock-game-5",
			Date:       now,
			Status:     models.StatusLive,
			Inning:     2,
			InningHalf: "Bottom",
			HomeTeam: models.Team{
				ID:           121,
				Name:         "New York Mets",
				Abbreviation: "NYM",
			},
			AwayTeam: models.Team{
				ID:           144,
				Name:         "Atlanta Braves",
				Abbreviation: "ATL",
			},
			Score: models.Score{
				Home: 0,
				Away: 2,
			},
			AtBat: models.AtBat{
				Batter: models.Player{
					ID:       "624413",
					Name:     "Francisco Lindor",
					Number:   "12",
					Position: "SS",
				},
				Pitcher: models.Player{
					ID:       "675911",
					Name:     "Spencer Strider",
					Number:   "99",
					Position: "P",
				},
				Count: models.Count{
					Balls:   0,
					Strikes: 0,
				},
				Outs: 0,
			},
			StartTime:   now.Add(-30 * time.Minute),
			LastUpdated: now,
		},
	}
}
