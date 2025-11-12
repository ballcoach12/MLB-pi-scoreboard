package fixtures

import (
	"time"

	"mlb-led-scoreboard/internal/models"
)

// CreateTestGame creates a test game fixture
func CreateTestGame() *models.Game {
	gameTime, _ := time.Parse(time.RFC3339, "2025-11-11T19:10:00Z")

	return &models.Game{
		ID:     "12345",
		Date:   gameTime,
		Status: models.StatusLive,
		AwayTeam: models.Team{
			ID:           110,
			Name:         "Baltimore Orioles",
			Abbreviation: "BAL",
		},
		HomeTeam: models.Team{
			ID:           147,
			Name:         "New York Yankees",
			Abbreviation: "NYY",
		},
		Score: models.Score{
			Away: 3,
			Home: 5,
			Inning: []models.InningScore{
				{Inning: 1, Away: 0, Home: 1},
				{Inning: 2, Away: 2, Home: 0},
				{Inning: 3, Away: 0, Home: 1},
				{Inning: 4, Away: 0, Home: 0},
				{Inning: 5, Away: 1, Home: 2},
				{Inning: 6, Away: 0, Home: 1},
				{Inning: 7, Away: 0, Home: 0},
			},
			Hits: models.Hits{
				Away: 7,
				Home: 9,
			},
			Errors: models.Errors{
				Away: 1,
				Home: 0,
			},
		},
		Inning:     7,
		InningHalf: "top",
		AtBat: models.AtBat{
			Batter: models.Player{
				ID:   "1001",
				Name: "Aaron Judge",
			},
			Pitcher: models.Player{
				ID:   "2001",
				Name: "Felix Bautista",
			},
			Count: models.Count{
				Balls:   2,
				Strikes: 1,
			},
			Outs: 2,
			Bases: models.Bases{
				First:  true,
				Second: false,
				Third:  true,
			},
		},
	}
}

// CreateScheduledGame creates a test scheduled game
func CreateScheduledGame() *models.Game {
	gameTime, _ := time.Parse(time.RFC3339, "2025-11-12T19:10:00Z")

	return &models.Game{
		ID:     "12346",
		Date:   gameTime,
		Status: models.StatusPreview,
		AwayTeam: models.Team{
			ID:           111,
			Name:         "Boston Red Sox",
			Abbreviation: "BOS",
		},
		HomeTeam: models.Team{
			ID:           139,
			Name:         "Tampa Bay Rays",
			Abbreviation: "TB",
		},
		Score: models.Score{
			Away: 0,
			Home: 0,
		},
	}
}

// CreateFinalGame creates a test final game
func CreateFinalGame() *models.Game {
	gameTime, _ := time.Parse(time.RFC3339, "2025-11-10T19:10:00Z")

	return &models.Game{
		ID:     "12344",
		Date:   gameTime,
		Status: models.StatusFinal,
		AwayTeam: models.Team{
			ID:           133,
			Name:         "Oakland Athletics",
			Abbreviation: "OAK",
		},
		HomeTeam: models.Team{
			ID:           117,
			Name:         "Houston Astros",
			Abbreviation: "HOU",
		},
		Score: models.Score{
			Away: 2,
			Home: 7,
			Inning: []models.InningScore{
				{Inning: 1, Away: 0, Home: 2},
				{Inning: 2, Away: 1, Home: 0},
				{Inning: 3, Away: 0, Home: 1},
				{Inning: 4, Away: 0, Home: 0},
				{Inning: 5, Away: 0, Home: 3},
				{Inning: 6, Away: 1, Home: 0},
				{Inning: 7, Away: 0, Home: 1},
				{Inning: 8, Away: 0, Home: 0},
				{Inning: 9, Away: 0, Home: 0},
			},
			Hits: models.Hits{
				Away: 6,
				Home: 11,
			},
			Errors: models.Errors{
				Away: 2,
				Home: 0,
			},
		},
		Inning:     9,
		InningHalf: "bottom",
	}
}

// CreateDivisionStandings creates test division standings
func CreateDivisionStandings() models.Division {
	return models.Division{
		Name: "AL East",
		Teams: []models.TeamStanding{
			{
				Team: models.Team{
					ID:           147,
					Name:         "New York Yankees",
					Abbreviation: "NYY",
				},
				Record: models.Record{
					Wins:      95,
					Losses:    67,
					GamesBack: 0.0,
				},
			},
			{
				Team: models.Team{
					ID:           110,
					Name:         "Baltimore Orioles",
					Abbreviation: "BAL",
				},
				Record: models.Record{
					Wins:      92,
					Losses:    70,
					GamesBack: 3.0,
				},
			},
			{
				Team: models.Team{
					ID:           111,
					Name:         "Boston Red Sox",
					Abbreviation: "BOS",
				},
				Record: models.Record{
					Wins:      85,
					Losses:    77,
					GamesBack: 10.0,
				},
			},
			{
				Team: models.Team{
					ID:           141,
					Name:         "Toronto Blue Jays",
					Abbreviation: "TOR",
				},
				Record: models.Record{
					Wins:      82,
					Losses:    80,
					GamesBack: 13.0,
				},
			},
			{
				Team: models.Team{
					ID:           139,
					Name:         "Tampa Bay Rays",
					Abbreviation: "TB",
				},
				Record: models.Record{
					Wins:      75,
					Losses:    87,
					GamesBack: 20.0,
				},
			},
		},
	}
}

// CreateTestTeam creates a simple test team
func CreateTestTeam(abbreviation, name string) models.Team {
	return models.Team{
		ID:           999,
		Name:         name,
		Abbreviation: abbreviation,
	}
}

// CreateTestPlayer creates a simple test player
func CreateTestPlayer(name string) models.Player {
	return models.Player{
		ID:   "999",
		Name: name,
	}
}
