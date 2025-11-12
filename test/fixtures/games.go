package fixtures

import (
	"time"

	"mlb-led-scoreboard/internal/models"
)

// SampleLiveGame returns a sample live game for testing
func SampleLiveGame() *models.Game {
	now := time.Now()
	return &models.Game{
		ID:         "12345",
		Date:       now,
		Status:     models.StatusLive,
		Inning:     7,
		InningHalf: "Top",
		AwayTeam: models.Team{
			ID:           147,
			Name:         "New York Yankees",
			Abbreviation: "NYY",
			Division:     "AL East",
			League:       "American",
			Colors: models.TeamColors{
				Primary: "#003087",
			},
		},
		HomeTeam: models.Team{
			ID:           111,
			Name:         "Boston Red Sox",
			Abbreviation: "BOS",
			Division:     "AL East",
			League:       "American",
			Colors: models.TeamColors{
				Primary: "#BD3039",
			},
		},
		Score: models.Score{
			Home: 3,
			Away: 5,
		},
		AtBat: models.AtBat{
			Batter: models.Player{
				ID:   "592450",
				Name: "Aaron Judge",
			},
			Pitcher: models.Player{
				ID:   "519242",
				Name: "Chris Sale",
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
		},
		StartTime:   now.Add(-2 * time.Hour),
		LastUpdated: now,
	}
}

// SamplePregameGame returns a sample pregame game for testing
func SamplePregameGame() *models.Game {
	future := time.Now().Add(2 * time.Hour)
	return &models.Game{
		ID:        "12346",
		Date:      future,
		Status:    models.StatusPreview,
		StartTime: future,
		AwayTeam: models.Team{
			ID:           119,
			Name:         "Los Angeles Dodgers",
			Abbreviation: "LAD",
			Division:     "NL West",
			League:       "National",
			Record: models.Record{
				Wins:   95,
				Losses: 67,
			},
		},
		HomeTeam: models.Team{
			ID:           137,
			Name:         "San Francisco Giants",
			Abbreviation: "SF",
			Division:     "NL West",
			League:       "National",
			Record: models.Record{
				Wins:   88,
				Losses: 74,
			},
		},
		LastUpdated: time.Now(),
	}
}

// SampleFinalGame returns a sample completed game for testing
func SampleFinalGame() *models.Game {
	past := time.Now().Add(-3 * time.Hour)
	return &models.Game{
		ID:     "12347",
		Date:   past,
		Status: models.StatusFinal,
		Inning: 9,
		AwayTeam: models.Team{
			ID:           117,
			Name:         "Houston Astros",
			Abbreviation: "HOU",
			Division:     "AL West",
		},
		HomeTeam: models.Team{
			ID:           140,
			Name:         "Texas Rangers",
			Abbreviation: "TEX",
			Division:     "AL West",
		},
		Score: models.Score{
			Home: 7,
			Away: 4,
		},
		StartTime:   past.Add(-3 * time.Hour),
		LastUpdated: past,
	}
}

// SamplePostponedGame returns a sample postponed game for testing
func SamplePostponedGame() *models.Game {
	today := time.Now()
	return &models.Game{
		ID:     "12348",
		Date:   today,
		Status: models.StatusPostponed,
		AwayTeam: models.Team{
			ID:           112,
			Name:         "Chicago Cubs",
			Abbreviation: "CHC",
			Division:     "NL Central",
		},
		HomeTeam: models.Team{
			ID:           138,
			Name:         "St. Louis Cardinals",
			Abbreviation: "STL",
			Division:     "NL Central",
		},
		LastUpdated: today,
	}
}

// SampleGames returns a collection of sample games for testing
func SampleGames() []*models.Game {
	return []*models.Game{
		SampleLiveGame(),
		SamplePregameGame(),
		SampleFinalGame(),
		SamplePostponedGame(),
	}
}

// SampleTeam returns sample team data for testing
func SampleTeam() *models.Team {
	return &models.Team{
		ID:           144,
		Name:         "Atlanta Braves",
		Abbreviation: "ATL",
		Division:     "NL East",
		League:       "National",
		Colors: models.TeamColors{
			Primary: "#CE1141",
		},
	}
}

// SampleWeather returns sample weather data for testing
func SampleWeather() *models.Weather {
	now := time.Now()
	return &models.Weather{
		Location:    "Atlanta, GA",
		Temperature: 72.5,
		Condition:   "Partly Cloudy",
		WindSpeed:   8.3,
		WindDir:     225, // SW direction in degrees
		Humidity:    55,
		LastUpdated: now,
	}
}
