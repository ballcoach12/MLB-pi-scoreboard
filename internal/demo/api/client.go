package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"mlb-led-scoreboard/internal/demo/historical"
)

// Client provides access to MLB Stats API for demo purposes.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// NewClient creates a new demo API client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    "https://statsapi.mlb.com/api/v1",
	}
}

// FetchGame fetches full game data and converts it to HistoricalGame.
func (c *Client) FetchGame(gameID string) (*historical.HistoricalGame, error) {
	url := fmt.Sprintf("%s/game/%s/feed/live", c.baseURL, gameID)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch game data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	var data GameDataResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode game data: %w", err)
	}

	return c.mapToHistoricalGame(&data)
}

func (c *Client) mapToHistoricalGame(data *GameDataResponse) (*historical.HistoricalGame, error) {
	gameDate, _ := time.Parse("2006-01-02", data.GameData.Datetime.OriginalDate)

	hGame := &historical.HistoricalGame{
		GamePK:   strconv.Itoa(data.GameData.Game.PK),
		GameDate: gameDate,
		Season:   data.GameData.Game.Type, // This might need better mapping
		GameType: data.GameData.Game.Type,
		HomeTeam: historical.TeamInfo{
			TeamID:       data.GameData.Teams.Home.ID,
			TeamCode:     data.GameData.Teams.Home.Abbreviation, // Using Abbreviation as code
			TeamName:     data.GameData.Teams.Home.Name,
			TeamCity:     data.GameData.Teams.Home.LocationName,
			Abbreviation: data.GameData.Teams.Home.Abbreviation,
			Record: historical.TeamRecord{
				Wins:       data.GameData.Teams.Home.Record.Wins,
				Losses:     data.GameData.Teams.Home.Record.Losses,
				Percentage: 0.0, // Calculate if needed
			},
		},
		AwayTeam: historical.TeamInfo{
			TeamID:       data.GameData.Teams.Away.ID,
			TeamCode:     data.GameData.Teams.Away.Abbreviation,
			TeamName:     data.GameData.Teams.Away.Name,
			TeamCity:     data.GameData.Teams.Away.LocationName,
			Abbreviation: data.GameData.Teams.Away.Abbreviation,
			Record: historical.TeamRecord{
				Wins:       data.GameData.Teams.Away.Record.Wins,
				Losses:     data.GameData.Teams.Away.Record.Losses,
				Percentage: 0.0,
			},
		},
		FinalScore: historical.FinalScoreInfo{
			HomeRuns:     data.LiveData.Linescore.Teams.Home.Runs,
			AwayRuns:     data.LiveData.Linescore.Teams.Away.Runs,
			HomeHits:     data.LiveData.Linescore.Teams.Home.Hits,
			AwayHits:     data.LiveData.Linescore.Teams.Away.Hits,
			HomeErrors:   data.LiveData.Linescore.Teams.Home.Errors,
			AwayErrors:   data.LiveData.Linescore.Teams.Away.Errors,
			TotalInnings: data.LiveData.Linescore.CurrentInning,
			Winner:       "", // Determine winner
		},
		GameContext: historical.GameContext{
			Venue:      data.GameData.Venue.Name,
			Weather:    data.GameData.Weather.Condition,
			Attendance: 0, // Not always available in this feed
		},
		CacheInfo: historical.GameCacheInfo{
			SourceAPI: "mlb-stats",
			CachedAt:  time.Now(),
		},
	}

	// Map innings
	for _, inning := range data.LiveData.Linescore.Innings {
		hGame.InningScores = append(hGame.InningScores, historical.InningScoreInfo{
			Inning:     inning.Num,
			HomeRuns:   inning.Home.Runs,
			AwayRuns:   inning.Away.Runs,
			HomeHits:   inning.Home.Hits,
			AwayHits:   inning.Away.Hits,
			HomeErrors: inning.Home.Errors,
			AwayErrors: inning.Away.Errors,
		})
	}

	// Determine winner
	if hGame.FinalScore.HomeRuns > hGame.FinalScore.AwayRuns {
		hGame.FinalScore.Winner = hGame.HomeTeam.TeamCode
	} else {
		hGame.FinalScore.Winner = hGame.AwayTeam.TeamCode
	}

	return hGame, nil
}
