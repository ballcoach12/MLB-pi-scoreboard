package fixtures

import (
	"time"

	"mlb-led-scoreboard/internal/models"
)

// TestGames provides sample game data for testing
var TestGames = []models.Game{
	{
		ID:         "game_001",
		Date:       time.Date(2025, 11, 7, 19, 0, 0, 0, time.UTC),
		Status:     models.StatusLive,
		Inning:     7,
		InningHalf: "Bottom",
		HomeTeam:   TestTeams["BOS"],
		AwayTeam:   TestTeams["NYY"],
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
				ID:         "player_devers",
				Name:       "Rafael Devers",
				Number:     "11",
				Position:   "3B",
				BattingAvg: 0.295,
			},
			Pitcher: models.Player{
				ID:       "player_cole",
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
		StartTime:   time.Date(2025, 11, 7, 17, 0, 0, 0, time.UTC),
		LastUpdated: time.Now(),
	},
	{
		ID:       "game_002",
		Date:     time.Date(2025, 11, 7, 22, 0, 0, 0, time.UTC),
		Status:   models.StatusPreview,
		HomeTeam: TestTeams["LAD"],
		AwayTeam: TestTeams["SD"],
		Score: models.Score{
			Home: 0,
			Away: 0,
		},
		StartTime:   time.Date(2025, 11, 7, 22, 0, 0, 0, time.UTC),
		LastUpdated: time.Now(),
	},
	{
		ID:       "game_003",
		Date:     time.Date(2025, 11, 6, 19, 0, 0, 0, time.UTC),
		Status:   models.StatusFinal,
		HomeTeam: TestTeams["ATL"],
		AwayTeam: TestTeams["NYM"],
		Score: models.Score{
			Home: 7,
			Away: 4,
			Inning: []models.InningScore{
				{Inning: 1, Home: 0, Away: 2},
				{Inning: 2, Home: 1, Away: 0},
				{Inning: 3, Home: 2, Away: 1},
				{Inning: 4, Home: 0, Away: 0},
				{Inning: 5, Home: 1, Away: 1},
				{Inning: 6, Home: 0, Away: 0},
				{Inning: 7, Home: 2, Away: 0},
				{Inning: 8, Home: 1, Away: 0},
				{Inning: 9, Home: 0, Away: 0},
			},
			Hits:   models.Hits{Home: 11, Away: 8},
			Errors: models.Errors{Home: 0, Away: 2},
		},
		StartTime:   time.Date(2025, 11, 6, 19, 0, 0, 0, time.UTC),
		LastUpdated: time.Date(2025, 11, 6, 22, 30, 0, 0, time.UTC),
		Postgame: &models.PostgameInfo{
			FinalScore: models.FinalScore{
				Home:         7,
				Away:         4,
				InningsTotal: 9,
				ExtraInnings: false,
				GameType:     models.FinalTypeRegular,
			},
			WinningPitcher: &models.Player{
				ID:       "player_fried",
				Name:     "Max Fried",
				Number:   "54",
				Position: "P",
				ERA:      3.25,
			},
			LosingPitcher: &models.Player{
				ID:       "player_senga",
				Name:     "Kodai Senga",
				Number:   "34",
				Position: "P",
				ERA:      3.38,
			},
			HomeRuns: []models.HomeRun{
				{
					Player: models.Player{
						ID:         "player_acuna",
						Name:       "Ronald Acuña Jr.",
						Number:     "13",
						Position:   "OF",
						BattingAvg: 0.337,
					},
					Team:     "ATL",
					Inning:   3,
					RBI:      2,
					Runners:  1,
					Distance: 425,
					ExitVelo: 108.5,
				},
			},
			Duration:   time.Duration(3*time.Hour + 15*time.Minute),
			Attendance: 41234,
			GameHighlights: []string{
				"Acuña Jr. 2-run homer in 3rd",
				"Fried strikes out 8 over 6 innings",
				"Braves score 3 runs in 7th",
			},
		},
	},
}

// TestTeams provides sample team data for testing
var TestTeams = map[string]models.Team{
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
			Streak:    "W2",
		},
		Colors: models.TeamColors{
			Primary:    "#BD3039",
			Secondary:  "#0C2340",
			Text:       "#FFFFFF",
			Background: "#BD3039",
		},
		Logo:     "BOS",
		Location: "Boston",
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
			Streak:    "L1",
		},
		Colors: models.TeamColors{
			Primary:    "#132448",
			Secondary:  "#C4CED4",
			Text:       "#FFFFFF",
			Background: "#132448",
		},
		Logo:     "NYY",
		Location: "New York",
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
			Streak:    "W5",
		},
		Colors: models.TeamColors{
			Primary:    "#005A9C",
			Secondary:  "#EF3E42",
			Text:       "#FFFFFF",
			Background: "#005A9C",
		},
		Logo:     "LAD",
		Location: "Los Angeles",
	},
	"SD": {
		ID:           135,
		Name:         "San Diego Padres",
		Abbreviation: "SD",
		Division:     "NL West",
		League:       "National League",
		Record: models.Record{
			Wins:      82,
			Losses:    80,
			WinPct:    0.506,
			GamesBack: 18.0,
			Streak:    "W1",
		},
		Colors: models.TeamColors{
			Primary:    "#2F241D",
			Secondary:  "#FFC425",
			Text:       "#FFFFFF",
			Background: "#2F241D",
		},
		Logo:     "SD",
		Location: "San Diego",
	},
	"ATL": {
		ID:           144,
		Name:         "Atlanta Braves",
		Abbreviation: "ATL",
		Division:     "NL East",
		League:       "National League",
		Record: models.Record{
			Wins:      89,
			Losses:    73,
			WinPct:    0.549,
			GamesBack: 5.0,
			Streak:    "W3",
		},
		Colors: models.TeamColors{
			Primary:    "#CE1141",
			Secondary:  "#13274F",
			Text:       "#FFFFFF",
			Background: "#CE1141",
		},
		Logo:     "ATL",
		Location: "Atlanta",
	},
	"NYM": {
		ID:           121,
		Name:         "New York Mets",
		Abbreviation: "NYM",
		Division:     "NL East",
		League:       "National League",
		Record: models.Record{
			Wins:      78,
			Losses:    84,
			WinPct:    0.481,
			GamesBack: 16.0,
			Streak:    "L2",
		},
		Colors: models.TeamColors{
			Primary:    "#002D72",
			Secondary:  "#FF5910",
			Text:       "#FFFFFF",
			Background: "#002D72",
		},
		Logo:     "NYM",
		Location: "New York",
	},
}

// TestDivisions provides sample division standings for testing
var TestDivisions = []models.Division{
	{
		Name: "AL East",
		Teams: []models.TeamStanding{
			{Team: TestTeams["NYY"], Record: TestTeams["NYY"].Record},
			{Team: TestTeams["BOS"], Record: TestTeams["BOS"].Record},
		},
	},
	{
		Name: "NL East",
		Teams: []models.TeamStanding{
			{Team: TestTeams["ATL"], Record: TestTeams["ATL"].Record},
			{Team: TestTeams["NYM"], Record: TestTeams["NYM"].Record},
		},
	},
	{
		Name: "NL West",
		Teams: []models.TeamStanding{
			{Team: TestTeams["LAD"], Record: TestTeams["LAD"].Record},
			{Team: TestTeams["SD"], Record: TestTeams["SD"].Record},
		},
	},
}

// TestNews provides sample news data for testing
var TestNews = []models.NewsItem{
	{
		Title:       "Yankees Clinch AL East Division Title",
		Summary:     "The New York Yankees secured the AL East championship with a dominant 7-3 victory over their division rivals.",
		Source:      "MLB.com",
		URL:         "https://mlb.com/news/yankees-clinch-al-east",
		Team:        "New York Yankees",
		PublishedAt: time.Now().Add(-2 * time.Hour),
		Category:    "playoffs",
	},
	{
		Title:       "Dodgers Set NL West Record",
		Summary:     "Los Angeles Dodgers break franchise record for wins in the National League West division.",
		Source:      "ESPN",
		URL:         "https://espn.com/mlb/dodgers-record",
		Team:        "Los Angeles Dodgers",
		PublishedAt: time.Now().Add(-4 * time.Hour),
		Category:    "regular-season",
	},
	{
		Title:       "World Series Preview: Championship Predictions",
		Summary:     "Analysts predict an exciting Fall Classic as playoff races heat up across both leagues.",
		Source:      "The Athletic",
		URL:         "https://theathletic.com/world-series-preview",
		PublishedAt: time.Now().Add(-6 * time.Hour),
		Category:    "world-series",
	},
	{
		Title:       "Red Sox Complete Season Comeback",
		Summary:     "Boston rallies from early season struggles to secure playoff contention.",
		Source:      "Boston Globe",
		URL:         "https://bostonglobe.com/red-sox-comeback",
		Team:        "Boston Red Sox",
		PublishedAt: time.Now().Add(-1 * time.Hour),
		Category:    "playoffs",
	},
}

// TestWeatherData provides sample weather data for testing
var TestWeatherData = map[string]*models.WeatherData{
	"fenway_park": {
		Location: models.Location{
			City:      "Boston",
			State:     "MA",
			Country:   "US",
			Latitude:  42.3467,
			Longitude: -71.0972,
		},
		Current: models.CurrentWeather{
			Temperature:   68.5,
			FeelsLike:     71.2,
			Humidity:      72,
			Pressure:      1015.3,
			Condition:     "Partly Cloudy",
			Description:   "scattered clouds",
			CloudCover:    35,
			Visibility:    16.1,
			UVIndex:       4.0,
			WindSpeed:     12.3,
			WindDirection: 245.0,
		},
		Timestamp: time.Now(),
	},
	"yankee_stadium": {
		Location: models.Location{
			City:      "Bronx",
			State:     "NY",
			Country:   "US",
			Latitude:  40.8296,
			Longitude: -73.9262,
		},
		Current: models.CurrentWeather{
			Temperature:   72.1,
			FeelsLike:     74.8,
			Humidity:      65,
			Pressure:      1013.8,
			Condition:     "Clear",
			Description:   "clear sky",
			CloudCover:    5,
			Visibility:    16.1,
			UVIndex:       6.0,
			WindSpeed:     8.7,
			WindDirection: 220.0,
		},
		Timestamp: time.Now(),
	},
	"user_location": {
		Location: models.Location{
			City:      "New York",
			State:     "NY",
			Country:   "US",
			Latitude:  40.7128,
			Longitude: -74.0060,
		},
		Current: models.CurrentWeather{
			Temperature:   70.3,
			FeelsLike:     72.1,
			Humidity:      68,
			Pressure:      1014.2,
			Condition:     "Overcast",
			Description:   "overcast clouds",
			CloudCover:    85,
			Visibility:    12.8,
			UVIndex:       2.0,
			WindSpeed:     10.5,
			WindDirection: 180.0,
		},
		Timestamp: time.Now(),
	},
}

// GetTestGameByID returns a test game by ID
func GetTestGameByID(id string) *models.Game {
	for _, game := range TestGames {
		if game.ID == id {
			gameCopy := game
			return &gameCopy
		}
	}
	return nil
}

// GetTestGamesByTeam returns test games involving a specific team
func GetTestGamesByTeam(teamName string) []models.Game {
	var games []models.Game
	for _, game := range TestGames {
		if game.HomeTeam.Name == teamName || game.AwayTeam.Name == teamName {
			games = append(games, game)
		}
	}
	return games
}

// GetTestGamesByStatus returns test games with a specific status
func GetTestGamesByStatus(status models.GameStatus) []models.Game {
	var games []models.Game
	for _, game := range TestGames {
		if game.Status == status {
			games = append(games, game)
		}
	}
	return games
}

// GetTestNewsForTeam returns news items for a specific team
func GetTestNewsForTeam(teamName string) []models.NewsItem {
	var news []models.NewsItem
	for _, item := range TestNews {
		if item.Team == teamName {
			news = append(news, item)
		}
	}
	return news
}

// GetTestNewsByCategory returns news items in a specific category
func GetTestNewsByCategory(category string) []models.NewsItem {
	var news []models.NewsItem
	for _, item := range TestNews {
		if item.Category == category {
			news = append(news, item)
		}
	}
	return news
}

// CreateLiveGameUpdate creates a test game with updated live data
func CreateLiveGameUpdate(baseGame models.Game, inning int, homeScore, awayScore int) models.Game {
	game := baseGame
	game.Status = models.StatusLive
	game.Inning = inning
	game.Score.Home = homeScore
	game.Score.Away = awayScore
	game.LastUpdated = time.Now()
	return game
}

// CreatePostgameData creates test postgame data for a completed game
func CreatePostgameData(homeScore, awayScore int) *models.PostgameInfo {
	return &models.PostgameInfo{
		FinalScore: models.FinalScore{
			Home:         homeScore,
			Away:         awayScore,
			InningsTotal: 9,
			ExtraInnings: false,
			GameType:     models.FinalTypeRegular,
		},
		WinningPitcher: &models.Player{
			ID:       "test_winner",
			Name:     "Test Winner",
			Number:   "99",
			Position: "P",
			ERA:      2.50,
		},
		LosingPitcher: &models.Player{
			ID:       "test_loser",
			Name:     "Test Loser",
			Number:   "88",
			Position: "P",
			ERA:      4.25,
		},
		Duration:   time.Duration(3 * time.Hour),
		Attendance: 35000,
		GameHighlights: []string{
			"Game-winning RBI in the 9th",
			"Starting pitcher strikes out 10",
		},
	}
}
